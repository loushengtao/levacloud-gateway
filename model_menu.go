package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// This preference is used only while the upstream has not published a plan menu.
// Every displayed ID, including legacy defaults, must exist in this key's catalog.
var legacyMenu = []string{"claude-sonnet-5-5", "claude-opus-5-5", "claude-fable-5-2", "claude-haiku-5-5"}

var errDiscoveryUnavailable = errors.New("模型目录暂不可用")

type menuModel struct {
	ID        string `json:"id"`
	Label     string `json:"display_name"`
	DesktopID string `json:"-"`
}

type modelPage struct {
	Data *[]menuModel    `json:"data"`
	Menu json.RawMessage `json:"pigeon_model_ids"`
	More bool            `json:"has_more"`
	Last string          `json:"last_id"`
}

func readModelPage(ctx context.Context, client *http.Client, endpoint *url.URL, key string) (modelPage, error) {
	var page modelPage
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return page, err
	}
	req.Header.Set("X-Api-Key", key)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Anthropic-Version", "2023-06-01")
	req.Header.Set("X-Pigeon-Model-Menu", "1")
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() == context.Canceled {
			return page, ctx.Err()
		}
		return page, errDiscoveryUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusMethodNotAllowed || res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500 {
		return page, errDiscoveryUnavailable
	}
	if res.StatusCode != http.StatusOK {
		return page, fmt.Errorf("读取模型目录失败（HTTP %d）", res.StatusCode)
	}
	const maxPage = 4 << 20
	b, err := io.ReadAll(io.LimitReader(res.Body, maxPage+1))
	if err != nil || len(b) > maxPage || json.Unmarshal(b, &page) != nil || page.Data == nil {
		return page, errors.New("模型目录格式无效")
	}
	return page, nil
}

func loadModelMenu(parent context.Context, base, key string) ([]menuModel, error) {
	ctx, cancel := context.WithTimeout(parent, 12*time.Second)
	defer cancel()
	endpoint, err := url.Parse(base + "/v1/models")
	if err != nil {
		return nil, err
	}
	query := url.Values{"limit": {"1000"}}
	client := fixedClient()
	available := map[string]menuModel{}
	var order, requested []string
	explicit := false
	cursors := map[string]bool{}
	for {
		endpoint.RawQuery = query.Encode()
		page, err := readModelPage(ctx, client, endpoint, key)
		if errors.Is(err, errDiscoveryUnavailable) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		if page.Menu != nil {
			var ids []string
			if bytes.Equal(bytes.TrimSpace(page.Menu), []byte("null")) || json.Unmarshal(page.Menu, &ids) != nil {
				return nil, errors.New("pigeon_model_ids 必须是模型 ID 数组")
			}
			if explicit && !slices.Equal(requested, ids) {
				return nil, errors.New("套餐模型菜单在分页期间发生变化，请重试")
			}
			requested, explicit = ids, true
		}
		for _, m := range *page.Data {
			if m.ID == "" {
				continue
			}
			if _, ok := available[m.ID]; ok {
				continue
			}
			if strings.TrimSpace(m.Label) == "" {
				m.Label = m.ID
			}
			available[m.ID] = m
			order = append(order, m.ID)
		}
		if !page.More {
			break
		}
		cursor := page.Last
		if cursor == "" && len(*page.Data) > 0 {
			cursor = (*page.Data)[len(*page.Data)-1].ID
		}
		if cursor == "" || cursors[cursor] || len(cursors) >= 32 {
			return nil, errors.New("模型目录分页无效")
		}
		cursors[cursor] = true
		query.Set("after_id", cursor)
	}
	if !explicit {
		requested = legacyMenu
	}
	var result []menuModel
	for _, id := range requested {
		if m, ok := available[id]; ok {
			result = append(result, m)
			delete(available, id)
		}
	}
	if !explicit && len(result) == 0 {
		for _, id := range order[:min(4, len(order))] {
			result = append(result, available[id])
		}
	}
	if len(result) == 0 {
		return nil, errors.New("当前套餐没有可展示的模型，请检查服务端套餐配置")
	}
	return result, nil
}

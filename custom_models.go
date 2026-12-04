package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const maxCustomModels = 50

type customModel struct {
	ID      string `json:"id"`
	Label   string `json:"label,omitempty"`
	Key     string `json:"apiKey"`
	BaseURL string `json:"baseUrl,omitempty"`
}

type customModelView struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	BaseURL string `json:"baseUrl,omitempty"`
	KeyHint string `json:"keyHint"`
}

func (m customModel) displayLabel() string {
	if s := strings.TrimSpace(m.Label); s != "" {
		return s
	}
	return m.ID
}

func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "已配置"
	}
	return key[:4] + "…" + key[len(key)-4:]
}

func customModelViews(models []customModel) []customModelView {
	out := make([]customModelView, 0, len(models))
	for _, m := range models {
		out = append(out, customModelView{
			ID:      m.ID,
			Label:   m.displayLabel(),
			BaseURL: m.BaseURL,
			KeyHint: maskAPIKey(m.Key),
		})
	}
	return out
}

func normalizeCustomBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil {
		return "", errors.New("接口地址须为有效的 http:// 或 https:// 地址")
	}
	u.RawQuery = ""
	u.Fragment = ""
	p := strings.TrimRight(u.Path, "/")
	if strings.HasSuffix(p, "/v1") {
		p = strings.TrimSuffix(p, "/v1")
	}
	u.Path = p
	return strings.TrimRight(u.String(), "/"), nil
}

func normalizeCustomModel(in customModel, existing *customModel) (customModel, error) {
	id := strings.TrimSpace(in.ID)
	if id == "" || len(id) > 128 || strings.ContainsAny(id, " \r\n\t") {
		return customModel{}, errors.New("请输入有效的模型 ID（不含空格）")
	}
	label := strings.TrimSpace(in.Label)
	if len(label) > 128 {
		return customModel{}, errors.New("显示名称过长")
	}
	key := strings.TrimSpace(in.Key)
	if key == "" && existing != nil {
		key = existing.Key
	}
	if len(key) < 4 || len(key) > 4096 || strings.ContainsAny(key, " \r\n\t") {
		return customModel{}, errors.New("请输入有效的 API Key")
	}
	baseURL, err := normalizeCustomBaseURL(in.BaseURL)
	if err != nil {
		return customModel{}, err
	}
	return customModel{
		ID:      id,
		Label:   label,
		Key:     key,
		BaseURL: baseURL,
	}, nil
}

func (c credentials) findCustomModel(modelID string) (customModel, bool) {
	modelID = strings.TrimSpace(modelID)
	if modelID == "" {
		return customModel{}, false
	}
	for _, m := range c.CustomModels {
		if m.ID == modelID {
			return m, true
		}
	}
	return customModel{}, false
}

func (c credentials) clone() credentials {
	out := c
	if len(c.CustomModels) > 0 {
		out.CustomModels = append([]customModel(nil), c.CustomModels...)
	}
	return out
}

func (s *store) upsertCustomModel(in customModel) ([]customModelView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.value.clone()
	idx := -1
	var existing *customModel
	idTrimmed := strings.TrimSpace(in.ID)
	for i := range next.CustomModels {
		if next.CustomModels[i].ID == idTrimmed {
			idx = i
			existing = &next.CustomModels[i]
			break
		}
	}
	if idx < 0 && len(next.CustomModels) >= maxCustomModels {
		return nil, errors.New("自定义模型数量已达上限")
	}
	normalized, err := normalizeCustomModel(in, existing)
	if err != nil {
		return nil, err
	}
	if idx >= 0 {
		next.CustomModels[idx] = normalized
	} else {
		next.CustomModels = append(next.CustomModels, normalized)
	}
	if err := saveCredentials(s.credPath(), next); err != nil {
		return nil, err
	}
	s.value = next
	s.generation++
	return customModelViews(next.CustomModels), nil
}

func (s *store) deleteCustomModel(id string) ([]customModelView, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, errors.New("缺少模型 ID")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.value.clone()
	filtered := make([]customModel, 0, len(next.CustomModels))
	removed := false
	for _, m := range next.CustomModels {
		if m.ID == id {
			removed = true
			continue
		}
		filtered = append(filtered, m)
	}
	if !removed {
		return customModelViews(next.CustomModels), nil
	}
	next.CustomModels = filtered
	if err := saveCredentials(s.credPath(), next); err != nil {
		return nil, err
	}
	s.value = next
	s.generation++
	return customModelViews(next.CustomModels), nil
}

func mergeModelMenu(planMenu []menuModel, custom []customModel) []menuModel {
	if len(custom) == 0 {
		return planMenu
	}
	result := make([]menuModel, 0, len(planMenu)+len(custom))
	index := make(map[string]int, len(planMenu)+len(custom))
	for _, m := range planMenu {
		if m.ID == "" {
			continue
		}
		if _, exists := index[m.ID]; exists {
			continue
		}
		index[m.ID] = len(result)
		result = append(result, m)
	}
	for _, cm := range custom {
		if cm.ID == "" {
			continue
		}
		label := cm.displayLabel()
		if idx, exists := index[cm.ID]; exists {
			result[idx].Label = label
			continue
		}
		index[cm.ID] = len(result)
		result = append(result, menuModel{ID: cm.ID, Label: label})
	}
	return result
}

// peekRequestModel reads the request body, extracts the JSON "model" field without
// mutating the wire bytes (supporting optional gzip Content-Encoding), and restores
// r.Body so httputil.ReverseProxy forwards the exact native payload untouched.
func peekRequestModel(r *http.Request) (string, error) {
	if r.Body == nil {
		return "", nil
	}
	raw, err := io.ReadAll(r.Body)
	_ = r.Body.Close()
	if err != nil {
		return "", err
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	r.ContentLength = int64(len(raw))
	r.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(raw)), nil
	}
	if len(raw) == 0 {
		return "", nil
	}
	payload := raw
	if strings.EqualFold(strings.TrimSpace(r.Header.Get("Content-Encoding")), "gzip") {
		gz, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			return "", nil
		}
		defer gz.Close()
		decoded, err := io.ReadAll(io.LimitReader(gz, 16<<20))
		if err != nil {
			return "", nil
		}
		payload = decoded
	}
	var env struct {
		Model string `json:"model"`
	}
	if json.Unmarshal(payload, &env) != nil {
		return "", nil
	}
	return strings.TrimSpace(env.Model), nil
}

// injectCustomModelsIntoModelsResponse merges custom models into an upstream
// /v1/models JSON response so dynamic clients also discover custom models.
func injectCustomModelsIntoModelsResponse(body []byte, custom []customModel) []byte {
	if len(custom) == 0 || len(body) == 0 {
		return body
	}
	var doc map[string]any
	if json.Unmarshal(body, &doc) != nil || doc == nil {
		return body
	}
	dataSlice, ok := doc["data"].([]any)
	if !ok {
		return body
	}
	existing := make(map[string]int, len(dataSlice))
	for i, item := range dataSlice {
		if m, ok := item.(map[string]any); ok {
			if id, ok := m["id"].(string); ok && id != "" {
				existing[id] = i
			}
		}
	}
	for _, cm := range custom {
		if idx, ok := existing[cm.ID]; ok {
			if m, ok := dataSlice[idx].(map[string]any); ok {
				m["display_name"] = cm.displayLabel()
			}
		} else {
			existing[cm.ID] = len(dataSlice)
			dataSlice = append(dataSlice, map[string]any{
				"id":           cm.ID,
				"display_name": cm.displayLabel(),
				"type":         "model",
			})
		}
	}
	doc["data"] = dataSlice

	if rawMenu, hasMenu := doc["pigeon_model_ids"].([]any); hasMenu {
		seen := make(map[string]bool, len(rawMenu))
		for _, v := range rawMenu {
			if s, ok := v.(string); ok {
				seen[s] = true
			}
		}
		for _, cm := range custom {
			if !seen[cm.ID] {
				rawMenu = append(rawMenu, cm.ID)
				seen[cm.ID] = true
			}
		}
		doc["pigeon_model_ids"] = rawMenu
	}
	encoded, err := json.Marshal(doc)
	if err != nil {
		return body
	}
	return encoded
}

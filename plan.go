package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// Billing groups may contain private routing labels. Publish only a recognized
// customer-facing tier, never the raw group name or its description.
var tierName = regexp.MustCompile(`(?i)^(?:(?:pigeon|levacloud|claude)[ _·-]+)?(pro|max|ultra|team|enterprise)(?:[ _-]*(?:plan|套餐|订阅|版))?(?:[ ()·_-]+[0-9]+[x×][)]?)?$`)

func customerTier(raw string) string {
	match := tierName.FindStringSubmatch(strings.TrimSpace(raw))
	if match == nil {
		return ""
	}
	word := strings.ToLower(match[1])
	return strings.ToUpper(word[:1]) + word[1:] + " Plan"
}

func billingTier(ctx context.Context, client *http.Client, base, key string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/v1/sub2api/billing?include=group", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("X-Api-Key", key)
	req.Header.Set("Accept-Language", "en")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusForbidden {
		return "", nil
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("billing lookup returned HTTP %d", resp.StatusCode)
	}
	var result struct {
		Group string `json:"group_name"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&result); err != nil {
		return "", err
	}
	return customerTier(result.Group), nil
}

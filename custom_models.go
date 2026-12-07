package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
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

// needsDesktopAlias reports whether Claude Desktop's gateway model validator
// would reject modelID (it requires "claude"/"anthropic" and rejects other
// vendor names such as qwen, gemini, deepseek, gpt, glm, kimi, etc.).
func needsDesktopAlias(modelID string) bool {
	low := strings.ToLower(strings.TrimSpace(modelID))
	if low == "" {
		return false
	}
	if !strings.Contains(low, "claude") && !strings.Contains(low, "anthropic") {
		return true
	}
	for _, blocked := range []string{
		"qwen", "gemini", "gemma", "deepseek", "gpt", "grok", "glm",
		"kimi", "moonshot", "minimax", "llama", "mistral", "mixtral",
		"doubao", "openai", "codex", "hunyuan", "yi-", "abab",
	} {
		if strings.Contains(low, blocked) {
			return true
		}
	}
	return false
}

// desktopModelAlias returns a deterministic Claude-compatible route ID for
// non-Claude models so Claude Desktop's gateway model validator accepts the
// entry while displaying the model's labelOverride in the model picker.
func desktopModelAlias(modelID string) string {
	sum := sha256.Sum256([]byte(modelID))
	return "claude-custom-" + hex.EncodeToString(sum[:6])
}

// applyDesktopAliases assigns Claude-compatible Desktop aliases to every
// non-Claude model in menu (both main-key catalog models and custom models).
func applyDesktopAliases(menu []menuModel) []menuModel {
	if len(menu) == 0 {
		return menu
	}
	out := make([]menuModel, len(menu))
	copy(out, menu)
	for i := range out {
		if out[i].DesktopID == "" && needsDesktopAlias(out[i].ID) {
			out[i].DesktopID = desktopModelAlias(out[i].ID)
		}
	}
	return out
}

func (s *store) readDesktopAliases() {
	data, err := os.ReadFile(filepath.Join(s.dir, "desktop-aliases.json"))
	if err != nil {
		return
	}
	var m map[string]string
	if json.Unmarshal(data, &m) == nil && len(m) > 0 {
		s.aliases = m
	}
}

func (s *store) saveDesktopAliases(menu []menuModel) {
	next := make(map[string]string)
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range s.aliases {
		next[k] = v
	}
	changed := false
	for _, m := range menu {
		if m.DesktopID != "" && m.ID != "" && next[m.DesktopID] != m.ID {
			next[m.DesktopID] = m.ID
			changed = true
		}
	}
	if !changed {
		return
	}
	s.aliases = next
	_ = privateJSON(filepath.Join(s.dir, "desktop-aliases.json"), next)
}

func (s *store) desktopAliases() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return maps.Clone(s.aliases)
}

func (c credentials) findCustomModel(modelID string) (customModel, bool) {
	modelID = strings.TrimSpace(modelID)
	if modelID == "" {
		return customModel{}, false
	}
	for _, m := range c.CustomModels {
		if m.ID == modelID || desktopModelAlias(m.ID) == modelID {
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
		alias := desktopModelAlias(cm.ID)
		if idx, exists := index[cm.ID]; exists {
			result[idx].Label = label
			continue
		}
		index[cm.ID] = len(result)
		result = append(result, menuModel{ID: cm.ID, Label: label, DesktopID: alias})
	}
	return result
}

// rewriteRequestModel rewrites the top-level JSON "model" field in r.Body
// (preserving gzip Content-Encoding if present) when Claude Desktop sends a
// synthetic desktopModelAlias for a custom model.
func rewriteRequestModel(r *http.Request, targetModel string) error {
	if r.Body == nil || targetModel == "" {
		return nil
	}
	raw, err := io.ReadAll(r.Body)
	_ = r.Body.Close()
	if err != nil {
		return err
	}
	isGzip := strings.EqualFold(strings.TrimSpace(r.Header.Get("Content-Encoding")), "gzip")
	payload := raw
	if isGzip {
		gz, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			r.Body = io.NopCloser(bytes.NewReader(raw))
			r.ContentLength = int64(len(raw))
			return err
		}
		decoded, err := io.ReadAll(gz)
		_ = gz.Close()
		if err != nil {
			r.Body = io.NopCloser(bytes.NewReader(raw))
			r.ContentLength = int64(len(raw))
			return err
		}
		payload = decoded
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(payload, &doc); err != nil || doc == nil {
		r.Body = io.NopCloser(bytes.NewReader(raw))
		r.ContentLength = int64(len(raw))
		return err
	}
	modelBytes, err := json.Marshal(targetModel)
	if err != nil {
		r.Body = io.NopCloser(bytes.NewReader(raw))
		r.ContentLength = int64(len(raw))
		return err
	}
	doc["model"] = modelBytes
	rewritten, err := json.Marshal(doc)
	if err != nil {
		r.Body = io.NopCloser(bytes.NewReader(raw))
		r.ContentLength = int64(len(raw))
		return err
	}
	out := rewritten
	if isGzip {
		var buf bytes.Buffer
		gzw := gzip.NewWriter(&buf)
		if _, err := gzw.Write(rewritten); err != nil {
			_ = gzw.Close()
			r.Body = io.NopCloser(bytes.NewReader(raw))
			r.ContentLength = int64(len(raw))
			return err
		}
		if err := gzw.Close(); err != nil {
			r.Body = io.NopCloser(bytes.NewReader(raw))
			r.ContentLength = int64(len(raw))
			return err
		}
		out = buf.Bytes()
	}
	r.Body = io.NopCloser(bytes.NewReader(out))
	r.ContentLength = int64(len(out))
	r.Header.Del("Content-Length")
	r.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(out)), nil
	}
	return nil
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

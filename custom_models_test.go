package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestNormalizeCustomBaseURL(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"", "", false},
		{"  https://levacloud.cc/sub2api/ ", "https://levacloud.cc/sub2api", false},
		{"https://levacloud.cc/sub2api/v1", "https://levacloud.cc/sub2api", false},
		{"https://levacloud.cc/sub2api/v1/", "https://levacloud.cc/sub2api", false},
		{"http://10.66.0.14:8080/v1", "http://10.66.0.14:8080", false},
		{"ftp://example.com", "", true},
		{"not-a-url", "", true},
		{"https://user:pass@example.com", "", true},
	}
	for _, tc := range cases {
		got, err := normalizeCustomBaseURL(tc.in)
		if (err != nil) != tc.wantErr {
			t.Fatalf("normalizeCustomBaseURL(%q) err=%v, wantErr=%v", tc.in, err, tc.wantErr)
		}
		if got != tc.want {
			t.Fatalf("normalizeCustomBaseURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestMergeModelMenu(t *testing.T) {
	plan := []menuModel{
		{ID: "claude-sonnet-5-5", Label: "Sonnet 5.5"},
		{ID: "claude-opus-5-5", Label: "Opus 5.5"},
	}
	custom := []customModel{
		{ID: "claude-opus-5-5", Label: "My Opus", Key: "sk-custom-opus"},
		{ID: "Qwen4-35B-A3B-BF16", Label: "", Key: "sk-qwen-123456"},
	}
	got := mergeModelMenu(plan, custom)
	if len(got) != 3 {
		t.Fatalf("got %d models, want 3: %+v", len(got), got)
	}
	if got[0].ID != "claude-sonnet-5-5" || got[1].ID != "claude-opus-5-5" || got[1].Label != "My Opus" || got[2].ID != "Qwen4-35B-A3B-BF16" || got[2].Label != "Qwen4-35B-A3B-BF16" {
		t.Fatalf("unexpected merged menu: %+v", got)
	}
}

func TestCustomModelsConsoleAndRouting(t *testing.T) {
	var defaultHits []struct {
		Path string
		Key  string
		Body []byte
		Enc  string
	}
	defaultUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sub2api/v1/models" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[{"id":"claude-sonnet-5-5","display_name":"Sonnet 5.5"}],"pigeon_model_ids":["claude-sonnet-5-5"],"has_more":false}`))
			return
		}
		b, _ := io.ReadAll(r.Body)
		defaultHits = append(defaultHits, struct {
			Path string
			Key  string
			Body []byte
			Enc  string
		}{r.URL.Path, r.Header.Get("X-Api-Key"), b, r.Header.Get("Content-Encoding")})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"msg_default","model":"claude-sonnet-5-5","usage":{"input_tokens":10,"output_tokens":5}}`))
	}))
	defer defaultUpstream.Close()

	var customHits []struct {
		Path string
		Key  string
		Body []byte
		Enc  string
	}
	customUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		customHits = append(customHits, struct {
			Path string
			Key  string
			Body []byte
			Enc  string
		}{r.URL.Path, r.Header.Get("X-Api-Key"), b, r.Header.Get("Content-Encoding")})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"msg_custom","model":"Qwen4-35B-A3B-BF16","usage":{"input_tokens":20,"output_tokens":8}}`))
	}))
	defer customUpstream.Close()

	dir := t.TempDir()
	st, err := loadStore(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.setKey("sk-primary-plan-key"); err != nil {
		t.Fatal(err)
	}
	target, _ := url.Parse(defaultUpstream.URL + "/sub2api")
	svc := &service{store: st, admin: "admin-secret", client: gatewayClient(), target: target}
	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		svc.host = r.Host
		svc.handler().ServeHTTP(w, r)
	}))
	defer gw.Close()

	consoleReq := func(method, path string, body any) *http.Response {
		var rdr io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rdr = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, gw.URL+path, rdr)
		req.Header.Set("Authorization", "Bearer admin-secret")
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}

	// 1. Add custom model on default upstream (Levacloud) with its own key
	res := consoleReq("POST", "/console/custom-models", map[string]string{
		"id":     "gemini-2.5-pro",
		"label":  "Gemini 2.5 Pro",
		"apiKey": "sk-leva-gemini-9999",
	})
	rawRes, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("add model 1 status=%d body=%s", res.StatusCode, rawRes)
	}
	if strings.Contains(string(rawRes), "sk-leva-gemini-9999") {
		t.Fatalf("raw api key leaked in response: %s", rawRes)
	}

	// 2. Add custom model with custom baseUrl (including /v1 suffix to test normalization)
	res = consoleReq("POST", "/console/custom-models", map[string]string{
		"id":      "Qwen4-35B-A3B-BF16",
		"label":   "Qwen4 Local",
		"apiKey":  "sk-qwen-local-7777",
		"baseUrl": customUpstream.URL + "/v1/",
	})
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("add model 2 status=%d", res.StatusCode)
	}

	// 3. Edit label while omitting apiKey -> keeps existing key
	res = consoleReq("POST", "/console/custom-models", map[string]string{
		"id":      "Qwen4-35B-A3B-BF16",
		"label":   "Qwen4 35B",
		"baseUrl": customUpstream.URL + "/v1",
	})
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("edit model 2 status=%d", res.StatusCode)
	}

	// 4. Verify /console/state returns masked views and never leaks raw keys
	res = consoleReq("GET", "/console/state", nil)
	stateBytes, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if strings.Contains(string(stateBytes), "sk-qwen-local-7777") || strings.Contains(string(stateBytes), "sk-leva-gemini-9999") {
		t.Fatalf("raw key leaked in /console/state: %s", stateBytes)
	}

	// 5. Verify /v1/models merges custom models into upstream response
	clientTok := clientToken(st.snapshot().Token, "cli")
	req, _ := http.NewRequest("GET", gw.URL+"/v1/models", nil)
	req.Header.Set("Authorization", "Bearer "+clientTok)
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	modelsBody, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(modelsBody), "Qwen4-35B-A3B-BF16") || !strings.Contains(string(modelsBody), "gemini-2.5-pro") {
		t.Fatalf("custom models missing from /v1/models: %s", modelsBody)
	}

	// 6. Verify routing: plan model -> default upstream + primary key
	planPayload := []byte(`{"model": "claude-sonnet-5-5", "max_tokens": 16, "messages": [{"role":"user","content":"hi"}]}`)
	req, _ = http.NewRequest("POST", gw.URL+"/v1/messages", bytes.NewReader(planPayload))
	req.Header.Set("Authorization", "Bearer "+clientTok)
	req.Header.Set("Content-Type", "application/json")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if len(defaultHits) != 1 || defaultHits[0].Key != "sk-primary-plan-key" || !bytes.Equal(defaultHits[0].Body, planPayload) {
		t.Fatalf("unexpected plan model hit: %+v", defaultHits)
	}

	// 7. Verify routing: custom model on default upstream -> default upstream + custom key
	geminiPayload := []byte(`{"model":"gemini-2.5-pro","max_tokens":16,"messages":[{"role":"user","content":"hi"}]}`)
	req, _ = http.NewRequest("POST", gw.URL+"/v1/messages", bytes.NewReader(geminiPayload))
	req.Header.Set("Authorization", "Bearer "+clientTok)
	req.Header.Set("Content-Type", "application/json")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if len(defaultHits) != 2 || defaultHits[1].Key != "sk-leva-gemini-9999" || !bytes.Equal(defaultHits[1].Body, geminiPayload) {
		t.Fatalf("unexpected gemini hit: %+v", defaultHits)
	}

	// 8. Verify routing with gzip-compressed body: custom model with custom baseUrl -> custom upstream + custom key + exact gzip bytes preserved
	qwenRaw := []byte(`{"model":"Qwen4-35B-A3B-BF16","max_tokens":32,"messages":[{"role":"user","content":"hello"}]}`)
	var gzBuf bytes.Buffer
	gzw := gzip.NewWriter(&gzBuf)
	_, _ = gzw.Write(qwenRaw)
	_ = gzw.Close()
	gzBytes := gzBuf.Bytes()

	req, _ = http.NewRequest("POST", gw.URL+"/v1/messages", bytes.NewReader(gzBytes))
	req.Header.Set("Authorization", "Bearer "+clientTok)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Content-Encoding", "gzip")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if len(customHits) != 1 || customHits[0].Path != "/v1/messages" || customHits[0].Key != "sk-qwen-local-7777" || customHits[0].Enc != "gzip" || !bytes.Equal(customHits[0].Body, gzBytes) {
		t.Fatalf("unexpected custom gzip hit: %+v", customHits)
	}

	// 8b. Verify Claude Desktop alias is rewritten back to the real custom model ID
	aliasPayload := []byte(`{"model":"` + desktopModelAlias("Qwen4-35B-A3B-BF16") + `","max_tokens":32,"messages":[{"role":"user","content":"via desktop"}]}`)
	req, _ = http.NewRequest("POST", gw.URL+"/v1/messages", bytes.NewReader(aliasPayload))
	req.Header.Set("Authorization", "Bearer "+clientTok)
	req.Header.Set("Content-Type", "application/json")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if len(customHits) != 2 || customHits[1].Key != "sk-qwen-local-7777" || !strings.Contains(string(customHits[1].Body), `"model":"Qwen4-35B-A3B-BF16"`) {
		t.Fatalf("expected desktop alias to rewrite to real model ID, got: %+v body=%s", customHits, string(customHits[1].Body))
	}

	// 9. Verify delete custom model
	res = consoleReq("DELETE", "/console/custom-models", map[string]string{"id": "Qwen4-35B-A3B-BF16"})
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("delete status=%d", res.StatusCode)
	}
	if _, ok := st.snapshot().findCustomModel("Qwen4-35B-A3B-BF16"); ok {
		t.Fatal("expected deleted custom model to be removed")
	}

	// 10. Verify non-Claude model from main key's /v1/models gets Desktop alias, persists, and rewrites with primary key
	aliasedMenu := applyDesktopAliases([]menuModel{
		{ID: "claude-opus-5-5", Label: "Opus 5.5"},
		{ID: "Qwen4-35B-A3B-BF16", Label: "Qwen4-35B-A3B-BF16"},
	})
	if aliasedMenu[0].DesktopID != "" {
		t.Fatalf("native claude model should not be aliased: %+v", aliasedMenu[0])
	}
	if !strings.HasPrefix(aliasedMenu[1].DesktopID, "claude-custom-") {
		t.Fatalf("non-claude main-key model must get claude-custom alias: %+v", aliasedMenu[1])
	}
	st.saveDesktopAliases(aliasedMenu)

	mainAliasPayload := []byte(`{"model":"` + aliasedMenu[1].DesktopID + `","max_tokens":16,"messages":[{"role":"user","content":"main key qwen"}]}`)
	req, _ = http.NewRequest("POST", gw.URL+"/v1/messages", bytes.NewReader(mainAliasPayload))
	req.Header.Set("Authorization", "Bearer "+clientTok)
	req.Header.Set("Content-Type", "application/json")
	res, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if len(defaultHits) != 3 || defaultHits[2].Key != "sk-primary-plan-key" || !strings.Contains(string(defaultHits[2].Body), `"model":"Qwen4-35B-A3B-BF16"`) {
		t.Fatalf("expected main-key alias to rewrite to Qwen4-35B-A3B-BF16 with primary key, got: %+v body=%s", defaultHits, string(defaultHits[len(defaultHits)-1].Body))
	}

	// Verify alias persists across store reload
	reloaded, err := loadStore(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.desktopAliases()[aliasedMenu[1].DesktopID] != "Qwen4-35B-A3B-BF16" {
		t.Fatalf("expected desktop alias to persist across reload, got: %+v", reloaded.desktopAliases())
	}
}

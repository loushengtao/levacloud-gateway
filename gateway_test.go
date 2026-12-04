package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

const sampleUsage = `{"mode":"quota_limited","status":"active","rate_limits":[{"window":"7d","limit":80,"used":84,"remaining":0},{"window":"5h","limit":20,"used":4.5,"remaining":15.5,"reset_at":"2026-11-28T00:00:00Z"}]}`

func TestRelayWaitsForResponseHeaders(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		headerDelay, bodyDelay time.Duration
		cancelAfter            time.Duration
		wantStatus             int
		wantDuration           time.Duration
	}{
		{"queued then streaming", 299 * time.Second, 6 * time.Minute, 0, 200, 659 * time.Second},
		{"upstream timeout", 6 * time.Minute, 0, 0, 504, 5 * time.Minute},
		{"caller disconnect", time.Minute, 0, 30 * time.Second, 499, 30 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				client := gatewayClient()
				defer client.CloseIdleConnections()
				transport := client.Transport.(*http.Transport)
				var upstream sync.WaitGroup
				defer upstream.Wait()
				transport.DialContext = func(context.Context, string, string) (net.Conn, error) {
					local, remote := net.Pipe()
					upstream.Go(func() {
						defer remote.Close()
						if _, err := http.ReadRequest(bufio.NewReader(remote)); err != nil {
							t.Error(err)
							return
						}
						time.Sleep(tc.headerDelay)
						if _, err := io.WriteString(remote, "HTTP/1.1 200 OK\r\nContent-Type: text/event-stream\r\nConnection: close\r\n\r\n"); err != nil {
							return // The gateway timed out or the caller disconnected.
						}
						time.Sleep(tc.bodyDelay)
						io.WriteString(remote, "data: done\n\n")
					})
					return local, nil
				}
				target, _ := url.Parse("http://127.0.0.1")
				state := &store{value: credentials{Token: "local", Key: "upstream"}}
				svc := service{store: state, target: target, client: client}
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				if tc.cancelAfter > 0 {
					time.AfterFunc(tc.cancelAfter, cancel)
				}
				req := httptest.NewRequestWithContext(ctx, "POST", "/v1/messages", nil)
				req.Header.Set("X-Api-Key", clientToken("local", "cli"))
				reply := httptest.NewRecorder()
				svc.relay(reply, req)
				record := state.records["cli"]
				if record.Status != tc.wantStatus || record.Duration != tc.wantDuration.Milliseconds() {
					t.Fatalf("recorded status %d after %d ms", record.Status, record.Duration)
				}
				if tc.wantStatus != 499 && reply.Code != tc.wantStatus {
					t.Fatalf("unexpected HTTP status %d", reply.Code)
				}
				if tc.wantStatus == 200 && reply.Body.String() != "data: done\n\n" {
					t.Fatal("incomplete stream", reply.Body.String())
				}
			})
		})
	}
}

func TestWindowContracts(t *testing.T) {
	now := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	q, err := readQuota(strings.NewReader(sampleUsage), now)
	if err != nil || len(q.Windows) != 2 {
		t.Fatalf("quota %v %v", q, err)
	}
	if w := q.Windows[0]; w.ID != "5h" || w.RemainingPercent != 77.5 || w.Scope != "个人" || w.Reset == nil {
		t.Fatalf("5h: %+v", w)
	}
	if w := q.Windows[1]; w.ID != "7d" || w.RemainingPercent != 0 || w.UsedPercent != 100 || w.Reset != nil {
		t.Fatalf("7d: %+v", w)
	}
	q, err = readQuota(strings.NewReader(`{"mode":"unrestricted","subscription":{"weekly_limit_usd":70,"weekly_usage_usd":7,"weekly_window_start":"2026-11-25T00:00:00Z","daily_limit_usd":null}}`), now)
	if err != nil || len(q.Windows) != 1 || q.Windows[0].Scope != "套餐共享" || q.Windows[0].RemainingPercent != 90 || q.Windows[0].Reset == nil || q.Windows[0].Reset.Day() != 2 {
		t.Fatal(q, err)
	}
	for _, payload := range []string{`{"mode":"unrestricted","balance":0}`, `{"mode":"quota_limited","rate_limits":[{"window":"5h","limit":10}]}`} {
		q, err := readQuota(strings.NewReader(payload), now)
		if err != nil || len(q.Windows) != 0 {
			t.Fatal(q, err)
		}
	}
	if _, err := readQuota(strings.NewReader(`{"message":"login first"}`), now); err == nil {
		t.Fatal("unexpected payload accepted")
	}
}
func TestGatewayAndKeyLifecycle(t *testing.T) {
	streamReady := make(chan bool, 1)
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-Api-Key")
		if key != "fixture-key" && key != "replacement-key" {
			w.WriteHeader(401)
			return
		}
		if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("client credentials forwarded")
		}
		switch r.URL.Path {
		case "/sub2api/v1/usage":
			io.WriteString(w, sampleUsage)
		case "/sub2api/v1/messages":
			body, _ := io.ReadAll(r.Body)
			if string(body) != "test-body" || r.URL.Query().Get("beta") != "true" || r.Header.Get("Anthropic-Beta") != "test-beta" {
				t.Error("request changed")
			}
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, "event: first\n")
			w.(http.Flusher).Flush()
			select {
			case <-streamReady:
			case <-time.After(4 * time.Second):
				t.Error("buffered stream")
			}
			io.WriteString(w, "data: last\n")
			return
		case "/sub2api/v1/models":
			if key == "replacement-key" {
				io.WriteString(w, `{"data":[]}`)
				return
			}
			w.Header().Set("Retry-After", "12")
			w.WriteHeader(429)
		case "/sub2api/v1/messages/count_tokens":
			jsonOut(w, 200, map[string]int{"input_tokens": 5})
		default:
			t.Errorf("unexpected upstream path %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer up.Close()
	target, _ := url.Parse(up.URL + "/sub2api")
	s, err := loadStore(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	api := httptest.NewUnstartedServer(nil)
	svc := service{store: s, host: api.Listener.Addr().String(), target: target, client: fixedClient(), admin: "admin-test", openDesktop: func(context.Context) error { return nil }}
	api.Config.Handler = svc.handler()
	api.Start()
	defer api.Close()
	get := func(method, path, token, body string) *http.Response {
		t.Helper()
		req, _ := http.NewRequest(method, api.URL+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Cookie", "sample=private")
		req.Header.Set("Anthropic-Beta", "test-beta")
		res, err := api.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	check := func(method, path, token, body string, want int) string {
		t.Helper()
		res := get(method, path, token, body)
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.StatusCode != want {
			t.Fatalf("%s: %d %s", path, res.StatusCode, b)
		}
		return string(b)
	}
	local := s.snapshot().Token
	check("GET", "/health", "", "", 200)
	check("GET", "/v1/models", "", "", 401)
	check("GET", "/v1/models", local, "", 503)
	check("POST", "/console/key", local, `{"key":"fixture-key"}`, 403)
	check("POST", "/console/key", svc.admin, `{"key":"fixture-key"}`, 200)
	check("POST", "/console/key", svc.admin, `{"key":"wrong-fixture"}`, 422)
	check("GET", "/console/quota", svc.admin, "", 200)
	if state := check("GET", "/console/state", svc.admin, "", 200); strings.Contains(state, "fixture-key") || strings.Contains(state, local) || strings.Contains(state, `"suffix"`) {
		t.Fatal("credentials in console state")
	}
	check("POST", "/v1/chat/completions", local, "", 404)
	check("POST", "/v1/messages/count_tokens", local, "{}", 200)
	res := get("POST", "/v1/messages?beta=true", local, "test-body")
	reader := bufio.NewReader(res.Body)
	line, err := reader.ReadString('\n')
	if err != nil || line != "event: first\n" {
		t.Fatal(line, err)
	}
	streamReady <- true
	last, _ := io.ReadAll(reader)
	res.Body.Close()
	if string(last) != "data: last\n" {
		t.Fatal(string(last))
	}
	res = get("GET", "/v1/models", local, "")
	res.Body.Close()
	if res.StatusCode != 429 || res.Header.Get("Retry-After") != "12" {
		t.Fatal("rate limit lost")
	}
	again, err := loadStore(s.dir, false)
	if err != nil || again.snapshot().Token != s.snapshot().Token || again.snapshot().Key != s.snapshot().Key || again.snapshot().Key != "fixture-key" {
		t.Fatal("rotation or restart lost valid key")
	}
	check("POST", "/console/key", svc.admin, `{"key":"replacement-key"}`, 200)
	check("POST", "/console/key", svc.admin, `{"key":"rejected-new-key"}`, 422)
	check("GET", "/v1/models", local, "", 200)
	restored, err := loadStore(s.dir, false)
	if err != nil || restored.snapshot().Key != "replacement-key" || restored.snapshot().Token != local {
		t.Fatal("validated replacement and local client token must survive restart")
	}

	st, _ := os.Stat(filepath.Join(s.dir, "credentials.json"))
	if st.Mode().Perm() != 0600 {
		t.Fatal(st.Mode())
	}
	check("DELETE", "/console/key", svc.admin, "", 204)
	check("GET", "/v1/models", local, "", 503)
}
func TestClientProfiles(t *testing.T) {
	menu := []menuModel{{ID: "claude-sonnet-5-5", Label: "Sonnet 5.5"}}
	dir := t.TempDir()
	if err := desktopProfile(dir, baseURL, "local-credential", menu); err != nil {
		t.Fatal(err)
	}
	meta := filepath.Join(dir, "configLibrary", "_meta.json")
	if err := mergeProfile(meta, map[string]any{"entries": []map[string]string{{"id": "another", "name": "custom"}}}); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := desktopProfile(dir, baseURL, "new-local", menu); err != nil {
			t.Fatal(err)
		}
	}
	var v struct {
		Applied string           `json:"appliedId"`
		Entries []map[string]any `json:"entries"`
	}
	b, _ := os.ReadFile(meta)
	if json.Unmarshal(b, &v) != nil || v.Applied != profileID || len(v.Entries) != 2 {
		t.Fatal(string(b))
	}
	b, _ = os.ReadFile(filepath.Join(dir, "configLibrary", profileID+".json"))
	if !strings.Contains(string(b), "new-local") {
		t.Fatal("old local key")
	}
	path, err := cliSettings(dir, baseURL, "local-credential", menu)
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Env map[string]string `json:"env"`
	}
	b, _ = os.ReadFile(path)
	if json.Unmarshal(b, &cfg) != nil || cfg.Env["ANTHROPIC_AUTH_TOKEN"] != "local-credential" || cfg.Env["ANTHROPIC_BASE_URL"] != baseURL {
		t.Fatal("invalid CLI settings")
	}
}

func TestImportOnlySameProvider(t *testing.T) {
	path := filepath.Join(t.TempDir(), "providers.json")
	for _, tc := range []struct {
		urls []string
		want bool
	}{
		{[]string{upstream}, true}, {[]string{upstream + "/v1/"}, true},
		{[]string{upstream, "https://different.invalid"}, true},
		{[]string{upstream + ".other"}, false}, {[]string{upstream, upstream}, false},
	} {
		var entries []map[string]string
		for i, u := range tc.urls {
			entries = append(entries, map[string]string{"anthropic": u, "key": []string{"fixture-a", "fixture-b"}[i]})
		}
		if err := privateJSON(path, map[string]any{"providers": entries}); err != nil {
			t.Fatal(err)
		}
		key, err := importMagpie(path)
		if (err == nil) != tc.want || tc.want && key != "fixture-a" {
			t.Fatalf("URLs %v, err %v", tc.urls, err)
		}
	}
}

package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProductionRelayRecordsActualStream(t *testing.T) {
	const nativeBody = "{\n  \"model\": \"native-client-id\", \"stream\": true, \"system\": \"original\", \"messages\": []\n}\n"
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "test-provider" {
			t.Error("wrong upstream credential")
		}
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != nativeBody {
			t.Error("request body changed in transit")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, s := range []string{
			`{"type":"message_start","message":{"model":"claude-opus-5-5","usage":{"input_tokens":12,"cache_read_input_tokens":80,"cache_creation_input_tokens":8,"output_tokens":0}}}`,
			`{"type":"content_block_delta","delta":{"text":"fixture reply"}}`,
			`{"type":"message_delta","usage":{"output_tokens":2}}`,
			`{"type":"message_stop"}`,
		} {
			io.WriteString(w, "data: "+s+"\r\n\r\n")
			w.(http.Flusher).Flush()
		}
	}))
	defer up.Close()
	target, _ := url.Parse(up.URL)
	store, err := loadStore(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.setKey("test-provider"); err != nil {
		t.Fatal(err)
	}
	l := httptest.NewUnstartedServer(nil)
	svc := service{store: store, admin: "test-admin", target: target, client: fixedClient(), host: l.Listener.Addr().String()}
	l.Config.Handler = svc.handler()
	l.Start()
	defer l.Close()
	post := func(path, key, data string) *http.Response {
		t.Helper()
		req, _ := http.NewRequest("POST", l.URL+path, strings.NewReader(data))
		req.Header.Set("Authorization", "Bearer "+key)
		res, err := l.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	res := post("/console/preferences", svc.admin, `{"appearance":"dark","modelMode":"custom","cliModel":"retired-override"}`)
	res.Body.Close()
	if res.StatusCode != 204 {
		t.Fatal(res.StatusCode)
	}
	restored, err := loadStore(store.dir, false)
	if err != nil || len(restored.prefs) != 1 || restored.prefs["appearance"] != "dark" {
		t.Fatal("keep unrelated preferences when an old client saves")
	}
	res = post("/v1/messages", clientToken(store.snapshot().Token, "cli"), nativeBody)
	raw, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil || !strings.Contains(string(raw), "fixture reply") {
		t.Fatal("SSE not preserved", err)
	}
	store.mu.RLock()
	record := store.records["cli"]
	store.mu.RUnlock()
	if record.Model != "claude-opus-5-5" || record.First == nil || !record.Complete || record.Usage.Read == nil || *record.Usage.Read != 80 || *record.Usage.Output != 2 {
		t.Fatalf("unexpected measurements: %+v", record)
	}
	res = post("/console/preferences", svc.admin, `{"appearance":"absent"}`)
	res.Body.Close()
	if res.StatusCode != 400 {
		t.Fatal("accepted invalid appearance")
	}
	if err := store.setKey("different-key"); err != nil {
		t.Fatal(err)
	}
	store.remember("cli", 1, requestRecord{Started: time.Now()})
	if len(store.records) != 0 {
		t.Fatal("old key measurements reappeared")
	}
}
func TestReleaseVersions(t *testing.T) {
	if !newer("v1.10.0") || newer("v1.1.99") || newer("v"+version) || newer("no-tag") {
		t.Fatal("invalid version ordering")
	}
}

func TestNativeRequestsPassThrough(t *testing.T) {
	const raw = "{\n  \"system\": [{\"type\":\"text\",\"text\":\"客户端原生提示\",\"cache_control\":{\"type\":\"ephemeral\"}}],\n  \"messages\": [{\"role\":\"user\",\"content\":\"hello\"}], \"model\": \"client-model-unchanged\", \"tools\": [], \"metadata\":{\"key\":\"value\"}\n}\n"
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "preferences.json"), []byte(`{"modelMode":"custom","desktopModel":"claude-fable-5-2","cliModel":"claude-opus-5-5","quotaMode":"custom"}`), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := loadStore(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.prefs) != 1 || s.prefs["quotaMode"] != "custom" {
		t.Fatal("legacy model preferences still active")
	}
	if err = s.setKey("fixture-upstream"); err != nil {
		t.Fatal(err)
	}
	for _, client := range []string{"desktop", "cli", "legacy"} {
		for _, path := range []string{"/v1/messages", "/v1/messages/count_tokens"} {
			for _, encoding := range []string{"", "gzip"} {
				t.Run(client+path+"/"+encoding, func(t *testing.T) {
					want := []byte(raw)
					if encoding == "gzip" {
						var b bytes.Buffer
						gz := gzip.NewWriter(&b)
						if _, err := gz.Write(want); err != nil {
							t.Fatal(err)
						}
						if err := gz.Close(); err != nil {
							t.Fatal(err)
						}
						want = b.Bytes()
					}
					version := "2023-06-01"
					if encoding == "" {
						version = ""
					}
					up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						got, err := io.ReadAll(r.Body)
						if err != nil || !bytes.Equal(got, want) {
							t.Error("received different bytes")
						}
						if r.URL.Path != "/sub2api"+path || r.URL.RawQuery != "beta=true" || r.Header.Get("Content-Encoding") != encoding || r.Header.Get("Anthropic-Version") != version || r.Header.Get("Anthropic-Beta") != "native-beta" {
							t.Error("altered native protocol values")
						}
						if r.Header.Get("X-Api-Key") != "fixture-upstream" || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
							t.Error("incorrect upstream auth")
						}
						w.WriteHeader(422)
						io.WriteString(w, `{"error":"test upstream validation"}`)
					}))
					defer up.Close()
					target, _ := url.Parse(up.URL + "/sub2api")
					svc := service{store: s, target: target, client: fixedClient(), host: "127.0.0.1:1234"}
					req := httptest.NewRequest("POST", "http://"+svc.host+path+"?beta=true", bytes.NewReader(want))
					token := s.snapshot().Token
					if client != "legacy" {
						token = clientToken(token, client)
					}
					req.Header.Set("Authorization", "Bearer "+token)
					req.Header.Set("Cookie", "local=secret")
					req.Header.Set("Anthropic-Beta", "native-beta")
					req.Header.Set("Content-Type", "application/json")
					if version != "" {
						req.Header.Set("Anthropic-Version", version)
					}
					if encoding != "" {
						req.Header.Set("Content-Encoding", encoding)
					}
					w := httptest.NewRecorder()
					svc.handler().ServeHTTP(w, req)
					if w.Code != 422 || w.Body.String() != `{"error":"test upstream validation"}` {
						t.Fatal("upstream validation response was not preserved")
					}
				})
			}
		}
	}
}

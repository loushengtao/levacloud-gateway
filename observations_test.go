package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestProductionRelayRecordsActualStream(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "test-provider" {
			t.Error("wrong upstream credential")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body["model"] != "claude-opus-5-5" || body["stream"] != true || body["max_tokens"] != float64(12) {
			t.Error("model override changed unrelated fields")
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
	res := post("/console/preferences", svc.admin, `{"modelMode":"custom","cliModel":"claude-opus-5-5"}`)
	res.Body.Close()
	if res.StatusCode != 204 {
		t.Fatal(res.StatusCode)
	}
	restored, err := loadStore(store.dir, false)
	if err != nil || restored.effectiveModel("cli") != "claude-opus-5-5" {
		t.Fatal("could not restore custom model")
	}
	if restored.effectiveModel("desktop") != "claude-fable-5-2" {
		t.Fatal("changed other client's default")
	}
	res = post("/v1/messages", clientToken(store.snapshot().Token, "cli"), `{"model":"old-id","stream":true,"max_tokens":12,"messages":[]}`)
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
	res = post("/console/preferences", svc.admin, `{"cliModel":"absent"}`)
	res.Body.Close()
	if res.StatusCode != 400 {
		t.Fatal("accepted unknown model")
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

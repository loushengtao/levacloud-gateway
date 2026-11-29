package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestOrderedPlanMenu(t *testing.T) {
	calls := 0
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/sub2api/v1/models" || r.Header.Get("X-Api-Key") != "bound-fixture" || r.Header.Get("X-Pigeon-Model-Menu") != "1" {
			t.Error("catalog request does not match contract")
		}
		calls++
		w.Header().Set("Content-Type", "application/json")
		if calls == 1 {
			jsonOut(w, 200, map[string]any{"data": []menuModel{{ID: "a", Label: "A"}, {ID: "hidden"}}, "has_more": true, "last_id": "hidden", "pigeon_model_ids": []string{"b", "not-authorized", "a", "b"}})
			return
		}
		if r.URL.Query().Get("after_id") != "hidden" {
			t.Error("lost page cursor")
		}
		jsonOut(w, 200, map[string]any{"data": []menuModel{{ID: "b"}}})
	}))
	defer api.Close()
	got, err := loadModelMenu(context.Background(), api.URL+"/sub2api", "bound-fixture")
	if err != nil || !reflect.DeepEqual(got, []menuModel{{ID: "b", Label: "b"}, {ID: "a", Label: "A"}}) {
		t.Fatal(got, err)
	}
	dir := t.TempDir()
	if err := desktopProfile(dir, "http://127.0.0.1:3426", "local", got); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "configLibrary", profileID+".json")
	read := func(path string) map[string]any {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var v map[string]any
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	desktop := read(file)
	models := desktop["inferenceModels"].([]any)
	if len(models) != 2 || models[0].(map[string]any)["name"] != "b" || desktop["modelDiscoveryEnabled"] != false {
		t.Fatal(desktop)
	}
	path, err := cliSettings(dir, "http://127.0.0.1:3426", "local", got)
	if err != nil {
		t.Fatal(err)
	}
	cfg := read(path)
	picker := cfg["modelPicker"].(map[string]any)
	rows := picker["options"].([]any)
	if len(rows) != 2 || rows[0].(map[string]any)["model"] != "b" || picker["replaceBuiltInOptions"] != true || cfg["model"] != nil || cfg["env"].(map[string]any)["ANTHROPIC_MODEL"] != nil {
		t.Fatal(cfg)
	}
	// A later offline launch drops the old Pigeon menu rather than keeping models from a previous key.
	if err := desktopProfile(dir, "http://127.0.0.1:3426", "local", nil); err != nil {
		t.Fatal(err)
	}
	if _, present := read(file)["inferenceModels"]; present {
		t.Fatal("stale desktop menu")
	}
	if _, err := cliSettings(dir, "http://127.0.0.1:3426", "local", nil); err != nil {
		t.Fatal(err)
	}
	if _, present := read(path)["modelPicker"]; present {
		t.Fatal("stale CLI menu")
	}
}

func TestPlanMenuCompatibility(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
		want       []string
		fail       bool
	}{
		{"legacy", `{"data":[{"id":"old"},{"id":"claude-opus-5-5"},{"id":"claude-sonnet-5-5"}]}`, 200, []string{"claude-sonnet-5-5", "claude-opus-5-5"}, false},
		{"unfamiliar", `{"data":[{"id":"a"},{"id":"a"},{"id":"b"},{"id":"c"},{"id":"d"},{"id":"e"}]}`, 200, []string{"a", "b", "c", "d"}, false},
		{"empty", `{"data":[{"id":"visible-upstream"}],"pigeon_model_ids":[]}`, 200, nil, true},
		{"no intersection", `{"data":[{"id":"allowed"}],"pigeon_model_ids":["not-allowed"]}`, 200, nil, true},
		{"bad type", `{"data":[{"id":"a"}],"pigeon_model_ids":null}`, 200, nil, true},
		{"invalid key", "", 401, nil, true}, {"denied", "", 403, nil, true}, {"temporary outage", "", 503, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer api.Close()
			models, err := loadModelMenu(context.Background(), api.URL, "fixture")
			var ids []string
			for _, m := range models {
				ids = append(ids, m.ID)
			}
			if (err != nil) != tc.fail || !reflect.DeepEqual(ids, tc.want) {
				t.Fatal(ids, err)
			}
		})
	}
}

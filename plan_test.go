package main

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCustomerPlanLabel(t *testing.T) {
	for source, want := range map[string]string{"Pro Plan": "Pro Plan", "Claude Max 5x": "Max Plan", "ultra套餐": "Ultra Plan", "Enterprise": "Enterprise Plan", "钱包余额": "", "满血号池": "", "proxy": "", "pro/max": "", "private-Max-account": "", "": ""} {
		if got := customerTier(source); got != want {
			t.Errorf("%q: got %q, want %q", source, got, want)
		}
	}
	q, err := readQuota(strings.NewReader(`{"mode":"unrestricted","planName":"Max Plan"}`), time.Now())
	if err != nil || q.RoutePlan != "Max Plan" {
		t.Fatal("expected tier from usage response", q, err)
	}
}
func TestBillingTier(t *testing.T) {
	for _, tc := range []struct {
		code       int
		body, want string
		failed     bool
	}{
		{200, `{"group_name":"Ultra Plan","group_description":"private"}`, "Ultra Plan", false},
		{200, `{"group_name":"private-pool"}`, "", false}, {404, "", "", false}, {502, "", "", true}, {200, "{", "", true},
	} {
		t.Run(fmt.Sprintf("%d-%s", tc.code, tc.want), func(t *testing.T) {
			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/sub2api/v1/sub2api/billing" || r.URL.Query().Get("include") != "group" || r.Header.Get("X-Api-Key") != "fixture-key" {
					t.Error("unexpected billing request")
				}
				w.WriteHeader(tc.code)
				fmt.Fprint(w, tc.body)
			}))
			defer origin.Close()
			label, err := billingTier(context.Background(), fixedClient(), origin.URL+"/sub2api", "fixture-key")
			if (err != nil) != tc.failed || label != tc.want {
				t.Fatalf("%q, %v", label, err)
			}
		})
	}
}

func TestFableAndGeneralKeyWindowsAreDistinct(t *testing.T) {
	raw := `{"mode":"quota_limited","planName":"UltraPlan","rate_limits":[
 {"window":"7d","model":"claude-fable-5-2","limit":50,"used":50,"remaining":0,"unit":"requests","reset_at":"2026-12-01T01:00:00Z"},
 {"window":"7d","model":"other-model","limit":1,"used":1},
 {"window":"7d","limit":300,"used":25},
 {"window":"5h","limit":10,"used":0}
 ]}`
	q, err := readQuota(strings.NewReader(raw), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if q.RoutePlan != "Ultra Plan" || len(q.Windows) != 3 {
		t.Fatalf("unexpected quota: %+v", q)
	}
	if q.Windows[0].ID != "5h" || q.Windows[0].RemainingPercent != 100 || q.Windows[1].ID != "7d" || math.Abs(q.Windows[1].UsedPercent-100*25.0/300.0) > 1e-8 {
		t.Fatalf("general windows mixed with model quotas: %+v", q.Windows)
	}
	f := q.Windows[2]
	if f.ID != "7d-fable" || f.RemainingPercent != 0 || f.UsedPercent != 100 || f.Reset == nil {
		t.Fatal(f)
	}
	for _, id := range []string{"7d-fable", "7d_oi"} {
		if keyWindow(id, "") != "7d-fable" {
			t.Fatal(id)
		}
	}
	q, err = readQuota(strings.NewReader(`{"mode":"unrestricted","balance":5,"seven_day_fable":{"utilization":91}}`), time.Now())
	if err != nil || len(q.Windows) > 0 {
		t.Fatal("account-level utilization is not a key quota", q, err)
	}
}

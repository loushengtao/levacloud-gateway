package main

import (
	"context"
	"fmt"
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

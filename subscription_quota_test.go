package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestPercentOnlySubscriptionQuotas(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		data, plan string
		ids        []string
		left       []float64
	}{
		{`{"mode":"user_subscription","isValid":true,"status":"active","plan_code":"pro","plan_name":"Pro","expires_at":"2026-12-28T12:34:54.023638925Z","five_hour":{"used_percent":0,"remaining_percent":100,"window_start":null},"weekly":{"used_percent":0,"remaining_percent":100,"window_start":null}}`, "Pro Plan", []string{"5h", "7d"}, []float64{100, 100}},
		{`{"mode":"subscription_key","plan_name":"Max 5x","five_hour":{"used_percent":25,"reset_at":"2026-12-01T01:02:03Z"},"weekly":{"remaining_percent":0},"daily":{"remaining_percent":34.5}}`, "Max Plan", []string{"5h", "7d", "1d"}, []float64{75, 0, 34.5}},
		{`{"mode":"user_subscription","plan_code":"ultra","five_hour":{},"weekly":{"used_percent":101},"fable_weekly":{"remaining_percent":82.5}}`, "Ultra Plan", []string{"7d-fable"}, []float64{82.5}},
	} {
		q, err := readQuota(strings.NewReader(tc.data), now)
		if err != nil || q.RoutePlan != tc.plan || len(q.Windows) != len(tc.ids) {
			t.Fatalf("%s: %+v, %v", tc.plan, q, err)
		}
		for i, w := range q.Windows {
			if w.ID != tc.ids[i] || w.RemainingPercent != tc.left[i] || w.UsedPercent != 100-tc.left[i] {
				t.Fatalf("%s: %+v", tc.plan, w)
			}
		}
		if tc.plan == "Pro Plan" && (q.Windows[0].Reset != nil || q.Windows[1].Reset != nil || q.Expires == nil) {
			t.Fatal("absent reset time must stay absent")
		}
		if tc.plan == "Max Plan" && q.Windows[0].Reset == nil {
			t.Fatal("upstream reset time was lost")
		}
	}
}
func TestDisplayQuotaDoesNotExposeInternalBilling(t *testing.T) {
	for _, raw := range []string{
		`{"mode":"unrestricted","balance":1234.56789,"planName":"private-admin-group"}`,
		`{"mode":"quota_limited","rate_limits":[{"window":"5h","limit":1234.56789,"used":0,"unit":"USD"}]}`,
	} {
		q, err := readQuota(strings.NewReader(raw), time.Now())
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(q)
		if err != nil {
			t.Fatal(err)
		}
		for _, hidden := range []string{"1234.56789", "private-admin-group", "USD", "balance", "limit", "suffix"} {
			if strings.Contains(string(b), hidden) {
				t.Errorf("display payload contains %q", hidden)
			}
		}
	}
}

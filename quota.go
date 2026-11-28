package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Only user-facing percentages cross the console boundary. Legacy upstream
// amounts are used locally to calculate them.
type window struct {
	ID               string     `json:"id"`
	Label            string     `json:"label"`
	Scope            string     `json:"scope"`
	UsedPercent      float64    `json:"usedPercent"`
	RemainingPercent float64    `json:"remainingPercent"`
	Reset            *time.Time `json:"reset,omitempty"`
}
type quota struct {
	invalid   bool       // Internal only: a status query may succeed for an expired credential.
	RoutePlan string     `json:"routePlan,omitempty"`
	Windows   []window   `json:"windows"`
	Status    string     `json:"status,omitempty"`
	Wallet    bool       `json:"wallet,omitempty"`
	Expires   *time.Time `json:"expires,omitempty"`
	Checked   time.Time  `json:"checked"`
}
type percentWindow struct {
	Used      *float64   `json:"used_percent"`
	Remaining *float64   `json:"remaining_percent"`
	Reset     *time.Time `json:"reset_at"`
}

func (q *quota) addPercent(id, label, scope string, p *percentWindow) {
	if p == nil || (p.Used == nil && p.Remaining == nil) {
		return
	}
	for _, v := range []*float64{p.Used, p.Remaining} {
		if v != nil && (*v < 0 || *v > 100) {
			return
		}
	}
	var used, left float64
	if p.Used != nil {
		used = *p.Used
		left = 100 - used
	}
	if p.Remaining != nil {
		left = *p.Remaining
		if p.Used == nil {
			used = 100 - left
		}
	}
	q.Windows = append(q.Windows, window{ID: id, Label: label, Scope: scope, UsedPercent: used, RemainingPercent: left, Reset: p.Reset})
}

type amounts struct {
	Limit     *float64 `json:"limit"`
	Used      *float64 `json:"used"`
	Remaining *float64 `json:"remaining"`
}
type usageReply struct {
	PlanCode    string         `json:"plan_code"`
	PlanName    string         `json:"plan_name"`
	FiveHour    *percentWindow `json:"five_hour"`
	Weekly      *percentWindow `json:"weekly"`
	Daily       *percentWindow `json:"daily"`
	FableWeekly *percentWindow `json:"fable_weekly"`
	Mode        string         `json:"mode"`
	Valid       *bool          `json:"isValid"`
	Status      string         `json:"status"`
	Plan        string         `json:"planName"`
	Balance     *float64       `json:"balance"`
	Expires     *time.Time     `json:"expires_at"`
	Total       *amounts       `json:"quota"`
	Limits      []struct {
		amounts
		Period string     `json:"window"`
		Model  string     `json:"model"`
		Reset  *time.Time `json:"reset_at"`
	} `json:"rate_limits"`
	Subscription *struct {
		DayUsed    *float64   `json:"daily_usage_usd"`
		DayLimit   *float64   `json:"daily_limit_usd"`
		WeekUsed   *float64   `json:"weekly_usage_usd"`
		WeekLimit  *float64   `json:"weekly_limit_usd"`
		MonthUsed  *float64   `json:"monthly_usage_usd"`
		MonthLimit *float64   `json:"monthly_limit_usd"`
		WeekStart  *time.Time `json:"weekly_window_start"`
		Expires    *time.Time `json:"expires_at"`
	} `json:"subscription"`
}

// Only the authenticated key's rate_limits collection reaches this decoder.
func keyWindow(period, model string) string {
	model = strings.ToLower(strings.TrimSpace(model))
	if period == "7d-fable" || period == "7d_oi" {
		return "7d-fable"
	}
	if model == "" {
		return period
	}
	if period == "7d" && (model == "fable" || strings.HasPrefix(model, "claude-fable-")) {
		return "7d-fable"
	}
	return ""
}

func readQuota(body io.Reader, now time.Time) (quota, error) {
	var r usageReply
	if err := json.NewDecoder(io.LimitReader(body, 4<<20)).Decode(&r); err != nil {
		return quota{}, errors.New("供应商返回了无法识别的额度数据")
	}
	q := quota{RoutePlan: customerTier(r.Plan), Status: r.Status, Windows: []window{}, Wallet: r.Balance != nil, Expires: r.Expires, Checked: now}
	q.invalid = r.Valid != nil && !*r.Valid
	if q.invalid && q.Status == "" {
		q.Status = "disabled"
	}
	switch r.Mode {
	case "user_subscription", "subscription_key":
		q.RoutePlan = customerTier(r.PlanCode)
		if q.RoutePlan == "" {
			q.RoutePlan = customerTier(r.PlanName)
		}
		q.Wallet = false
		q.addPercent("5h", "5 小时额度", "订阅", r.FiveHour)
		q.addPercent("7d", "7 天周额度", "订阅", r.Weekly)
		if q.RoutePlan == "Ultra Plan" {
			q.addPercent("7d-fable", "Fable 专属周额度", "订阅", r.FableWeekly)
		}
		q.addPercent("1d", "日额度", "订阅", r.Daily)
		return q, nil
	case "quota_limited", "unrestricted":
	default:
		return quota{}, errors.New("供应商返回了无法识别的额度数据")
	}
	add := func(id, label, scope string, a amounts, reset *time.Time) {
		if a.Limit == nil || *a.Limit <= 0 || a.Used == nil || *a.Used < 0 {
			return
		}
		left := max(0, *a.Limit-*a.Used)
		if a.Remaining != nil {
			left = max(0, *a.Remaining)
		}
		q.Windows = append(q.Windows, window{ID: id, Label: label, Scope: scope, UsedPercent: 100 * min(1, *a.Used / *a.Limit), RemainingPercent: 100 * min(1, left / *a.Limit), Reset: reset})
	}
	for _, p := range []struct{ id, label string }{{"5h", "5 小时额度"}, {"7d", "7 天周额度"}, {"7d-fable", "Fable 专属周额度"}, {"1d", "日额度"}} {
		for _, v := range r.Limits {
			if keyWindow(v.Period, v.Model) == p.id {
				add(p.id, p.label, "个人", v.amounts, v.Reset)
				break
			}
		}
	}
	if r.Total != nil {
		add("total", "总额度", "个人", *r.Total, nil)
	}
	if s := r.Subscription; s != nil {
		var reset *time.Time
		if s.WeekStart != nil {
			t := s.WeekStart.Add(7 * 24 * time.Hour)
			if t.After(now) {
				reset = &t
			}
		}
		add("7d", "7 天周额度", "套餐共享", amounts{Limit: s.WeekLimit, Used: s.WeekUsed}, reset)
		add("1d", "日额度", "套餐共享", amounts{Limit: s.DayLimit, Used: s.DayUsed}, nil)
		add("month", "月额度", "套餐共享", amounts{Limit: s.MonthLimit, Used: s.MonthUsed}, nil)
		if s.Expires != nil {
			q.Expires = s.Expires
		}
	}
	return q, nil
}

func fetchQuota(ctx context.Context, client *http.Client, base, key string) (quota, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", base+"/v1/usage?days=1", nil)
	if err != nil {
		return quota{}, err
	}
	req.Header.Set("x-api-key", key)
	resp, err := client.Do(req)
	if err != nil {
		return quota{}, errors.New("无法连接 Levacloud，请检查网络后重试")
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 200:
		return readQuota(resp.Body, time.Now())
	case 401, 403:
		return quota{}, fmt.Errorf("访问凭证验证失败（HTTP %d），请核对凭证及订阅权限", resp.StatusCode)
	case 429:
		return quota{}, errors.New("额度查询过于频繁，请稍后刷新")
	default:
		return quota{}, fmt.Errorf("Levacloud 额度查询失败（HTTP %d）", resp.StatusCode)
	}
}

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

type window struct {
	ID        string     `json:"id"`
	Label     string     `json:"label"`
	Scope     string     `json:"scope"`
	Limit     float64    `json:"limit"`
	Used      float64    `json:"used"`
	Remaining float64    `json:"remaining"`
	Reset     *time.Time `json:"reset,omitempty"`
}
type quota struct {
	RoutePlan string     `json:"routePlan,omitempty"`
	Windows   []window   `json:"windows"`
	Plan      string     `json:"plan,omitempty"`
	Status    string     `json:"status,omitempty"`
	Balance   *float64   `json:"balance,omitempty"`
	Expires   *time.Time `json:"expires,omitempty"`
	Checked   time.Time  `json:"checked"`
}
type amounts struct {
	Limit     *float64 `json:"limit"`
	Used      *float64 `json:"used"`
	Remaining *float64 `json:"remaining"`
}
type usageReply struct {
	Mode    string     `json:"mode"`
	Valid   *bool      `json:"isValid"`
	Status  string     `json:"status"`
	Plan    string     `json:"planName"`
	Balance *float64   `json:"balance"`
	Expires *time.Time `json:"expires_at"`
	Total   *amounts   `json:"quota"`
	Limits  []struct {
		amounts
		Period string     `json:"window"`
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

func readQuota(body io.Reader, now time.Time) (quota, error) {
	var r usageReply
	if err := json.NewDecoder(io.LimitReader(body, 4<<20)).Decode(&r); err != nil || (r.Mode != "quota_limited" && r.Mode != "unrestricted") {
		return quota{}, errors.New("供应商返回了无法识别的额度数据")
	}
	q := quota{RoutePlan: customerTier(r.Plan), Plan: r.Plan, Status: r.Status, Windows: []window{}, Balance: r.Balance, Expires: r.Expires, Checked: now}
	if r.Valid != nil && !*r.Valid && q.Status == "" {
		q.Status = "disabled"
	}
	add := func(id, label, scope string, a amounts, reset *time.Time) {
		if a.Limit == nil || *a.Limit <= 0 || a.Used == nil || *a.Used < 0 {
			return
		}
		left := max(0, *a.Limit-*a.Used)
		if a.Remaining != nil {
			left = max(0, *a.Remaining)
		}
		q.Windows = append(q.Windows, window{id, label, scope, *a.Limit, *a.Used, left, reset})
	}
	for _, p := range []struct{ id, label string }{{"5h", "5 小时额度"}, {"7d", "周额度"}, {"1d", "日额度"}} {
		for _, v := range r.Limits {
			if v.Period == p.id {
				add(p.id, p.label, "Key", v.amounts, v.Reset)
				break
			}
		}
	}
	if r.Total != nil {
		add("total", "总额度", "Key", *r.Total, nil)
	}
	if s := r.Subscription; s != nil {
		var reset *time.Time
		if s.WeekStart != nil {
			t := s.WeekStart.Add(7 * 24 * time.Hour)
			if t.After(now) {
				reset = &t
			}
		}
		add("7d", "周额度", "套餐共享", amounts{Limit: s.WeekLimit, Used: s.WeekUsed}, reset)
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
		return quota{}, fmt.Errorf("Levacloud 拒绝了此 Key（HTTP %d），请核对密钥及访问权限", resp.StatusCode)
	case 429:
		return quota{}, errors.New("额度查询过于频繁，请稍后刷新")
	default:
		return quota{}, fmt.Errorf("Levacloud 额度查询失败（HTTP %d）", resp.StatusCode)
	}
}

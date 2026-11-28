package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func run() error {
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir = filepath.Join(dir, "Levacloud Gateway")
	args := os.Args[1:]
	if len(args) > 0 && !strings.HasPrefix(args[0], "-psn_") {
		if args[0] != "claude" && args[0] != "quota" {
			return errors.New("用法：pigeon [claude [参数…] | quota]")
		}
		s, err := loadStore(dir, false)
		if err != nil {
			return errors.New("请先打开 Pigeon初始化本机网关")
		}
		if args[0] == "claude" {
			return launchCLI(s, args[1:])
		}
		c := s.snapshot()
		if c.Key == "" {
			return errors.New("请先在应用中绑定 Key")
		}
		q, err := fetchQuota(context.Background(), fixedClient(), baseURL, c.Token)
		if err != nil {
			return fmt.Errorf("请确认网关正在运行：%w", err)
		}
		tier := q.RoutePlan
		if tier == "" {
			tier, _ = billingTier(context.Background(), fixedClient(), upstream, c.Key)
		}
		if tier == "" && q.Balance != nil {
			tier = "Ultra Plan"
			fmt.Println(tier + "（默认展示）")
		} else if tier != "" {
			fmt.Println(tier)
		}
		if q.Balance != nil {
			fmt.Printf("可用余额 $%.4f USD\n", *q.Balance)
		}
		if q.Status != "" {
			fmt.Println("Key 状态", q.Status)
		}
		for _, w := range q.Windows {
			fmt.Printf("%s · %s　已用 %s / %s　剩余 %s", w.Scope, w.Label, w.amount(w.Used), w.amount(w.Limit), w.amount(w.Remaining))
			if w.Reset != nil {
				fmt.Printf("　重置 %s", w.Reset.Local().Format("01-02 15:04 MST"))
			}
			fmt.Println()
		}
		periods := map[string]string{"5h": "5 小时额度", "7d": "7 天周额度", "7d-fable": "Fable 专属周额度"}
		for _, id := range []string{"5h", "7d", "7d-fable"} {
			if id == "7d-fable" && tier != "Ultra Plan" {
				continue
			}
			found := false
			for _, w := range q.Windows {
				if w.ID == id {
					found = true
				}
			}
			if !found {
				fmt.Println(periods[id], "供应商未提供")
			}
		}
		return nil
	}
	l, err := net.Listen("tcp4", address)
	if err != nil {
		return fmt.Errorf("无法启动网关，端口 %s 正在使用或不可用：%w", address, err)
	}
	defer l.Close()
	s, err := loadStore(dir, true)
	if err != nil {
		return err
	}
	target, _ := url.Parse(upstream)
	svc := &service{store: s, admin: randomToken(), client: fixedClient(), target: target, host: address}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	configRoot := os.Getenv("XDG_CONFIG_HOME")
	if configRoot == "" {
		configRoot = filepath.Join(home, ".config")
	}
	svc.importPath = filepath.Join(configRoot, "magpie", "providers.json")
	svc.openDesktop = func() error { return launchDesktop(dir, baseURL, clientToken(s.snapshot().Token, "desktop")) }
	server := localServer(svc.handler())
	go server.Serve(l)
	showWindow(baseURL + "/#" + svc.admin)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
func main() {
	runtime.LockOSThread()
	if err := run(); err != nil {
		if len(os.Args) == 1 {
			showError(err.Error())
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

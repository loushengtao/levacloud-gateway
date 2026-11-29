package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func launchDesktop(dir, base, token string, menu []menuModel) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	app := ""
	for _, candidate := range []string{"/Applications/Claude.app", filepath.Join(home, "Applications", "Claude.app")} {
		if _, err := os.Stat(filepath.Join(candidate, "Contents", "MacOS", "Claude")); err == nil {
			app = candidate
			break
		}
	}
	if app == "" {
		return errors.New("未找到 Claude Desktop，请先安装 Claude.app")
	}
	dir = filepath.Join(dir, "Claude-Levacloud-3p")
	if err := desktopProfile(dir, base, token, menu); err != nil {
		return err
	}
	cmd := exec.Command("/usr/bin/open", "-n", "-a", app, "--args", "--user-data-dir="+dir)
	return cmd.Run()
}

func findClaudeCLI() (string, []string, error) { p, err := exec.LookPath("claude"); return p, nil, err }
func runClaudeCLI(bin string, args []string) error {
	return syscall.Exec(bin, append([]string{"claude"}, args...), os.Environ())
}

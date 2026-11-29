package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

func findClaudeCLI() (string, []string, error) {
	if bin, err := exec.LookPath("claude.exe"); err == nil {
		return bin, nil, nil
	}
	home, err := os.UserHomeDir()
	if err == nil {
		bin := filepath.Join(home, ".local", "bin", "claude.exe")
		if regular(bin) {
			return bin, nil, nil
		}
	}
	// Older npm installs expose a cmd shim. Invoke Node with an argument array
	// instead of interpreting user-supplied Claude arguments through cmd.exe.
	if shim, err := exec.LookPath("claude.cmd"); err == nil {
		script := filepath.Join(filepath.Dir(shim), "node_modules", "@anthropic-ai", "claude-code", "cli.js")
		if node, err := exec.LookPath("node.exe"); err == nil && regular(script) {
			return node, []string{script}, nil
		}
	}
	return "", nil, errors.New("找不到 Claude Code CLI")
}
func runClaudeCLI(bin string, args []string) error {
	cmd := exec.Command(bin, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	// Claude receives the console events directly. Keep this parent alive until
	// the child has handled Ctrl+C and returned its own exit status.
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	defer signal.Stop(interrupts)
	return cmd.Run()
}
func regular(path string) bool { st, err := os.Stat(path); return err == nil && st.Mode().IsRegular() }

var claudeAUMID = regexp.MustCompile(`^(Claude|AnthropicPBC\.Claude)_[A-Za-z0-9]+![A-Za-z0-9._-]+$`)

func storeDesktop() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ps := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	const lookup = `Get-StartApps | Where-Object { $_.AppID -match '^(Claude|AnthropicPBC\.Claude)_[A-Za-z0-9]+!' } | Select-Object -First 1 -ExpandProperty AppID`
	cmd := exec.CommandContext(ctx, ps, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", lookup)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	raw, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("无法查询已安装的 Claude Desktop: %w", err)
	}
	id := strings.TrimSpace(string(raw))
	if !claudeAUMID.MatchString(id) {
		return "", errors.New("找不到 Claude Desktop，请先安装并打开一次")
	}
	return id, nil
}
func launchDesktop(_, base, token string, menu []menuModel) error {
	local, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	roots := []string{local}
	var launch *exec.Cmd
	for _, path := range []string{filepath.Join(local, "AnthropicClaude", "claude.exe"), filepath.Join(local, "Programs", "Claude", "Claude.exe")} {
		if regular(path) {
			launch = exec.Command(path)
			break
		}
	}
	if launch == nil {
		id, err := storeDesktop()
		if err != nil {
			return err
		}
		family, _, _ := strings.Cut(id, "!")
		// Some MSIX releases read the virtualized LocalCache copy, others use
		// the real LocalAppData. Populate the same named profile in both.
		roots = append(roots, filepath.Join(local, "Packages", family, "LocalCache", "Local"))
		launch = exec.Command(filepath.Join(os.Getenv("SystemRoot"), "explorer.exe"), `shell:AppsFolder\`+id)
	}
	for _, root := range roots {
		if err := desktopProfile(filepath.Join(root, "Claude-3p"), base, token, menu); err != nil {
			return err
		}
		if err := mergeProfile(filepath.Join(root, "Claude", "claude_desktop_config.json"), map[string]any{"deploymentMode": "3p"}); err != nil {
			return err
		}
	}
	if err := launch.Start(); err != nil {
		return err
	}
	return launch.Process.Release()
}

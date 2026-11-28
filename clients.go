package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// Magpie's isolated desktop uses a user-data-dir ending in -3p. Desktop
// then reads its configLibrary here, alongside its own deploymentMode.
const profileID = "85a55331-7420-4974-87b2-5276e32cb9f1"

func mergeProfile(path string, updates map[string]any) error {
	values := map[string]any{}
	b, err := os.ReadFile(path)
	if err == nil {
		if json.Unmarshal(b, &values) != nil || values == nil {
			return fmt.Errorf("无法读取专属配置 %s", filepath.Base(path))
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for k, v := range updates {
		values[k] = v
	}
	return privateJSON(path, values)
}
func desktopProfile(dir, base, token string) error {
	library := filepath.Join(dir, "configLibrary")
	if err := mergeProfile(filepath.Join(library, profileID+".json"), map[string]any{
		"inferenceProvider": "gateway", "inferenceGatewayBaseUrl": base, "inferenceGatewayApiKey": token,
		"inferenceGatewayAuthScheme": "bearer", "disableDeploymentModeChooser": true,
	}); err != nil {
		return err
	}
	// This directory belongs to the dedicated launcher. Retain other entries
	// added in Desktop, as well as any unknown metadata on its own entry.
	meta := filepath.Join(library, "_meta.json")
	var doc struct {
		Entries []map[string]any `json:"entries"`
	}
	if b, err := os.ReadFile(meta); err == nil {
		if err := json.Unmarshal(b, &doc); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	found := false
	for _, e := range doc.Entries {
		if e["id"] == profileID {
			found = true
		}
	}
	if !found {
		doc.Entries = append(doc.Entries, map[string]any{"id": profileID, "name": "Levacloud"})
	}
	if err := mergeProfile(meta, map[string]any{"entries": doc.Entries, "appliedId": profileID}); err != nil {
		return err
	}
	return mergeProfile(filepath.Join(dir, "claude_desktop_config.json"), map[string]any{"deploymentMode": "3p"})
}
func launchDesktop(dir, base, token string) error {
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
	if err := desktopProfile(dir, base, token); err != nil {
		return err
	}
	cmd := exec.Command("/usr/bin/open", "-n", "-a", app, "--args", "--user-data-dir="+dir)
	return cmd.Run()
}

func cliSettings(dir, base, token string) (string, error) {
	env := map[string]string{"ANTHROPIC_BASE_URL": base, "ANTHROPIC_AUTH_TOKEN": token, "ANTHROPIC_API_KEY": ""}
	for _, key := range []string{"CLAUDE_CODE_USE_BEDROCK", "CLAUDE_CODE_USE_VERTEX", "CLAUDE_CODE_USE_FOUNDRY", "CLAUDE_CODE_USE_ANTHROPIC_AWS", "CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD", "CLAUDE_CODE_USE_MANTLE"} {
		env[key] = ""
	}
	path := filepath.Join(dir, "cli-settings.json")
	return path, privateJSON(path, map[string]any{"env": env})
}
func launchCLI(s *store, args []string) error {
	bin, err := exec.LookPath("claude")
	if err != nil {
		return errors.New("找不到 claude 命令，请先安装 Claude Code CLI")
	}
	c := s.snapshot()
	if c.Key == "" {
		return errors.New("请先打开 Pigeon 并绑定订阅凭证")
	}
	path, err := cliSettings(s.dir, baseURL, clientToken(c.Token, "cli"))
	if err != nil {
		return err
	}
	return syscall.Exec(bin, append([]string{"claude", "--settings", path}, args...), os.Environ())
}

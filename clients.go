package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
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
		if v == nil {
			delete(values, k)
		} else {
			values[k] = v
		}
	}
	return privateJSON(path, values)
}
func desktopProfile(dir, base, token string, menu []menuModel) error {
	models := make([]map[string]string, 0, len(menu))
	for _, m := range menu {
		name := m.ID
		entry := map[string]string{"name": name, "labelOverride": m.Label}
		if m.DesktopID != "" {
			entry["name"] = m.DesktopID
			// Inherit full Claude Code client-side harness (prompt profile,
			// reasoning/thinking display, effort picker, and plan mode).
			entry["behavesAs"] = "claude-opus-5-5"
		}
		models = append(models, entry)
	}

	library := filepath.Join(dir, "configLibrary")
	profile := map[string]any{
		"inferenceProvider": "gateway", "inferenceGatewayBaseUrl": base, "inferenceGatewayApiKey": token,
		"inferenceGatewayAuthScheme": "bearer", "disableDeploymentModeChooser": runtime.GOOS != "windows",
		"inferenceModels": nil, "modelDiscoveryEnabled": nil,
	}
	if len(models) > 0 {
		profile["inferenceModels"] = models
		profile["modelDiscoveryEnabled"] = false
	}
	if err := mergeProfile(filepath.Join(library, profileID+".json"), profile); err != nil {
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
		doc.Entries = append(doc.Entries, map[string]any{"id": profileID, "name": "Pigeon"})
	}
	if err := mergeProfile(meta, map[string]any{"entries": doc.Entries, "appliedId": profileID}); err != nil {
		return err
	}
	return mergeProfile(filepath.Join(dir, "claude_desktop_config.json"), map[string]any{"deploymentMode": "3p"})
}
func cliSettings(dir, base, token string, menu []menuModel) (string, error) {
	env := map[string]string{"ANTHROPIC_BASE_URL": base, "ANTHROPIC_AUTH_TOKEN": token, "ANTHROPIC_API_KEY": ""}
	for _, key := range []string{"CLAUDE_CODE_USE_BEDROCK", "CLAUDE_CODE_USE_VERTEX", "CLAUDE_CODE_USE_FOUNDRY", "CLAUDE_CODE_USE_ANTHROPIC_AWS", "CLAUDE_CODE_USE_ANTHROPIC_GOOGLE_CLOUD", "CLAUDE_CODE_USE_MANTLE"} {
		env[key] = ""
	}
	path := filepath.Join(dir, "cli-settings.json")
	config := map[string]any{"env": env}
	if len(menu) > 0 {
		rows := make([]map[string]string, 0, len(menu))
		for _, m := range menu {
			row := map[string]string{"model": m.ID, "label": m.Label, "description": m.ID}
			if m.DesktopID != "" {
				row["behavesAs"] = "claude-opus-5-5"
			}
			rows = append(rows, row)
		}
		config["modelPicker"] = map[string]any{"options": rows, "replaceBuiltInOptions": true}
	}
	return path, privateJSON(path, config)
}
func launchCLI(s *store, args []string) error {
	bin, leading, err := findClaudeCLI()
	if err != nil {
		return errors.New("找不到 claude 命令，请先安装 Claude Code CLI")
	}
	c := s.snapshot()
	if c.Key == "" && len(c.CustomModels) == 0 {
		return errors.New("请先打开 Pigeon 并绑定订阅凭证")
	}
	token := clientToken(c.Token, "cli")
	if len(args) == 1 && (args[0] == "--version" || args[0] == "-v" || args[0] == "--help" || args[0] == "-h") {
		return runClaudeCLI(bin, append(leading, args...))
	}
	var menu []menuModel
	if c.Key != "" {
		menu, err = loadModelMenu(context.Background(), upstream, c.Key)
		if err != nil {
			return err
		}
	}
	menu = applyDesktopAliases(mergeModelMenu(menu, c.CustomModels))
	path, err := cliSettings(s.dir, baseURL, token, menu)
	if err != nil {
		return err
	}
	return runClaudeCLI(bin, append(append(leading, "--settings", path), args...))
}

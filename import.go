package main

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
)

// Only the active key of an exact Levacloud Anthropic endpoint is eligible.
// An arbitrary Magpie provider key must never be sent to the branded gateway.
func importMagpie(path string) (string, error) {
	var list struct {
		Providers []struct{ Anthropic, Key string }
	}
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &list) != nil {
		return "", errors.New("无法读取原 Magpie 的供应商配置")
	}
	key := ""
	for _, p := range list.Providers {
		base := strings.TrimRight(p.Anthropic, "/")
		if (base != upstream && base != upstream+"/v1") || p.Key == "" {
			continue
		}
		if key != "" && key != p.Key {
			return "", errors.New("找到多个 Levacloud Key，请手动选择并输入")
		}
		key = p.Key
	}
	if key == "" {
		return "", errors.New("原 Magpie 中未找到同一 Levacloud 上游的 Key")
	}
	return key, nil
}

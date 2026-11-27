package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const version = "1.2.0"
const repoName = "loushengtao/levacloud-gateway"
const releasesPage = "https://github.com/" + repoName + "/releases/latest"

var options = map[string][]string{
	"appearance": {"system", "light", "dark"}, "contrast": {"off", "on"}, "accent": {"blue", "indigo", "teal", "green", "orange", "pink", "gray"},
	"patterns": {"off", "on"}, "motion": {"system", "reduced"}, "scale": {"100", "110", "125"},
	"quotaMode": {"preset", "custom"}, "quotaWindow": {"all", "five", "week"}, "quotaMetric": {"remaining", "used"}, "resetTime": {"on", "off"},
	"modelMode": {"preset", "custom"}, "desktopModel": {"claude-fable-5-2", "claude-opus-5-5", "claude-sonnet-5-5", "claude-fable-5"},
	"cliModel": {"claude-sonnet-5-5", "claude-fable-5-2", "claude-opus-5-5", "claude-fable-5"},
}

func validPreferences(p map[string]string) bool {
	for k, v := range p {
		allowed := false
		for _, opt := range options[k] {
			if opt == v {
				allowed = true
				break
			}
		}
		if !allowed {
			return false
		}
	}
	return true
}
func (s *store) readPreferences() error {
	data, err := os.ReadFile(filepath.Join(s.dir, "preferences.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var p map[string]string
	if json.Unmarshal(data, &p) != nil || !validPreferences(p) {
		return errors.New("无法读取 Pigeon 偏好设置")
	}
	s.prefs = p
	return nil
}
func (s *store) savePreferences(p map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := privateJSON(filepath.Join(s.dir, "preferences.json"), p); err != nil {
		return err
	}
	s.prefs = maps.Clone(p)
	return nil
}
func clientToken(root, id string) string {
	mac := hmac.New(sha256.New, []byte(root))
	io.WriteString(mac, "pigeon-client/"+id)
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
func identify(r *http.Request, root string) (string, bool) {
	check := func(token string) bool {
		return matches(r.Header.Get("X-Api-Key"), token) || matches(r.Header.Get("Authorization"), "Bearer "+token)
	}
	for _, id := range []string{"desktop", "cli"} {
		if check(clientToken(root, id)) {
			return id, true
		}
	}
	if !check(root) {
		return "", false
	}
	ua := strings.ToLower(r.UserAgent())
	switch {
	case strings.Contains(ua, "electron/") && strings.Contains(ua, "claude/"):
		return "desktop", true
	case strings.Contains(ua, "claude-cli/"):
		return "cli", true
	}
	return "", true
}
func (s *store) effectiveModel(id string) string {
	if id != "cli" && id != "desktop" {
		return ""
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	key := id + "Model"
	if s.prefs["modelMode"] == "custom" && s.prefs[key] != "" {
		return s.prefs[key]
	}
	return options[key][0]
}
func applyModel(r *http.Request, model string) error {
	if model == "" {
		return nil
	}
	var reader io.Reader = r.Body
	switch strings.ToLower(r.Header.Get("Content-Encoding")) {
	case "", "identity":
	case "gzip":
		gz, err := gzip.NewReader(r.Body)
		if err != nil {
			return err
		}
		defer gz.Close()
		reader = gz
	default:
		return errors.New("不支持此请求的压缩格式")
	}
	const maxSize = 64 << 20
	data, err := io.ReadAll(io.LimitReader(reader, maxSize+1))
	if err != nil {
		return err
	}
	if len(data) > maxSize {
		return errors.New("请求超过 64 MiB")
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(data, &fields) != nil || fields == nil {
		return errors.New("请求正文必须是 JSON 对象")
	}
	fields["model"], _ = json.Marshal(model)
	data, err = json.Marshal(fields)
	if err != nil {
		return err
	}
	r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(data))
	r.ContentLength = int64(len(data))
	r.Header.Del("Content-Encoding")
	r.Header.Del("Content-Length")
	return nil
}

var releaseVersion = regexp.MustCompile(`^v?([0-9]+)\.([0-9]+)\.([0-9]+)$`)

func newer(tag string) bool {
	a, b := releaseVersion.FindStringSubmatch(tag), releaseVersion.FindStringSubmatch(version)
	if len(a) == 0 {
		return false
	}
	for i := 1; i <= 3; i++ {
		x, _ := strconv.Atoi(a[i])
		y, _ := strconv.Atoi(b[i])
		if x != y {
			return x > y
		}
	}
	return false
}
func latestRelease(ctx context.Context) (string, error) {
	var gh string
	for _, candidate := range []string{"/opt/homebrew/bin/gh", "/usr/local/bin/gh", "gh"} {
		p, err := exec.LookPath(candidate)
		if err == nil {
			gh = p
			break
		}
	}
	if gh == "" {
		return "", errors.New("请登录 GitHub 后打开私有下载页查看版本")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, gh, "api", "repos/"+repoName+"/releases/latest", "--jq", ".tag_name")
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1", "GH_HOST=github.com")
	out, err := cmd.Output()
	if err != nil {
		return "", errors.New("无法读取私有发布记录，请检查网络或 GitHub CLI 登录状态")
	}
	tag := strings.TrimSpace(string(out))
	if !releaseVersion.MatchString(tag) {
		return "", fmt.Errorf("发布记录的版本格式无效")
	}
	return tag, nil
}

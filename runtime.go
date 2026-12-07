package main

import (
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

const version = "1.2.11"
const repoName = "loushengtao/levacloud-gateway"
const releasesPage = "https://github.com/" + repoName + "/releases/latest"

var options = map[string][]string{
	"appearance": {"system", "light", "dark"}, "contrast": {"off", "on"}, "accent": {"blue", "indigo", "teal", "green", "orange", "pink", "gray"},
	"patterns": {"off", "on"}, "motion": {"system", "reduced"}, "scale": {"100", "110", "125"},
	"quotaMode": {"preset", "custom"}, "quotaWindow": {"all", "five", "week"}, "quotaMetric": {"remaining", "used"}, "resetTime": {"on", "off"},
}

// Older installs and already-open settings windows may still carry these keys.
func discardModelPreferences(p map[string]string) {
	delete(p, "modelMode")
	delete(p, "desktopModel")
	delete(p, "cliModel")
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
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	discardModelPreferences(p)
	if !validPreferences(p) {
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
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+repoName+"/releases/latest", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Pigeon/"+version)
	if resp, err := fixedClient().Do(req); err == nil {
		var release struct {
			Tag string `json:"tag_name"`
		}
		ok := resp.StatusCode == http.StatusOK && json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&release) == nil
		resp.Body.Close()
		if ok && releaseVersion.MatchString(release.Tag) {
			return release.Tag, nil
		}
	}
	var gh string
	for _, candidate := range []string{"/opt/homebrew/bin/gh", "/usr/local/bin/gh", "gh"} {
		p, err := exec.LookPath(candidate)
		if err == nil {
			gh = p
			break
		}
	}
	if gh == "" {
		return "", errors.New("无法读取发布记录，请打开发布页查看版本")
	}
	cmd := exec.CommandContext(ctx, gh, "api", "repos/"+repoName+"/releases/latest", "--jq", ".tag_name")
	cmd.Env = append(os.Environ(), "GH_PROMPT_DISABLED=1", "GH_HOST=github.com")
	out, err := cmd.Output()
	if err != nil {
		return "", errors.New("无法读取发布记录，请检查网络或 GitHub CLI 登录状态")
	}
	tag := strings.TrimSpace(string(out))
	if !releaseVersion.MatchString(tag) {
		return "", fmt.Errorf("发布记录的版本格式无效")
	}
	return tag, nil
}

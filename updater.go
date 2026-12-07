package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type releaseAsset struct {
	Name        string `json:"name"`
	DownloadURL string `json:"browser_download_url"`
}

type githubRelease struct {
	Tag    string         `json:"tag_name"`
	Assets []releaseAsset `json:"assets"`
}

func updateHTTPClient() *http.Client {
	return &http.Client{Timeout: 5 * time.Minute}
}

func fetchLatestReleaseInfo(ctx context.Context, apiURL string) (githubRelease, error) {
	if apiURL == "" {
		apiURL = "https://api.github.com/repos/" + repoName + "/releases/latest"
	}
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, apiURL, nil)
	if err != nil {
		return githubRelease{}, err
	}
	req.Header.Set("User-Agent", "Pigeon/"+version)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := fixedClient().Do(req)
	if err != nil {
		return githubRelease{}, errors.New("无法连接 GitHub 获取最新版本，请检查网络")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return githubRelease{}, fmt.Errorf("获取发布信息失败（HTTP %d）", resp.StatusCode)
	}
	var rel githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&rel); err != nil {
		return githubRelease{}, errors.New("发布信息格式无效")
	}
	if !releaseVersion.MatchString(rel.Tag) {
		return githubRelease{}, errors.New("发布版本格式无效")
	}
	return rel, nil
}

func selectReleaseAssets(rel githubRelease, goos string) (pkg releaseAsset, sums *releaseAsset, err error) {
	var wantSub string
	switch goos {
	case "darwin":
		wantSub = "-macOS-"
	case "windows":
		wantSub = "-Windows-"
	default:
		return releaseAsset{}, nil, errors.New("当前系统暂不支持应用内自动更新")
	}
	for i := range rel.Assets {
		a := rel.Assets[i]
		if a.Name == "SHA256SUMS.txt" {
			cp := a
			sums = &cp
		}
		if strings.HasSuffix(a.Name, ".zip") && strings.Contains(a.Name, wantSub) {
			pkg = a
		}
	}
	if pkg.DownloadURL == "" {
		return releaseAsset{}, nil, fmt.Errorf("未在 %s 中找到当前系统的安装包", rel.Tag)
	}
	return pkg, sums, nil
}

func downloadToFile(ctx context.Context, client *http.Client, rawURL, dst string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Pigeon/"+version)
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("下载更新包失败：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载更新包失败（HTTP %d）", resp.StatusCode)
	}
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return "", err
	}
	hasher := sha256.New()
	const maxAssetBytes = 200 << 20 // 200 MiB safety cap
	n, copyErr := io.Copy(io.MultiWriter(f, hasher), io.LimitReader(resp.Body, maxAssetBytes+1))
	closeErr := f.Close()
	if copyErr != nil {
		return "", copyErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	if n > maxAssetBytes {
		return "", errors.New("更新包体积异常，已取消安装")
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func parseExpectedSHA256(sumsText, filename string) (string, bool) {
	sc := bufio.NewScanner(strings.NewReader(sumsText))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) >= 2 && strings.TrimPrefix(fields[1], "*") == filename {
			return strings.ToLower(fields[0]), true
		}
	}
	return "", false
}

func downloadAndVerifyRelease(ctx context.Context, apiURL string) (tag string, stageDir string, zipPath string, err error) {
	rel, err := fetchLatestReleaseInfo(ctx, apiURL)
	if err != nil {
		return "", "", "", err
	}
	if !newer(rel.Tag) {
		return rel.Tag, "", "", fmt.Errorf("当前已是最新版本（%s）", version)
	}
	pkg, sums, err := selectReleaseAssets(rel, runtime.GOOS)
	if err != nil {
		return "", "", "", err
	}
	stageDir, err = os.MkdirTemp("", "pigeon-update-*")
	if err != nil {
		return "", "", "", err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(stageDir)
		}
	}()

	client := updateHTTPClient()
	zipPath = filepath.Join(stageDir, pkg.Name)
	gotHash, err := downloadToFile(ctx, client, pkg.DownloadURL, zipPath)
	if err != nil {
		return "", "", "", err
	}
	if sums != nil {
		sumsPath := filepath.Join(stageDir, "SHA256SUMS.txt")
		if _, err := downloadToFile(ctx, client, sums.DownloadURL, sumsPath); err != nil {
			return "", "", "", fmt.Errorf("下载校验文件失败：%w", err)
		}
		b, err := os.ReadFile(sumsPath)
		if err != nil {
			return "", "", "", err
		}
		if wantHash, ok := parseExpectedSHA256(string(b), pkg.Name); ok && gotHash != wantHash {
			return "", "", "", errors.New("安装包 SHA-256 校验失败，已取消更新")
		}
	}
	cleanup = false
	return rel.Tag, stageDir, zipPath, nil
}

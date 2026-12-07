package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"testing"
)

func TestSelectReleaseAssetsAndParseSHA256(t *testing.T) {
	rel := githubRelease{
		Tag: "v9.9.9",
		Assets: []releaseAsset{
			{Name: "Pigeon-9.9.9-macOS-arm64.zip", DownloadURL: "https://example.com/mac.zip"},
			{Name: "Pigeon-9.9.9-Windows-x64.zip", DownloadURL: "https://example.com/win.zip"},
			{Name: "SHA256SUMS.txt", DownloadURL: "https://example.com/SHA256SUMS.txt"},
		},
	}
	mac, sums, err := selectReleaseAssets(rel, "darwin")
	if err != nil || mac.Name != "Pigeon-9.9.9-macOS-arm64.zip" || sums == nil {
		t.Fatalf("darwin selection failed: %+v %+v %v", mac, sums, err)
	}
	win, sums, err := selectReleaseAssets(rel, "windows")
	if err != nil || win.Name != "Pigeon-9.9.9-Windows-x64.zip" || sums == nil {
		t.Fatalf("windows selection failed: %+v %+v %v", win, sums, err)
	}
	if _, _, err := selectReleaseAssets(rel, "linux"); err == nil {
		t.Fatal("expected unsupported platform error for linux")
	}

	rawSums := "abc123  Pigeon-9.9.9-macOS-arm64.zip\ndef456 *Pigeon-9.9.9-Windows-x64.zip\n"
	if h, ok := parseExpectedSHA256(rawSums, "Pigeon-9.9.9-macOS-arm64.zip"); !ok || h != "abc123" {
		t.Fatalf("unexpected mac hash: %q %v", h, ok)
	}
	if h, ok := parseExpectedSHA256(rawSums, "Pigeon-9.9.9-Windows-x64.zip"); !ok || h != "def456" {
		t.Fatalf("unexpected win hash: %q %v", h, ok)
	}
}

func TestDownloadAndVerifyRelease(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
		t.Skip("only darwin/windows supported")
	}
	payload := []byte("fake-pigeon-zip-payload")
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])

	assetName := "Pigeon-9.9.9-macOS-arm64.zip"
	if runtime.GOOS == "windows" {
		assetName = "Pigeon-9.9.9-Windows-x64.zip"
	}

	badHash := false
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(githubRelease{
				Tag: "v9.9.9",
				Assets: []releaseAsset{
					{Name: assetName, DownloadURL: srv.URL + "/pkg.zip"},
					{Name: "SHA256SUMS.txt", DownloadURL: srv.URL + "/SHA256SUMS.txt"},
				},
			})
		case "/pkg.zip":
			_, _ = w.Write(payload)
		case "/SHA256SUMS.txt":
			h := hexSum
			if badHash {
				h = "0000000000000000000000000000000000000000000000000000000000000000"
			}
			_, _ = w.Write([]byte(h + "  " + assetName + "\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	tag, stageDir, zipPath, err := downloadAndVerifyRelease(context.Background(), srv.URL+"/latest")
	if err != nil {
		t.Fatalf("downloadAndVerifyRelease failed: %v", err)
	}
	defer os.RemoveAll(stageDir)
	if tag != "v9.9.9" {
		t.Fatalf("got tag %q, want v9.9.9", tag)
	}
	got, err := os.ReadFile(zipPath)
	if err != nil || string(got) != string(payload) {
		t.Fatalf("unexpected downloaded file: %v %q", err, got)
	}

	// Verify checksum mismatch is rejected and cleaned up
	badHash = true
	if _, _, _, err := downloadAndVerifyRelease(context.Background(), srv.URL+"/latest"); err == nil {
		t.Fatal("expected SHA-256 mismatch error")
	}
}

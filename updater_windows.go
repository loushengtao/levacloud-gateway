//go:build windows

package main

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func extractZipSafe(zipPath, dstDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()
	cleanDst := filepath.Clean(dstDir) + string(os.PathSeparator)
	for _, f := range r.File {
		target := filepath.Join(dstDir, f.Name)
		if !strings.HasPrefix(filepath.Clean(target)+string(os.PathSeparator), cleanDst) && filepath.Clean(target) != filepath.Clean(dstDir) {
			return errors.New("更新包包含非法路径")
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, rc)
		closeErr := out.Close()
		rc.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func applySelfUpdate(ctx context.Context) (string, error) {
	tag, stageDir, zipPath, err := downloadAndVerifyRelease(ctx, "")
	if err != nil {
		return "", err
	}
	keepStage := false
	defer func() {
		if !keepStage {
			_ = os.RemoveAll(stageDir)
		}
	}()

	extractDir := filepath.Join(stageDir, "extracted")
	if err := os.MkdirAll(extractDir, 0700); err != nil {
		return "", err
	}
	if err := extractZipSafe(zipPath, extractDir); err != nil {
		return "", fmt.Errorf("解压更新包失败：%w", err)
	}
	if _, err := os.Stat(filepath.Join(extractDir, "Pigeon.exe")); err != nil {
		return "", errors.New("更新包中未找到有效的 Pigeon.exe")
	}

	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	installDir := filepath.Dir(exe)

	scriptPath := filepath.Join(stageDir, "apply.ps1")
	script := `param([int]$OldPid, [string]$SrcDir, [string]$DstDir, [string]$StageDir)
$ErrorActionPreference = 'SilentlyContinue'
for ($i = 0; $i -lt 100; $i++) {
  if (-not (Get-Process -Id $OldPid -ErrorAction SilentlyContinue)) { break }
  Start-Sleep -Milliseconds 150
}
Get-Process -Name 'Pigeon','pigeon' -ErrorAction SilentlyContinue | Where-Object {
  try { $_.Path -and $_.Path.StartsWith($DstDir, [System.StringComparison]::OrdinalIgnoreCase) } catch { $false }
} | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Milliseconds 300
Copy-Item -Path (Join-Path $SrcDir '*') -Destination $DstDir -Recurse -Force
Start-Process -FilePath (Join-Path $DstDir 'Pigeon.exe') -WorkingDirectory $DstDir
Start-Sleep -Milliseconds 500
Remove-Item -Path $StageDir -Recurse -Force -ErrorAction SilentlyContinue
`
	if err := os.WriteFile(scriptPath, []byte(script), 0600); err != nil {
		return "", err
	}

	cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-WindowStyle", "Hidden", "-File", scriptPath,
		strconv.Itoa(os.Getpid()), extractDir, installDir, stageDir)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("启动更新程序失败：%w", err)
	}
	keepStage = true

	go func() {
		time.Sleep(350 * time.Millisecond)
		os.Exit(0)
	}()
	return tag, nil
}

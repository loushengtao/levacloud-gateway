//go:build darwin

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func currentMacAppBundle() string {
	exe, err := os.Executable()
	if err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		cur := exe
		for {
			if strings.HasSuffix(cur, ".app") {
				return cur
			}
			parent := filepath.Dir(cur)
			if parent == cur {
				break
			}
			cur = parent
		}
	}
	return "/Applications/Pigeon.app"
}

func checkDirWritable(dir string) error {
	f, err := os.CreateTemp(dir, ".pigeon-write-check-*")
	if err != nil {
		return err
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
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
	if out, err := exec.CommandContext(ctx, "/usr/bin/ditto", "-x", "-k", zipPath, extractDir).CombinedOutput(); err != nil {
		return "", fmt.Errorf("解压更新包失败：%s", strings.TrimSpace(string(out)))
	}
	newApp := filepath.Join(extractDir, "Pigeon.app")
	if _, err := os.Stat(filepath.Join(newApp, "Contents", "MacOS", "pigeon")); err != nil {
		return "", errors.New("更新包中未找到有效的 Pigeon.app")
	}
	if out, err := exec.CommandContext(ctx, "/usr/bin/codesign", "--verify", "--deep", "--strict", newApp).CombinedOutput(); err != nil {
		return "", fmt.Errorf("新版签名校验失败：%s", strings.TrimSpace(string(out)))
	}

	targetApp := currentMacAppBundle()
	if err := checkDirWritable(filepath.Dir(targetApp)); err != nil {
		return "", fmt.Errorf("没有权限覆盖 %s，请先将 Pigeon.app 移至「应用程序」后重试", targetApp)
	}

	scriptPath := filepath.Join(stageDir, "apply.sh")
	script := `#!/bin/sh
set -e
PID="$1"
NEW_APP="$2"
TARGET_APP="$3"
STAGE_DIR="$4"
BACKUP_APP="${TARGET_APP}.old.$$"

i=0
while kill -0 "$PID" 2>/dev/null && [ "$i" -lt 100 ]; do
  sleep 0.1
  i=$((i + 1))
done

if [ -d "$TARGET_APP" ]; then
  mv "$TARGET_APP" "$BACKUP_APP"
fi
if mv "$NEW_APP" "$TARGET_APP"; then
  rm -rf "$BACKUP_APP"
else
  if [ -d "$BACKUP_APP" ]; then
    mv "$BACKUP_APP" "$TARGET_APP" || true
  fi
  rm -rf "$STAGE_DIR"
  exit 1
fi

/usr/bin/open -n "$TARGET_APP" >/dev/null 2>&1 || true
rm -rf "$STAGE_DIR"
`
	if err := os.WriteFile(scriptPath, []byte(script), 0700); err != nil {
		return "", err
	}

	cmd := exec.Command("/bin/sh", scriptPath, strconv.Itoa(os.Getpid()), newApp, targetApp, stageDir)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("启动更新程序失败：%w", err)
	}
	keepStage = true

	// Give the HTTP response a moment to flush to the Settings WebView before exiting.
	go func() {
		time.Sleep(350 * time.Millisecond)
		os.Exit(0)
	}()
	return tag, nil
}

//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// revealPath 在文件管理器中显示 target（macOS：open -R；Linux：xdg-open 目录）。
func revealPath(target string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("open", "-R", target).Start()
	}
	dir := target
	if st, err := os.Stat(target); err != nil || !st.IsDir() {
		dir = filepath.Dir(target)
	}
	return exec.Command("xdg-open", dir).Start()
}

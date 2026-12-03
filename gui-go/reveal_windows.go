package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

// revealPath 在文件管理器中显示 target（Windows：explorer）。
func revealPath(target string) error {
	abs, err := filepath.Abs(target)
	if err != nil {
		abs = target
	}
	if st, err := os.Stat(abs); err == nil && !st.IsDir() {
		// explorer /select, 要求反斜杠路径
		return exec.Command("explorer", "/select,"+abs).Start()
	}
	if st, err := os.Stat(abs); err != nil || !st.IsDir() {
		return exec.Command("explorer", "/select,"+filepath.Dir(abs)).Start()
	}
	return exec.Command("explorer", abs).Start()
}

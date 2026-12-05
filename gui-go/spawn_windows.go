//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

// hideConsoleWindow 阻止控制台子进程弹出黑框：转换器 CLI 是控制台程序，
// GUI 程序 spawn 它们时 Windows 会给每个子进程分配新控制台。
func hideConsoleWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x0800, // CREATE_NO_WINDOW
	}
}

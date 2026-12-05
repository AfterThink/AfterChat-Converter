//go:build !windows

package main

import "os/exec"

// hideConsoleWindow 仅 Windows 需要（macOS/Linux 无控制台弹窗问题）。
func hideConsoleWindow(_ *exec.Cmd) {}

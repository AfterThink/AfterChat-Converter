//go:build !windows

package main

import "github.com/egoist/mygo"

// applyWindowBacking 仅 Windows 需要（DWM 圆角/边框线），其他平台无此问题。
func applyWindowBacking(_ *mygo.Window) {}

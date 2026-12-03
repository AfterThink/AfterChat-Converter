//go:build windows

package main

import (
	"syscall"
	"time"
	"unsafe"

	"github.com/egoist/mygo"
)

// 症状：无边框透明窗口的卡片圆角是 24px，而 Windows 11 给窗口自身的圆角
// 只有 ~8px。卡片圆角「缩进去」的地方会露出系统窗口的边缘和一圈 DWM
// 边框线（颜色随系统/背景自适应，浅色桌面发灰、深色桌面发青，时隐时现）。
//
// 修法：窗口矩形改为直角（DONOTROUND）并隐藏系统边框（DWMWA_COLOR_NONE），
// 让窗口矩形完全藏到卡片不透明的白色区域后面。

const (
	dwmwaWindowCornerPreference = 33 // DWMWA_WINDOW_CORNER_PREFERENCE
	dwmwaBorderColor            = 34 // DWMWA_BORDER_COLOR
	dwmcpDoNotRound             = 1  // DWMCP_DONOTROUND
	dwmwaColorNone              = 0xFFFFFFFE
)

var (
	procDwmSetWindowAttribute = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
)

func setDWMAttribute(hwnd uintptr, attr uint32, value uint32) {
	procDwmSetWindowAttribute.Call(
		hwnd,
		uintptr(attr),
		uintptr(unsafe.Pointer(&value)),
		unsafe.Sizeof(value),
	)
}

// applyWindowBacking 消除系统窗口圆角与 DWM 边框线（仅 Windows）。
// 窗口句柄可能延迟创建，轮询等待（最多 ~2s），失败则静默放弃——
// 只影响观感，不值得报错。
func applyWindowBacking(win *mygo.Window) {
	go func() {
		var hwnd uintptr
		for i := 0; i < 20; i++ {
			if hwnd = win.NativeHandle(); hwnd != 0 {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if hwnd == 0 {
			return
		}
		setDWMAttribute(hwnd, dwmwaWindowCornerPreference, dwmcpDoNotRound)
		setDWMAttribute(hwnd, dwmwaBorderColor, dwmwaColorNone)
	}()
}

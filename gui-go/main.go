package main

import (
	"log"

	"github.com/egoist/mygo"
)

// AfterChat Converter 的 mygo 壳：web 前端（web/ 目录的 HTML/JS）+ Go 后端。
// 后端职责与 Tauri 版 main.rs 一致——解析启动参数、校验输入、拉起内嵌的
// Rust 转换器 CLI、流式转发输出、打开输出位置。

func main() {
	mygo.Bind(App{})
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "Converters",
			Width:           360,
			Height:          400,
			Frameless:       true,
			Transparent:     true,
			BackgroundColor: "#00000000", // 角落露出的不是桌面而是窗口 GDI 背景，需显式全透明
			DisableResize:   true,
			DisableShadow:   true, // Win10 会沿窗口顶边画 1px DWM 线（实测 #038185），关掉系统阴影规避
			URL:             "/",
		})
		applyWindowBacking(win)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

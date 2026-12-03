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
		mygo.NewWindow(mygo.WindowOptions{
			Title:         "Converters",
			Width:         360,
			Height:        400,
			Frameless:     true,
			Transparent:   true,
			DisableResize: true,
			URL:           "/",
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

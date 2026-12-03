//go:build e2e

// e2e 构建标签：引入 mygo 自动化插件并内嵌前端，产出可被
// mygo-automation 驱动的测试版应用。
//
// 构建：go build -tags e2e -o build/app-e2e.exe .
// 运行：MYGO_AUTOMATION=<socket 路径> ./app-e2e.exe
// 驱动：mygo-automation open --socket <socket 路径>
package main

import (
	"embed"
	"io/fs"

	"github.com/egoist/mygo"

	_ "github.com/egoist/mygo/plugins/automation"
)

//go:embed all:web
var webFS embed.FS

func init() {
	web, err := fs.Sub(webFS, "web")
	if err != nil {
		panic(err)
	}
	mygo.SetFrontend(web)
}

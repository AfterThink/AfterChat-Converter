# gui-go：mygo 版 GUI

原 Tauri 壳的替代实现（Tauri 版已移除）：[mygo](https://github.com/egoist/mygo) web 模式 + Go 后端，
前端 HTML/JS/CSS 原样复用（`web/`），Rust 转换器 crate 全部保留，统一编译成
单 bin `afterchat`，以 sidecar 方式调用。

## 构建统计（同机、同一份 sidecar 产物）

| 指标 | Tauri 1.6（历史数据） | mygo v0.10.0（gui-go/） |
|---|---|---|
| 干净构建（编译全部依赖 + 打包） | 依赖编译 2m33s + prepare 33s + 出包 57s ≈ **4 分钟** | 全新首次构建 **43.3s**（其中 Go 编译 16.5s，含 NSIS 下载） |
| GUI 代码变更后重构建 | 重编 tauri 栈后链接，数十秒起 | **< 20s**（纯 Go 增量） |
| 构建中间产物磁盘 | `target/` 1.5 GB（仅一次干净构建；开发机长期迭代达十几 GB）+ `node_modules` | `build/` 71 MB（含安装器工作区），无 target、无 node_modules |
| 最终产物 | exe 4.7 MB + MSI 10.8 MB + NSIS 4.2 MB，另需捆绑 7 个 sidecar exe（~21 MB） | **GUI exe 16.0 MB**（内含 1 个 `afterchat` CLI）+ NSIS 安装器 5.3 MB；独立 `afterchat.exe` 6.1 MB（未 strip/LTO） |
| 工具链 | Rust + Bun + Tauri CLI + NSIS + WiX | Go + （Bun/Vite 不需要：裸 HTML/JS 直接 serve） |

> 注：Tauri 数字为本机干净 workspace 的实测；CI 冷机更慢。mygo 侧
> `cargo build --release`（Rust CLI 变更时）仍需要，但那是转换器本身的
> 构建成本，与 GUI 壳无关，两边一致。

## 架构

```
gui-go/
├── main.go               # 入口：无边框窗口 360×400、透明、居中
├── app.go                # App 服务（前端经 window.mygo.call 调用）：
│                         #   LaunchConfig / Version / ChooseInputFile
│                         #   ChooseDirectory / ChooseSaveFile
│                         #   InspectInput / RunConversion（inspect/auto --json）
│                         #   RevealInFileManager
├── reveal_windows.go     # explorer /select,
├── reveal_other.go       # open -R (macOS) / xdg-open (Linux)
├── automation_e2e.go     # e2e 标签：automation 插件 + 前端内嵌（测试专用）
├── app_test.go           # 纯逻辑单元测试（CI 可跑）
├── cmd/prepare-sidecars  # 编译单 bin afterchat 并复制到 sidecars/
├── mygo.json             # 应用配置（名称/标识/版本/前端目录）；版本号唯一来源
├── web/                  # 前端（自旧 Tauri 版复用，仅换 API 层）
├── sidecars/             # afterchat 二进制（gitignore，构建时 go:embed）
└── testdata/             # e2e 演示用的样本与截图
```

### Sidecar 打包：go:embed（选型理由）

单个 `afterchat` CLI 通过 `go:embed` 打进 Go 可执行文件，运行时解压到
`%LOCALAPPDATA%` 缓存目录（按版本分目录、大小一致即跳过）后 spawn。
选择嵌入而非随包分发独立文件的理由：

1. **单文件分发**：无旧 Tauri 版 `-triple` 后缀命名、无平台目录结构问题，安装器
   只需打包一个 exe；
2. **版本一致性由构建期保证**：embed 的就是 `cargo build --release` 的产物，
   不存在"包里带的 CLI 和应用版本不匹配"的可能；
3. **缓存按版本隔离**：升级后旧版本目录自然废弃，无陈旧二进制风险。

## 开发

```sh
# 1. 准备 sidecar（首次或 Rust 代码变更后）
cd gui-go
go run ./cmd/prepare-sidecars          # --debug 用 debug 构建更快

# 2. 开发（改 .go 重编译重启，web/ 静态服务直接刷新）
go tool mygo dev

# 版本号只改 mygo.json；afterchat --version 由 Rust build script 读取，
# 页面通过 App.Version 运行时读取。

```

## 构建

```sh
cd gui-go
go tool mygo build          # 产物在 build/windows-amd64/
```

## 测试

### 单元测试（无需 GUI）

```sh
cd gui-go && go test ./...
```

覆盖：启动参数解析、`inspect/auto` 参数拼装、CLI JSON 解析、输出路径选择、
错误码映射。来源探测、AfterChat ZIP 解包与格式判断全部由 Rust e2e 覆盖。

### UI 自动化（mygo-automation，Agent 友好）

mygo 自带自动化通道：`e2e` 构建标签引入 automation 插件，应用启动时监听
Unix socket（`MYGO_AUTOMATION` 环境变量指定路径），`mygo-automation` CLI
或任意 socket 客户端即可从外部驱动——列窗口、截图、在页面里 `eval` 脚本、
等待 idle。本应用是 web 页面窗口（无原生元素树），按协议用 `eval` 驱动。

```sh
# 构建测试版（含自动化插件与内嵌前端）
cd gui-go
go build -tags e2e -o build/app-e2e.exe .
go install github.com/egoist/mygo/plugins/automation/cmd/mygo-automation

# 启动并连接
MYGO_AUTOMATION=/tmp/app.sock ./build/app-e2e.exe &
mygo-automation open --socket /tmp/app.sock

# 驱动全流程（前端暴露 window.__afterchat 测试钩子）
mygo-automation eval "document.querySelector('#i18n-hint').textContent"
mygo-automation eval "__afterchat.handleDrop(['C:/path/to/export.json'])
  .then(() => JSON.stringify(__afterchat.state.phase))"   # "success"
mygo-automation screenshot out.png
mygo-automation close
```

完整演示脚本见 `scripts/e2e-demo.ps1`；testdata/ 内含演示截图
（`e2e-success-state.png` / `e2e-error-state.png`）。

### 自动化能力小结（调研结论）

| 能力 | mygo 提供 | 本项目用法 |
|---|---|---|
| 无窗口 UI 测试 | `ui.NewTester`（纯 Go 原生 UI 路线） | 不适用（web 路线） |
| 驱动已构建应用 | automation 插件 + socket 协议（opt-in 双保险，发布构建自动剔除） | `automation_e2e.go` |
| 命令行客户端 | `mygo-automation`（snapshot/press/eval/screenshot/wait，带会话与引用过期保护） | e2e 演示 |
| 页面驱动 | web 页面无元素树，走 `eval` 执行任意 JS（await Promise） | `window.__afterchat` 钩子 |
| 等待 UI 稳定 | `idle`/`wait --settle`（不 sleep） | 演示脚本 |
| 截图 | `capture`/`screenshot`（页面渲染结果 PNG） | 取证截图 |

# 交接与 TODO（临时沙盘）

> 这份文档是当前开发上下文与待办的入口，随工作推进直接改写；历史版本通过 `git log -- docs/HANDOFF.md` 追溯。
>
> 最后更新：2026-12-05 · 版本 0.4.2 · 分支 `master` · 0.4.2 已发布 · 单 bin / 全平台流水线 / 移除 Tauri / 统一版本已完成

## 当前状态

- 桌面端现行实现是 **`gui-go/`**：mygo（Go）外壳 + 内嵌 Web 前端 + 单个 Rust CLI `afterchat`（sidecar）。
- 遗留 `gui/`（Tauri 1.6）已删除，仓库只保留 `gui-go/` 桌面端。
- 0.4.2 已发布：全平台构建矩阵 + 分离的 GUI / CLI 产物，Release 五个构建目标全部成功。失败态 UI 已封版，无已知阻塞 bug。
- **单 bin 迁移已完成**：7 个平台 crate 变成纯 lib，实现 `afterchat_source::Source`；唯一二进制 `afterchat` 支持 `auto` / `<source>` / `inspect` / `unpack` / `list`、`--json`、退出码。
- `gui-go` 只调用 `afterchat inspect/auto --json`，Go 侧的后缀白名单、文件名预判、AfterChat 解包、输出路径猜测全部删除。
- Rust 全 workspace 108 passed；`gui-go` 的 `go test ./...` 与 e2e 拖放脚本均通过。
- 单 bin release：Windows GUI exe 16.0 MB、NSIS 安装器 5.3 MB、独立 `afterchat.exe` 6.1 MB；0.4.2 起增加 macOS / Linux 与分离 zip。
- 契约见 `docs/CLI.md`；`feat/single-bin-cli` 已合并回 `master` 并推送。
- 0.4.2 Release：https://github.com/AfterThink/AfterChat-Converter/releases/tag/v0.4.2
- 维护与自动化判断见 `docs/MAINTENANCE.md`。

## 单 bin 迁移（已完成）

- [x] `docs/CLI.md`：命令面、JSON schema、退出码、`auto` 路由、probe 规则、确定性约定。
- [x] `afterchat-source`：`Source` trait、`Probe` / `Confidence` / `OutputKind`、`ConvertRequest` / `ConvertReport`、廉价探测工具。
- [x] 7 个平台 crate 实现 `Source`（`probe` / `output_kind` / `convert`），删除各自 `[[bin]]` / `main.rs` / 旧 `integration_cli.rs`。
- [x] `afterchat-cli`：`inspect` / `auto` / `<source>` / `unpack` / `list`、`--json`、退出码、进程内调度。
- [x] e2e 冻结：7 套旧用例 1:1 迁移（38 个）+ 15 个契约用例，断言不再改动。
- [x] `gui-go`：只调用 `afterchat inspect/auto --json`；删除 Go 侧白名单 / 预判 / 解包 / 输出路径预测。
- [x] `prepare-sidecars` 只编译并复制 `afterchat`；GUI e2e 成功 / 失败路径均通过。
- [x] review 后提交到 `feat/single-bin-cli`（`96d7b5e` / `19c18cd`）。
- [x] 合并回 `master`（`d53ac86`）并推送。

## 最近完成（单 bin / 发布流水线 / 移除 Tauri / 统一版本）

- `release.yml` 已从 Tauri 切到 `gui-go` / mygo：`prepare-sidecars` → `go tool mygo build` → 安装器 + 便携包 + 独立 CLI（`0556fbe`）。
- 发布版本来源改为 `gui-go/mygo.json`；产物实测 GUI exe 16.0 MB、安装器 5.3 MB、CLI 6.1 MB。
- 移除遗留 Tauri GUI：删除 `gui/` 与 `gui/src-tauri` workspace member；CI 去掉 Bun / Tauri 版本检查；docs 只保留历史对比，不再有 Tauri 构建指引。
- 统一版本号：`gui-go/mygo.json` 是唯一应用版本来源；`afterchat --version` 由 `crates/afterchat-cli/build.rs` 读取注入；页面通过 `App.Version` 运行时读取；CI 校验两者一致。
- 0.4.2 发布流水线改为矩阵：Windows x64、macOS x64 / arm64、Linux x64 / arm64；每个 GUI / CLI 产物单独上传，Windows 另出 GUI-only 便携 zip。
- 0.4.2 Release 实跑成功：CI 2m15s、release 8m14s，19 个独立产物已上传。
- CI 扩展为五目标矩阵（Windows x64、macOS x64/arm64、Linux x64/arm64），加入 clippy；Go 缓存指向 `gui-go/go.sum`。
- `prepare-sidecars` / `ensureSidecar` 改为内容比较，修复同尺寸版本不更新。

## 最近完成（0.4.1）

- `InspectInput` 后缀白名单（0.4.1 引入；单 bin 迁移后已改由 `afterchat inspect` 判定）。
- sidecar spawn 加 `HideWindow + CREATE_NO_WINDOW`，不再弹控制台黑框。
- 失败文案四档映射：不识别 / 文件丢失 / 解析失败 / 兜底。
- 处理中只显示 spinner；原始日志收进可展开详情。
- 错误面板改为贴内容窄条（消息 180px、底边锚定、展开 312px）。
- 长文案无缝跑马灯：双份文本 `translateX(0 → -50%)`，起步停 1s、18s/圈、接缝 28px。
- 修复跑马灯内层缺少 `error-message-text` 类导致 transform 不生效的问题。
- 删除无效的 `?v=N` 缓存击穿（实测 mygo / WebView2 不缓存内嵌前端）。
- 帮助弹窗补 DeepSeek Exports；开关缩至 32×20。
- 版本号 0.4.0 → 0.4.1（仍是多处复制，见 TODO）。

## 架构速览

```
gui-go/
├── main.go              # mygo 窗口：360×400 无边框透明
├── app.go               # App 服务：inspect/auto --json + 对话框 / Reveal
├── dwm_windows.go       # Win11 圆角与边框色（Win10 no-op）
├── spawn_windows.go     # CREATE_NO_WINDOW
├── automation_e2e.go    # e2e 标签：automation 插件 + 内嵌 web
├── cmd/prepare-sidecars # 编译单 bin afterchat 到 sidecars/
├── web/                 # index.html / main.js / styles.css
└── sidecars/            # afterchat 二进制（go:embed 携带）

crates/afterchat-chatformat    # 输出契约公共库
crates/afterchat-source        # 输入契约：Source trait + 探测工具
crates/afterchat-<platform>    # 7 个平台解析器（纯 lib）
crates/afterchat-cli           # bin afterchat：CLI / JSON / 解包
```

交互主链路：

1. 拖放 / 选择输入 → `App.InspectInput` 调 `afterchat inspect --json`。
2. 前端按 `outputKind` 弹目录 / 单文件对话框，不再做文件名预判。
3. `App.RunConversion` 调 `afterchat auto --json`；CLI 内部完成来源判定、回退、AfterChat ZIP 解包。
4. stderr 逐行通过 `Channel[string]` 回传；stdout 只解析一个 JSON。
5. 成功态展示 `outputs[0]`，4s 后或下一次拖放自动回落；失败按 JSON `code` 映射四档文案。

## 技术备忘（mygo / WebView2）

- **内嵌前端没有 HTTP 缓存**：`frontendHandler` 用 `http.FileServerFS` 服务 `embed.FS`，`ModTime` 为零 → 无 `Last-Modified` / `ETag` / `Cache-Control` / `Date`。两次构建只改内容、URL 不变，第二次直接拿到新文件；`Default/Cache` 为 0 字节。**不要再加 `?v=N`**。
- **无边框透明窗口**：`Transparent: true` 必须配 `BackgroundColor: "#00000000"`；Win10 顶边 1px DWM 主题线用 `DisableShadow: true` 规避；`DWMWA_*` 圆角 / 边框色只对 Win11 生效。
- **spawn 控制台子进程**：必须 `SysProcAttr{HideWindow: true, CreationFlags: 0x0800}`。
- **`hidden` 属性会被 `display:flex` 覆盖**，需要显式补 `[hidden]{display:none}`。
- **inline 元素的 `scrollWidth` 可能返回 0**；量内容宽度用 `offsetWidth`（inline 元素上 transform 无效，跑马灯内层必须是 inline-block / flex）。
- **automation e2e**：`go build -tags e2e` + `MYGO_AUTOMATION=<socket>` + `mygo-automation` CLI；前端钩子 `window.__afterchat = { state, handleDrop, resetToReady, render }`；`wait --settle` 后再截图。
- **sidecar**：`go:embed all:sidecars`，运行时解压到 `%LOCALAPPDATA%/<app name>/sidecars/<version>/`，内容一致则跳过。
- **构建前先杀进程**：`go tool mygo build` 的 rename 会被运行中的 exe 卡住。
- **版本号来源**：production 由 mygo 构建时注入；裸 `go build`（dev / e2e）回退读内嵌的 `mygo.json`。

## 验证方式

```powershell
cd gui-go
Get-Process | ? { $_.Name -like "*AfterChat*" } | Stop-Process -Force
go build -tags e2e -o build/app-e2e.exe .
# 设 MYGO_AUTOMATION 后启动，再用 mygo-automation open/wait/eval/screenshot
```

页面级截图用 `mygo-automation screenshot`；需要合成层证据时用 PowerShell DPI 感知的 `CopyFromScreen`。`testdata/*.png` 是可丢弃的调试截图，不入库。

## TODO

> 优先级由用户制定；下面暂按「待定」排列。完成后移入「最近完成」或直接删除。

当前没有未完成的计划项。下一步按实际使用反馈开新 TODO；维护边界与自动化盲区见 `docs/MAINTENANCE.md`。

已确认**不进 TODO**：成功态 4s 自动回落、拖拽悬停高亮（DOM 模拟够用）。

## 下次开场

```powershell
cd D:\Projects\Mutsumi\AfterThink\Converts\AfterChat-Converter\gui-go
git status --short          # 应为干净
git log --oneline -4        # master 已包含 0.4.2 全平台发布
Get-Process | ? { $_.Name -like "*AfterChat*" } | Stop-Process -Force
go build -tags e2e -o build/app-e2e.exe .
```

0.4.2 已发布，TODO 为空；下一步是按实际使用反馈开新 TODO，发版按 `docs/MAINTENANCE.md` 的 Runbook 操作。

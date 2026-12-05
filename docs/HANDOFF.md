# 交接与 TODO（临时沙盘）

> 这份文档是当前开发上下文与待办的入口，随工作推进直接改写；历史版本通过 `git log -- docs/HANDOFF.md` 追溯。
>
> 最后更新：2026-12-05 · 版本 0.4.1 · 提交 `2071912`

## 当前状态

- 桌面端现行实现是 **`gui-go/`**：mygo（Go）外壳 + 内嵌 Web 前端 + 7 个 Rust 转换器 CLI（sidecar）。
- `gui/`（Tauri 1.6）是遗留实现，功能已由 `gui-go` 覆盖，**计划移除**（见 TODO）。
- 0.4.1 已在本地 `master` 提交（未 push）。失败态 UI 已封版，无已知阻塞 bug。
- 7 个转换器 CLI：`ai-studio`、`cherry`、`qwen`、`claude`、`rikka`、`chatgpt`、`deepseek`。

## 最近完成（0.4.1）

- `InspectInput` 后缀白名单：`zip` / `json` / 无后缀 / 目录；其余直接标记 `rejected`，零 CLI spawn。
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
├── app.go               # App 服务：InspectInput / RunConversion / 对话框 / Reveal
├── dwm_windows.go       # Win11 圆角与边框色（Win10 no-op）
├── spawn_windows.go     # CREATE_NO_WINDOW
├── automation_e2e.go    # e2e 标签：automation 插件 + 内嵌 web
├── cmd/prepare-sidecars # 编译 Rust CLI 到 sidecars/
├── web/                 # index.html / main.js / styles.css
└── sidecars/            # 7 个转换器二进制（go:embed 携带）

crates/afterchat-chatformat    # 输出契约公共库
crates/afterchat-<platform>    # 各平台解析器 + CLI
gui/                           # 遗留 Tauri 桌面端（待移除）
```

交互主链路：

1. 拖放 / 选择输入 → `App.InspectInput`（白名单校验）。
2. 文件名预判转换器（`selectConverter`）；无法判定时 `RunConversion` 依次试全部 7 个。
3. AfterChat 规范 ZIP 直接解包；其余拉起对应 sidecar（输入路径 + 可选 `-o`）。
4. stdout/stderr 逐行通过 `Channel[string]` 回传；结束后展示成功 / 失败。
5. 成功态展示「在文件管理器中显示」，4s 后或下一次拖放自动回落。

## 技术备忘（mygo / WebView2）

- **内嵌前端没有 HTTP 缓存**：`frontendHandler` 用 `http.FileServerFS` 服务 `embed.FS`，`ModTime` 为零 → 无 `Last-Modified` / `ETag` / `Cache-Control` / `Date`。两次构建只改内容、URL 不变，第二次直接拿到新文件；`Default/Cache` 为 0 字节。**不要再加 `?v=N`**。
- **无边框透明窗口**：`Transparent: true` 必须配 `BackgroundColor: "#00000000"`；Win10 顶边 1px DWM 主题线用 `DisableShadow: true` 规避；`DWMWA_*` 圆角 / 边框色只对 Win11 生效。
- **spawn 控制台子进程**：必须 `SysProcAttr{HideWindow: true, CreationFlags: 0x0800}`。
- **`hidden` 属性会被 `display:flex` 覆盖**，需要显式补 `[hidden]{display:none}`。
- **inline 元素的 `scrollWidth` 可能返回 0**；量内容宽度用 `offsetWidth`（inline 元素上 transform 无效，跑马灯内层必须是 inline-block / flex）。
- **automation e2e**：`go build -tags e2e` + `MYGO_AUTOMATION=<socket>` + `mygo-automation` CLI；前端钩子 `window.__afterchat = { state, handleDrop, resetToReady, render }`；`wait --settle` 后再截图。
- **sidecar**：`go:embed all:sidecars`，运行时解压到 `%LOCALAPPDATA%/<app name>/sidecars/<version>/`，大小一致则跳过。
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

| 优先级 | 事项 | 目标 / 验收 | 备注 |
| :--- | :--- | :--- | :--- |
| 待定 | **合并单 bin** | 7 个 CLI（约 20 MB）合并为 clap 子命令单 bin（约 4–5 MB），exe 30 MB → 约 15 MB；`chatgpt` / `deepseek` 等子命令保持可用 | 需改 Rust workspace 与 `gui-go` 调用协议；短期可先只改 Go 侧：embed 时 zstd 压缩 sidecar |
| 待定 | **发布流水线二期** | `release.yml` 从 Tauri 切到 `gui-go` / mygo；产出安装包 + 绿色包 + `v<version>` tag / GitHub Release | 与「移除 Tauri」「合并单 bin」联动，顺序需一起排 |
| 待定 | **移除 Tauri GUI** | 删除 `gui/`、根 `Cargo.toml` 的 `gui/src-tauri` member、CI 里的 Bun / Tauri 版本检查、README 与 docs 的 Tauri 构建指引 | 先确认没有外部用户仍依赖 Tauri 版；`docs/GUI.md` 已切到 mygo 版 |
| 待定 | **统一版本号位置** | 单一事实来源（建议根 `VERSION` 或 `gui-go/mygo.json`），构建、CI、页面展示、安装包全部读取它 | 当前人工维护 6 处：`gui-go/mygo.json`、`gui-go/web/index.html`、`gui/package.json`、`gui/src-tauri/{Cargo.toml,tauri.conf.json}`、`gui/src/index.html`；CI 只校验其中 4 处 |

已确认**不进 TODO**：成功态 4s 自动回落、拖拽悬停高亮（DOM 模拟够用）。

## 下次开场

```powershell
cd D:\Projects\Mutsumi\AfterThink\Converts\AfterChat-Converter\gui-go
git status --short          # 文档整理可能还有未提交 diff
git log --oneline -3        # 2071912 = 0.4.1 代码提交
Get-Process | ? { $_.Name -like "*AfterChat*" } | Stop-Process -Force
go build -tags e2e -o build/app-e2e.exe .
```

先从 TODO 里挑一项，确认优先级后再动手。

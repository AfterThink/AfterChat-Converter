# 桌面端技术规范（mygo 版）

## 1. 概述

现行桌面端是 **`gui-go/`**：基于 [mygo](https://github.com/egoist/mygo) 的 Go 应用。窗口与原生能力由 mygo 提供，界面是内嵌的原生 HTML / JS / CSS，实际数据解析由单个 Rust CLI `afterchat` 以 sidecar 子进程完成。

> `gui/`（Tauri 1.6）是遗留实现，功能已由本版覆盖，计划移除；构建方式的差异见 [BUILD.md](./BUILD.md)，移除进度见 [HANDOFF.md](./HANDOFF.md)。

## 2. 架构

```
gui-go/
├── main.go              # mygo.App.Run + 主窗口
├── app.go               # App 服务：inspect/auto --json + sidecar 调度
├── dwm_windows.go       # Win11 DWM 圆角 / 边框色（Win10 no-op）
├── spawn_windows.go     # 子进程隐藏控制台
├── automation_e2e.go    # e2e 构建：automation 插件 + 内嵌 web
├── cmd/prepare-sidecars # 编译单 bin afterchat 到 sidecars/
├── web/                 # index.html / main.js / styles.css
└── sidecars/            # afterchat 二进制（go:embed）
```

* **窗口（`main.go`）**：360×400，无边框、透明、禁止缩放；`DisableShadow` 规避 Win10 顶边 DWM 线。
* **后端（`app.go`）**：`App` 通过 `mygo.Bind` 暴露方法，前端用 `window.mygo.call("App.Xxx", ...)` 调用；`RunConversion` 通过 `Channel[string]` 流式回传 CLI 输出。
* **前端（`web/`）**：原生 JS 状态机，负责拖放、i18n、进度与错误面板渲染。
* **Sidecar**：`afterchat` 编译产物通过 `go:embed all:sidecars` 打进 exe，运行时解压后调用。

### 2.1 交互流程

1. 用户拖入文件 / 文件夹，或点击图标选择输入；
2. `App.InspectInput` 调用 `afterchat inspect <path> --json`，把 `supported/source/confidence/outputKind/outputExt/archive` 映射给前端；
3. 前端按 `outputKind` 决定输出对话框类型（目录 / 单文件），不再做文件名预判；
4. `App.RunConversion` 调用 `afterchat auto <input> [-o <output>] --json`：
   * CLI 内部完成来源判定、回退、AfterChat ZIP 解包；
   * stdout 严格一个 JSON，stderr 逐行推给前端（处理中只显示 spinner，日志留给失败详情）；
5. 成功 → 用 JSON `outputs[0]` 展示「在文件管理器中显示」，4s 后或下一次拖放自动回落；
   失败 → 按 JSON `code` 映射四档文案，原始日志可展开。

## 3. 功能特性

### 3.1 启动参数

`-o` / `--output` 指定固定输出路径（导入模式），`-l` / `--lang` 指定界面语言（`en` / `zh`）。前端启动时调用 `App.LaunchConfig` 读取。

### 3.2 拖放与状态机

* 拖放区覆盖整个窗口；
* 状态：`ready` → `hovering` → `processing` → `success` / `error`；
* 处理中禁止再次投递，并禁用输出选项；
* 成功态 4s 自动回落；失败态保留到下一次拖放或手动重置。

### 3.3 输入探测（`InspectInput`）

* 完全委托 `afterchat inspect --json`，Go 侧不再维护后缀白名单、目录 JSON 检查或来源预判；
* `supported=false` 映射为 `rejected=true`，前端显示「无法识别这个文件」；
* 支持 `.zip` / `.json` / `.db` / `.sqlite` / 无后缀 / 目录。

### 3.4 转换调度（`RunConversion`）

* 始终调用 `afterchat auto --json`，由 CLI 负责：
  * AfterChat 归档 → 直接解包；
  * `definite` 命中 → 只跑该来源；
  * `likely` → 先试命中项，再按固定顺序回退；
  * 无法判断 → `ai-studio → cherry → qwen → claude → rikka → chatgpt → deepseek`；
* 失败时 CLI 返回 `code`（`unsupported` / `not_found` / `parse_failed` / `conversion_failed` / `internal`），前端直接映射，不再正则猜错误类型。

### 3.5 输出与定位

* 输出路径直接取 CLI JSON 的 `outputs[0]`，Go 侧不再预测目录名；
* AfterChat ZIP 由 CLI 解包到输入同级同名目录；
* 自定义目录或单文件保存由原生对话框完成，单文件扩展名来自 `inspect.outputExt`；
* `RevealInFileManager` 支持 Windows / macOS / Linux 的「在文件管理器中显示」。

### 3.6 国际化

内置 `en` / `zh`，动态切换并持久化到 `localStorage`。帮助弹窗列出支持的导出格式与版本号。

### 3.7 错误面板

* 默认是一条贴内容的窄条（消息最多 180px）；
* 文案按 `errorKey` 映射：`errUnknown` / `errMissing` / `errParse` / `errGeneric`；
* 溢出时双份文本无缝循环（起步停 1s、18s/圈、28px 接缝）；
* 点 ⌃ 展开固定高度的原始日志，支持复制。

## 4. 技术实现细节

### 4.1 Sidecar 准备

`cd gui-go && go run ./cmd/prepare-sidecars`（release，正式包用）或 `--debug`（开发更快）。脚本执行 `cargo build --bin afterchat`，再把单个二进制复制到 `gui-go/sidecars/`。

### 4.2 运行时解压

`ensureSidecar` 把内嵌的 `afterchat` 写到 `%LOCALAPPDATA%/<App Name>/sidecars/<version>/`；目标文件大小一致则跳过。版本号变化会自然切换到新目录。

### 4.3 子进程启动

* Windows：`SysProcAttr{HideWindow: true, CreationFlags: CREATE_NO_WINDOW}`，避免控制台弹窗；
* 输出按行读取，`Channel[string]` 流式发送；
* 失败时保留完整原始日志供前端展开 / 复制。

### 4.4 窗口细节

* `Transparent` + `BackgroundColor: "#00000000"` 缺一不可，否则透明像素处露出 GDI 背景；
* Win11 通过 DWM 设置圆角与边框色；Win10 静默无效，保持直角；
* 实际窗口尺寸 450×500（含透明外边距），内容卡片 360×400。

### 4.5 构建

* 正式：`go tool mygo build` → `build/windows-amd64/`；
* 自动化：`go build -tags e2e -o build/app-e2e.exe .`；
* 构建前必须先结束正在运行的 exe。

## 5. 支持格式与 Sidecar 映射

| 平台 | `afterchat` 子命令 | 典型输入 |
| :--- | :--- | :--- |
| **Google AI Studio** | `ai-studio` | 导出的 JSON / 目录 |
| **Cherry Studio** | `cherry` | 客户端备份 ZIP |
| **Qwen** | `qwen` | 导出的 sessions JSON |
| **Claude** | `claude` | 官方导出 ZIP |
| **RikkaHub** | `rikka` | 客户端备份 ZIP |
| **ChatGPT** | `chatgpt` | 官方导出 ZIP / JSON |
| **DeepSeek** | `deepseek` | 官方导出 ZIP / 会话 JSON |
| **AfterChat 归档** | `auto` / `unpack` | 规范 Markdown ZIP |

## 6. 测试

* 前端状态机通过 e2e 自动化驱动：`__afterchat.handleDrop()` / `render()` / `resetToReady()`；
* 截图与状态断言脚本见 `gui-go/scripts/e2e-demo.ps1`；
* Go 侧单测：`cd gui-go && go test ./...`。

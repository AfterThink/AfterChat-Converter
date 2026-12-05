# 构建与开发指南

本仓库是 **Cargo Workspace Monorepo**：`crates/*` 是各平台转换器与公共库，`gui-go/` 是现行桌面端（mygo + Go），`gui/` 是遗留 Tauri 桌面端（待移除）。

---

## 快速开始（现行 GUI）

前置：Rust stable、Go（版本见 `gui-go/go.mod`）、mygo CLI（通过 `go tool mygo` 调用）。

```powershell
# 1. 编译单 bin afterchat 到 gui-go/sidecars/
cd gui-go
go run ./cmd/prepare-sidecars          # release；开发可用 --debug

# 2. 构建桌面端安装包（go:embed 前端与 sidecar）
go tool mygo build                     # 输出 build/windows-amd64/

# 3. 本地 e2e / 自动化构建（可选）
go build -tags e2e -o build/app-e2e.exe .
```

> 构建或重新构建前必须先结束正在运行的 `AfterChat Converter.exe`，否则 mygo 的 rename 会失败。

日常预览也可以 `go tool mygo dev`：没有 `devUrl` 时直接读取 `frontendDist`（`gui-go/web`）并热重载。

---

## 目录结构

| 路径 | 说明 |
| --- | --- |
| `crates/afterchat-chatformat` | 输出契约公共库（纯 lib） |
| `crates/afterchat-source` | 输入源契约：`Source` trait、探测与转换请求/结果 |
| `crates/afterchat-<platform>` | 7 个平台解析器（纯 lib）：`ai-studio` / `cherry` / `qwen` / `claude` / `rikka` / `chatgpt` / `deepseek` |
| `crates/afterchat-cli` | 唯一 CLI 二进制 `afterchat` |
| `gui-go` | 现行桌面端：mygo + Go + 内嵌 Web 前端 + sidecar |
| `gui` | 遗留 Tauri 1.6 桌面端，功能已由 `gui-go` 覆盖，计划移除 |
| `docs` | 契约、架构、GUI 规范、转换器文档与交接 TODO |

- 根 `Cargo.toml` 的 workspace members 仍包含 `gui/src-tauri`；移除 Tauri 时一并删除。
- 平台 crate 不再各自产出二进制；统一入口是 `afterchat`。
- 本地运行：`cargo run -p afterchat-cli --bin afterchat -- auto <input> --json`。

---

## 构建命令

### 转换器 CLI（单 bin）

```powershell
cargo build --release --bin afterchat
```

### 现行桌面端（mygo）

```powershell
cd gui-go
go run ./cmd/prepare-sidecars
go tool mygo build
```

产物：

- `build/windows-amd64/AfterChat Converter.exe`
- `build/windows-amd64/afterchat-converter-setup-<version>-amd64.exe`

### 遗留桌面端（Tauri）

仅在迁移完成前参考：

```powershell
cd gui
bun install
bun run build                  # tauri build
```

---

## 测试

```powershell
# Rust：单 bin、平台库与冻结 e2e
cargo test --workspace --exclude afterchat-converter
cargo fmt --all -- --check

# Go：GUI 后端
cd gui-go
gofmt -l .
go vet ./...
go test ./...
```

`afterchat-converter`（Tauri 壳）依赖预生成的 sidecar，因此从 workspace 测试中排除；`gui-go` 的交互路径主要靠 e2e 自动化验证。端到端契约测试位于 `crates/afterchat-cli/tests/`。

---

## CI / CD（现状）

### CI（`.github/workflows/ci.yml`）

1. `cargo fmt --all -- --check`
2. 版本号一致性检查：`gui/package.json`、`gui/src-tauri/tauri.conf.json`、`gui/src-tauri/Cargo.toml`、`gui-go/mygo.json`
3. Go：`gofmt -l`、`go vet`、`go test`
4. Bun：`bun install --frozen-lockfile`（仅遗留 Tauri 前端）
5. `cargo test --workspace --exclude afterchat-converter`

> 版本检查只覆盖 4 处；页面显示的版本号（`gui-go/web/index.html`、`gui/src/index.html`）与 `Cargo.lock` 仍是手工同步。统一版本来源见 [HANDOFF.md](./HANDOFF.md) TODO。

### Release（`.github/workflows/release.yml`）

以 `gui-go/mygo.json` 的版本为准：

1. `go run ./cmd/prepare-sidecars` 编译 release 版 `afterchat`；
2. `go tool mygo build` 产出 `gui-go/build/windows-amd64/`（GUI exe + NSIS 安装器）；
3. 打包便携包（GUI exe + 独立 `afterchat.exe`）与独立 CLI；
4. 创建 `v<version>` tag / GitHub Release。

当前实测：GUI exe 16.0 MB，NSIS 安装器 5.3 MB，独立 `afterchat.exe` 6.1 MB。

---

## 新增转换器

1. 新建 `crates/afterchat-<name>`，依赖 `afterchat-chatformat` 与 `afterchat-source`；
2. 实现 `afterchat_source::Source`（`name` / `probe` / `output_kind` / `convert`）；
3. 在根 `Cargo.toml` 的 `members` 注册；
4. 在 `crates/afterchat-cli/src/source.rs` 的 `Source` 枚举、`ALL` 顺序与 `implementation()` 中登记；
5. 在 `crates/afterchat-cli/src/main.rs` 增加同名 clap 子命令；
6. 更新 `gui-go/web/index.html` 的支持格式列表与帮助弹窗；
7. 在 `docs/converters/` 补转换器规格。

> `gui-go` 不再需要登记二进制、转换器常量或文件名预判；它只调用 `afterchat inspect/auto --json`。

> 若 Tauri 版尚未移除，还需同步 `gui/scripts/prepare-sidecars.mjs`、`gui/src-tauri` 与 `gui/src/`；该路径随 Tauri 一起废弃。

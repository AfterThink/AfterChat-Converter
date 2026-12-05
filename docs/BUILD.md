# 构建与开发指南

本仓库是 **Cargo Workspace Monorepo**：`crates/*` 是各平台转换器与公共库，`gui-go/` 是桌面端（mygo + Go）。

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
| `gui-go` | 桌面端：mygo + Go + 内嵌 Web 前端 + sidecar |
| `docs` | 契约、架构、GUI 规范、转换器文档与交接 TODO |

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

## 测试

```powershell
# Rust：单 bin、平台库与冻结 e2e
cargo test --workspace
cargo fmt --all -- --check

# Go：GUI 后端
cd gui-go
gofmt -l .
go vet ./...
go test ./...
```

`gui-go` 的交互路径主要靠 e2e 自动化验证；端到端契约测试位于 `crates/afterchat-cli/tests/`。

---

## CI / CD（现状）

### CI（`.github/workflows/ci.yml`）

矩阵：`windows-latest`、`macos-15-intel`、`macos-15`、`ubuntu-latest`、`ubuntu-24.04-arm`。每个平台都跑：

1. `cargo fmt --all -- --check`
2. 版本一致性：`gui-go/mygo.json` ↔ `afterchat --version`（后者由 `crates/afterchat-cli/build.rs` 读取前者注入）
3. Go：`gofmt -l`、`go vet`、`go test`
4. `cargo test --workspace`
5. `cargo clippy --workspace --all-targets -- -D warnings`

> 版本号单一来源是 **`gui-go/mygo.json`**：安装包由 mygo 读取；`afterchat --version` 由 build script 读取；页面通过 `App.Version` 运行时读取。不要再在 HTML / Cargo 包版本里手写应用版本。
>
> GUI 自动化 e2e 仍只在本地 Windows 跑；CI 只保证三平台编译与 CLI / Go 测试。见 [MAINTENANCE.md](./MAINTENANCE.md)。

### Release（`.github/workflows/release.yml`）

以 `gui-go/mygo.json` 的版本为准，矩阵构建：

| 平台 | Runner | GUI 产物 | CLI 产物 |
| --- | --- | --- | --- |
| Windows x64 | `windows-latest` | NSIS 安装器 + GUI-only 便携 zip | `afterchat-<version>-windows-x64.zip` |
| macOS x64 | `macos-15-intel` | `.dmg` + `.app` zip | `afterchat-<version>-macos-x64.zip` |
| macOS arm64 | `macos-15` | `.dmg` + `.app` zip | `afterchat-<version>-macos-arm64.zip` |
| Linux x64 | `ubuntu-latest` | mygo 的 `.tar.gz` / `.deb` / `.rpm` / `PKGBUILD` / `install.sh` | `afterchat-<version>-linux-x64.zip` |
| Linux arm64 | `ubuntu-24.04-arm` | 同上 | `afterchat-<version>-linux-arm64.zip` |

每个产物独立上传到 GitHub Release，不再把 GUI 和 CLI 混进同一个 zip。macOS 使用 ad-hoc 签名（`-sign -`），未做 Developer ID 签名/公证。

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

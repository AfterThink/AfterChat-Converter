# 维护与自动化 Runbook

这份文档回答两个问题：

1. 现在哪些行为有测试保护，可信度如何；
2. 新 session 能否只靠仓库信息完成日常维护与发版。

---

## 1. 测试地图

| 层 | 位置 | 规模 | 运行环境 |
| --- | --- | --- | --- |
| CLI e2e | `crates/afterchat-cli/tests/e2e_*.rs` | 53 个 | Windows / macOS / Linux CI |
| Rust 单元测试 | 各 crate 内 `#[cfg(test)]` | 与 e2e 合计 108 个 | Windows / macOS / Linux CI |
| Go 单元测试 | `gui-go/*_test.go` | 6 个 | Windows / macOS / Linux CI |
| GUI 自动化 e2e | `gui-go/scripts/e2e-demo.ps1` | 成功 + 失败两条主链路 | 本地 Windows（需要桌面 / WebView2） |
| 发布构建 | `.github/workflows/release.yml` | 5 个目标 | GitHub Actions |

CLI e2e 覆盖的是**真实二进制行为**：命令参数、stdout JSON、退出码、输出文件 / ZIP 结构、`.db`、AfterChat 解包、错误码。测试不 mock 转换器，失败通常就是真实回归。

GUI 自动化覆盖：启动、版本显示、拖放成功、失败态、日志流式回传、截图。它不覆盖所有按钮、对话框、i18n 文案和视觉细节。

---

## 2. 可信度判断

| 范围 | 可信度 | 说明 |
| --- | --- | --- |
| CLI 转换与契约 | **高** | 53 个 e2e，跨三平台跑；断言 JSON / 退出码 / 文件系统结果 |
| GUI Go 后端逻辑 | **中高** | 参数拼装、JSON 解析、错误码映射、输出路径选择有单测 |
| GUI 前端交互 / 视觉 | **中** | 一条 Windows 自动化主链路；其余靠人工截图 |
| macOS / Linux GUI | **仅构建** | release 会编译，但没有运行时 e2e；平台窗口行为未验证 |
| 发布流水线 | **高（已验证）** | v0.4.2 五个目标全部成功，产物已核对 |

---

## 3. 已知风险

- `map_conversion_error` 仍靠错误字符串分类（`not found` / `parse` 等）。平台 crate 改错误文案时可能影响 GUI 错误档位。
- GUI e2e 依赖 Windows 桌面与 WebView2，不适合直接塞进 GitHub Actions；目前 CI 只保证 GUI 能编译。
- macOS 产物是 ad-hoc 签名，没有 Developer ID 签名 / 公证；首次打开会有 Gatekeeper 提示。
- Linux 运行依赖 GTK3 / WebKitGTK，发行包已声明依赖，但未做真实桌面 smoke。
- `ensureSidecar` / `prepare-sidecars` 已改为按内容比较，避免同尺寸版本不更新；不要退回大小比较。
- 测试使用仓库内固定 fixture，不依赖网络；新增平台 fixture 时注意不要提交真实用户数据。

---

## 4. 发版 Runbook

```powershell
# 1. 只改唯一版本源
#    gui-go/mygo.json -> "version": "0.4.3"

# 2. 本地验证
cargo fmt --all -- --check
cargo test --workspace
cargo clippy --workspace --all-targets
cd gui-go
gofmt -l .
go vet ./...
go test ./...

# 3. 提交并推送
git add -A
git commit -m "release: 0.4.3"
git push origin master

# 4. 看流水线
gh run list --limit 4
gh run watch <release-run-id> --exit-status
```

发布 workflow 会：

1. 读 `gui-go/mygo.json` 的版本；
2. 若 `v<version>` 已存在则跳过；
3. 矩阵构建 Windows x64 / macOS x64 / macOS arm64 / Linux x64 / Linux arm64；
4. 每个产物单独上传，最后统一创建 GitHub Release。

失败时：

```powershell
gh run view <run-id> --log-failed
```

构建失败不会创建 tag；如果 tag 已创建但产物不全，需要先删除该 release / tag，再重跑。

---

## 5. 产物约定

| 平台 | GUI | CLI |
| --- | --- | --- |
| Windows x64 | `afterchat-converter-<ver>-windows-x64-setup.exe`、`...-portable.zip`（仅 GUI） | `afterchat-<ver>-windows-x64.zip` |
| macOS x64 | `afterchat-converter-<ver>-macos-x64.dmg`、`...-macos-x64.zip`（.app） | `afterchat-<ver>-macos-x64.zip` |
| macOS arm64 | `afterchat-converter-<ver>-macos-arm64.dmg`、`...-macos-arm64.zip`（.app） | `afterchat-<ver>-macos-arm64.zip` |
| Linux x64 | mygo 的 `.tar.gz` / `.deb` / `.rpm` / `PKGBUILD` / `install.sh` | `afterchat-<ver>-linux-x64.zip` |
| Linux arm64 | 同上 | `afterchat-<ver>-linux-arm64.zip` |

GUI 与 CLI 不再混在同一个 zip。

---

## 6. 能否 Human Not in the Loop？

**日常发版 / CLI 回归：基本可以。**  
版本源单一、CLI e2e 跨平台、release 已验证，新 session 按 Runbook 操作即可。

**GUI 改动：不建议完全不管。**  
GUI e2e 只有 Windows 本地主链路，macOS / Linux GUI 没有运行时验证；视觉和平台窗口问题仍需要人看一眼。

**平台相关修复：需要人参与验收。**  
CI 能保证编译和 CLI 行为，但不能证明 macOS / Linux 窗口、文件管理器 Reveal、WebKitGTK 运行时正常。

要进一步提高自动化，优先做：

1. Windows GUI e2e 进 CI（需要可交互桌面 / WebView2）；
2. macOS / Linux GUI smoke（至少启动 + 截图）；
3. 把 `map_conversion_error` 改成结构化错误码，去掉字符串匹配；
4. 给 GUI 状态机补更多自动化断言。

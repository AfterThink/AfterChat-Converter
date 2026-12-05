# `afterchat` CLI 契约

> 状态：单 bin 迁移期间的有效契约。`afterchat-cli` 先用临时 legacy 适配器转发旧 bin，平台 crate 完成 `Source` 化后替换为 in-process 调度；**命令行、JSON、退出码、文件输出语义不变**。

## 1. 命令面

```powershell
afterchat <source> <input...> [-o PATH] [--json]
afterchat auto <input> [-o PATH] [--json]
afterchat inspect <input> [--json]
afterchat unpack <zip> [-o DIR] [--json]
afterchat list [--json]
```

`source`：`ai-studio` / `cherry` / `qwen` / `claude` / `rikka` / `chatgpt` / `deepseek`。

- 多数 source 只接受 1 个输入；`qwen` 接受 1 个或多个。
- `-o/--output` 语义沿用各转换器：目录、显式 `.zip`，或单文件 `.md`。
- 不给 `-o` 时，输出写回输入文件同级（各转换器的默认行为）。

## 2. 输出与日志

- **不带 `--json`**：人类输出，stdout / stderr 原样转发转换器输出。
- **带 `--json`**：
  - `stdout` **只允许出现一个 JSON 对象**；
  - 进度、日志、原始 stderr 全部走 `stderr`；
  - 调用方不应解析 stderr 文案，只用于展示详情。

## 3. `inspect`

只检查、不转换、不产生输出文件。路径存在但格式不支持时仍算成功（`supported=false`）。

```json
{
  "ok": true,
  "path": "C:\\data\\chatgpt-export.zip",
  "kind": "file",
  "supported": true,
  "source": "chatgpt",
  "confidence": "definite",
  "archive": false,
  "outputKind": "directory",
  "outputExt": null,
  "candidates": [
    { "source": "chatgpt", "confidence": "definite", "reason": "conversations.json contains mapping" }
  ],
  "reason": null
}
```

字段：

- `kind`: `file` | `dir`
- `source`: 命中的平台；无法判断时为 `null`
- `confidence`: `definite` | `likely` | `unknown`
- `archive`: 是否为 AfterChat 规范 ZIP
- `outputKind`: `file` | `directory`
- `outputExt`: `outputKind=file` 时的建议扩展名（AI Studio / Qwen 单体导出为 `.md`，Qwen 全部导出为 `.zip`）
- `candidates`: 所有探测结果，按置信度降序

路径不存在：

```json
{ "ok": false, "code": "not_found", "message": "..." }
```

## 4. `convert` / `auto` 结果

成功：

```json
{
  "ok": true,
  "source": "chatgpt",
  "outputs": ["C:\\data\\chat-export-chatgpt-all-1740000000000.zip"],
  "conversations": 12,
  "failed": 0,
  "warnings": []
}
```

`conversations` / `failed` / `warnings` 为可选字段；迁移期 legacy 适配器可能不填。

失败：

```json
{ "ok": false, "code": "parse_failed", "message": "..." }
```

错误码：

| `code` | 含义 | 退出码 |
| :--- | :--- | ---: |
| `usage` | 参数错误（clap） | 2 |
| `unsupported` | 后缀/容器不在支持范围 | 3 |
| `not_found` | 输入路径不存在或不可读 | 4 |
| `parse_failed` | 输入内容无法解析 | 5 |
| `conversion_failed` | 转换过程其他失败 | 6 |
| `internal` | CLI 内部错误 | 1 |

成功退出码为 `0`。

## 5. `auto` 路由

1. `inspect` 识别为 AfterChat 归档 → `unpack`；
2. 有 `definite` 命中 → 只跑该 source；
3. 只有 `likely` 命中 → 先试命中项，失败再试其余；
4. 无法判断 → 按固定顺序尝试全部：
   `ai-studio → cherry → qwen → claude → rikka → chatgpt → deepseek`；
5. 全部失败 → 若任一尝试返回 `parse_failed`，整体 `code=parse_failed`；否则 `conversion_failed`，并带回每轮错误摘要。

## 6. 探测规则（`probe`）

廉价探测，不做完整转换：

- 文件名特征（ChatGPT / Claude / Cherry / Qwen / Rikka / DeepSeek / AI Studio）；
- ZIP 中央目录条目名；
- `conversations.json` 的前段内容（`mapping` → ChatGPT，`chat_messages` → Claude）；
- JSON 顶层键（流式读取，不构造完整 Value）：
  - AI Studio：`chunkedPrompt` / `runSettings` / `systemInstruction`
  - Cherry：`localStorage` / `indexedDB`
  - DeepSeek：`current_message_id` / `inserted_at`
- SQLite 文件头 `SQLite format 3\0` → Rikka；
- AfterChat ZIP：只含 Markdown、且不含平台原始文件（沿用 `chatformat::is_afterchat_zip`）。

**负向要求**：未知文件必须返回 `supported=false` 或 `source=null`，不得误判为某个平台。

## 7. 支持的后缀

- 文件：`.zip` / `.json` / `.db` / `.sqlite` / 无后缀；
- 目录：允许，具体能力由 `auto` 探测或顺序尝试决定。

> 注意：这修正了旧 GUI 白名单遗漏 `.db` 的问题。

## 8. 确定性约定（测试与结果归一化）

- ZIP 文件名里的毫秒时间戳由转换器生成，调用方用模式匹配，不写死；
- AI Studio 的 `Time` 取输入文件 mtime，测试 fixture 必须固定 mtime；
- 换行统一按 LF 比较；
- `outputs` 排序后输出。

## 9. 实现结构

```text
crates/afterchat-source         Source trait + 廉价探测工具
crates/afterchat-<platform>     7 个平台解析器，实现 Source::probe / convert
crates/afterchat-cli            bin afterchat：clap、inspect、auto、JSON、解包
gui-go/                         只调用 afterchat inspect/auto --json
```

- 平台 crate 不再产出独立二进制；`cargo build --release --bin afterchat` 即可。
- `inspect` 汇总各平台 `probe` 的候选结果，不加载完整 JSON、不做转换。
- `auto` 在进程内按 `Source` 顺序调用 `convert`，失败时汇总每轮错误。
- AfterChat ZIP 的解包在 `afterchat-cli` 内完成，平台 crate 不再特判。

## 10. 迁移验收与测试冻结

- `crates/afterchat-cli/tests/e2e_*.rs` 是本契约的端到端测试，只依赖命令面 / stdout JSON / 退出码 / 文件树；
- 这些测试已冻结：后续重构提交不得修改断言；若必须修改，先说明原因；
- 平台 crate 的旧 `integration_cli.rs` 已删除，端到端覆盖统一由 `afterchat` 承担；
- 平台内部逻辑用单元测试覆盖，不进入 CLI 契约。

//! CLI 契约端到端：`inspect` / `auto` / `unpack` / `list` / `--json` / 退出码。
//!
//! 这些断言只依赖 `docs/CLI.md` 的外部契约，不关心内部实现。
//! 迁移期通过 `legacy.rs` 调用旧转换器，替换为进程内调用后本文件必须保持原样。

use std::fs;
use std::io::Write;
use std::path::Path;
use std::process::{Command, Output};

use serde_json::{Value, json};
use tempfile::TempDir;
use zip::write::SimpleFileOptions;

const AI_STUDIO: &str = r##"{
    "runSettings": {"model": "gemini-2.5-pro"},
    "systemInstruction": {"text": "# System"},
    "chunkedPrompt": {"chunks": [
        {"role": "user", "text": "# Hello"},
        {"role": "model", "text": "thinking", "isThought": true},
        {"role": "model", "text": "world"}
    ]}
}"##;

fn run(args: &[String]) -> Output {
    Command::new(env!("CARGO_BIN_EXE_afterchat"))
        .args(args)
        .output()
        .expect("run afterchat")
}

fn path_arg(path: &Path) -> String {
    path.to_string_lossy().into_owned()
}

fn json_stdout(output: &Output) -> Value {
    let stdout = String::from_utf8_lossy(&output.stdout);
    serde_json::from_str(stdout.trim()).unwrap_or_else(|err| {
        panic!(
            "stdout is not one JSON object: {err}\nstdout:\n{stdout}\nstderr:\n{}",
            String::from_utf8_lossy(&output.stderr)
        )
    })
}

fn write_zip(path: &Path, entries: &[(&str, &str)]) {
    let file = fs::File::create(path).unwrap();
    let mut zip = zip::ZipWriter::new(file);
    for (name, content) in entries {
        zip.start_file(*name, SimpleFileOptions::default()).unwrap();
        zip.write_all(content.as_bytes()).unwrap();
    }
    zip.finish().unwrap();
}

fn inspect(path: &Path) -> (Output, Value) {
    let output = run(&["inspect".to_string(), path_arg(path), "--json".to_string()]);
    let value = json_stdout(&output);
    (output, value)
}

#[test]
fn list_json_lists_sources_in_auto_order() {
    let output = run(&["list".to_string(), "--json".to_string()]);
    assert!(output.status.success());
    let value = json_stdout(&output);
    let names: Vec<_> = value["sources"]
        .as_array()
        .unwrap()
        .iter()
        .map(|item| item["name"].as_str().unwrap().to_string())
        .collect();
    assert_eq!(
        names,
        [
            "ai-studio",
            "cherry",
            "qwen",
            "claude",
            "rikka",
            "chatgpt",
            "deepseek"
        ]
    );
}

#[test]
fn inspect_detects_afterchat_archive() {
    let dir = TempDir::new().unwrap();
    let zip = dir.path().join("export.zip");
    write_zip(&zip, &[("2024-01-01 hello.md", "# Hello\n")]);

    let (output, value) = inspect(&zip);
    assert!(output.status.success());
    assert_eq!(value["ok"], true);
    assert_eq!(value["archive"], true);
    assert_eq!(value["supported"], true);
    assert!(value["source"].is_null());
    assert_eq!(value["outputKind"], "directory");
}

#[test]
fn inspect_detects_platform_zip_shapes() {
    let dir = TempDir::new().unwrap();

    let chatgpt = dir.path().join("no-hint.zip");
    write_zip(&chatgpt, &[("conversations.json", r#"[{"mapping":{}}]"#)]);
    let (_, value) = inspect(&chatgpt);
    assert_eq!(value["source"], "chatgpt");
    assert_eq!(value["confidence"], "definite");

    let claude = dir.path().join("export.zip");
    write_zip(
        &claude,
        &[("conversations.json", r#"[{"chat_messages":[]}]"#)],
    );
    let (_, value) = inspect(&claude);
    assert_eq!(value["source"], "claude");

    let deepseek = dir.path().join("backup.zip");
    write_zip(&deepseek, &[("chat_sessions/session.json", "{}")]);
    let (_, value) = inspect(&deepseek);
    assert_eq!(value["source"], "deepseek");

    let cherry = dir.path().join("data.zip");
    write_zip(&cherry, &[("data.json", "{}")]);
    let (_, value) = inspect(&cherry);
    assert_eq!(value["source"], "cherry");
}

#[test]
fn inspect_detects_single_json_shapes() {
    let dir = TempDir::new().unwrap();

    let ai = dir.path().join("prompt.json");
    fs::write(&ai, AI_STUDIO).unwrap();
    let (_, value) = inspect(&ai);
    assert_eq!(value["source"], "ai-studio");
    assert_eq!(value["outputKind"], "file");
    assert_eq!(value["outputExt"], ".md");

    let qwen = dir.path().join("sessions.json");
    fs::write(&qwen, r#"[{"chat":{"messages":[]}}]"#).unwrap();
    let (_, value) = inspect(&qwen);
    assert_eq!(value["source"], "qwen");
    assert_eq!(value["outputKind"], "file");
    assert_eq!(value["outputExt"], ".md");
}

#[test]
fn inspect_accepts_sqlite_files() {
    let dir = TempDir::new().unwrap();
    let db = dir.path().join("notes.db");
    let mut bytes = b"SQLite format 3\0".to_vec();
    bytes.resize(100, 0);
    fs::write(&db, bytes).unwrap();

    let (_, value) = inspect(&db);
    assert_eq!(value["supported"], true);
    assert_eq!(value["source"], "rikka");
    assert_eq!(value["confidence"], "definite");
    assert_eq!(value["outputKind"], "directory");
}

#[test]
fn inspect_rejects_unknown_extension() {
    let dir = TempDir::new().unwrap();
    let png = dir.path().join("screenshot.png");
    fs::write(&png, b"\x89PNG").unwrap();

    let (output, value) = inspect(&png);
    assert!(output.status.success());
    assert_eq!(value["supported"], false);
    assert_eq!(value["confidence"], "unknown");
    assert!(value["source"].is_null());
}

#[test]
fn inspect_missing_input_returns_not_found() {
    let dir = TempDir::new().unwrap();
    let missing = dir.path().join("missing.json");
    let output = run(&[
        "inspect".to_string(),
        path_arg(&missing),
        "--json".to_string(),
    ]);
    assert_eq!(output.status.code(), Some(4));
    let value = json_stdout(&output);
    assert_eq!(value["ok"], false);
    assert_eq!(value["code"], "not_found");
}

#[test]
fn auto_unpacks_afterchat_archive() {
    let dir = TempDir::new().unwrap();
    let zip = dir.path().join("export.zip");
    write_zip(
        &zip,
        &[
            ("2024-01-01 hello.md", "# Hello\n"),
            ("2024-01-02 travel.md", "# Travel\n"),
        ],
    );
    let out = dir.path().join("unpacked");

    let output = run(&[
        "auto".to_string(),
        path_arg(&zip),
        "-o".to_string(),
        path_arg(&out),
        "--json".to_string(),
    ]);
    assert!(
        output.status.success(),
        "stderr: {}",
        String::from_utf8_lossy(&output.stderr)
    );
    let value = json_stdout(&output);
    assert_eq!(value["source"], "afterchat");
    assert_eq!(value["files"], 2);
    assert!(out.join("2024-01-01 hello.md").is_file());
    assert!(out.join("2024-01-02 travel.md").is_file());
}

#[test]
fn auto_converts_ai_studio_json() {
    let dir = TempDir::new().unwrap();
    let input = dir.path().join("prompt.json");
    fs::write(&input, AI_STUDIO).unwrap();

    let output = run(&["auto".to_string(), path_arg(&input), "--json".to_string()]);
    assert!(
        output.status.success(),
        "stderr: {}",
        String::from_utf8_lossy(&output.stderr)
    );
    let value = json_stdout(&output);
    assert_eq!(value["source"], "ai-studio");
    assert!(dir.path().join("prompt.md").is_file());

    let outputs = value["outputs"].as_array().unwrap();
    assert_eq!(outputs.len(), 1);
    assert!(outputs[0].as_str().unwrap().ends_with("prompt.md"));
}

#[test]
fn auto_reports_parse_failure_for_bad_json() {
    let dir = TempDir::new().unwrap();
    let input = dir.path().join("chatgpt-bad.json");
    fs::write(&input, json!({"hello": "world"}).to_string()).unwrap();

    let output = run(&["auto".to_string(), path_arg(&input), "--json".to_string()]);
    assert_eq!(output.status.code(), Some(5));
    let value = json_stdout(&output);
    assert_eq!(value["ok"], false);
    assert_eq!(value["code"], "parse_failed");
}

#[test]
fn explicit_source_json_contract() {
    let dir = TempDir::new().unwrap();
    let input = dir.path().join("prompt.json");
    fs::write(&input, AI_STUDIO).unwrap();

    let output = run(&[
        "ai-studio".to_string(),
        path_arg(&input),
        "--json".to_string(),
    ]);
    assert!(output.status.success());
    let value = json_stdout(&output);
    assert_eq!(value["ok"], true);
    assert_eq!(value["source"], "ai-studio");
    assert!(dir.path().join("prompt.md").is_file());
}

#[test]
fn explicit_source_parse_failure_is_json() {
    let dir = TempDir::new().unwrap();
    let input = dir.path().join("bad.json");
    fs::write(&input, r#"{"hello":"world"}"#).unwrap();

    let output = run(&[
        "chatgpt".to_string(),
        path_arg(&input),
        "--json".to_string(),
    ]);
    assert_eq!(output.status.code(), Some(5));
    let value = json_stdout(&output);
    assert_eq!(value["code"], "parse_failed");
    assert!(
        !String::from_utf8_lossy(&output.stderr).is_empty(),
        "raw converter logs must go to stderr"
    );
}

#[test]
fn unsupported_input_returns_unsupported() {
    let dir = TempDir::new().unwrap();
    let png = dir.path().join("image.png");
    fs::write(&png, b"\x89PNG").unwrap();

    let output = run(&["auto".to_string(), path_arg(&png), "--json".to_string()]);
    assert_eq!(output.status.code(), Some(3));
    let value = json_stdout(&output);
    assert_eq!(value["code"], "unsupported");
}

#[test]
fn unpack_requires_afterchat_archive() {
    let dir = TempDir::new().unwrap();
    let zip = dir.path().join("chatgpt.zip");
    write_zip(&zip, &[("conversations.json", r#"[{"mapping":{}}]"#)]);

    let output = run(&["unpack".to_string(), path_arg(&zip), "--json".to_string()]);
    assert_eq!(output.status.code(), Some(3));
    let value = json_stdout(&output);
    assert_eq!(value["code"], "unsupported");
}

#[test]
fn explicit_source_rejects_multiple_inputs() {
    let output = run(&[
        "chatgpt".to_string(),
        "a.json".to_string(),
        "b.json".to_string(),
        "--json".to_string(),
    ]);
    assert_eq!(output.status.code(), Some(2));
    let value = json_stdout(&output);
    assert_eq!(value["code"], "usage");
}

//! CLI 端到端：合成一份 Claude 导出 ZIP，跑 `afterchat claude`，检查产出的 ZIP 结构。

use std::fs;
use std::io::Write;
use std::process::Command;

use assert_cmd::prelude::*;
use tempfile::TempDir;

fn build_fixture(dir: &TempDir) -> std::path::PathBuf {
    let zip_path = dir.path().join("data-test-batch-0000.zip");
    let file = fs::File::create(&zip_path).expect("create fixture zip");
    let mut zip = zip::ZipWriter::new(file);
    let options = zip::write::SimpleFileOptions::default()
        .compression_method(zip::CompressionMethod::Deflated);

    let conversations = r##"[
        {
            "uuid": "u-1",
            "name": "Hello World",
            "created_at": "2024-09-09T14:22:31.424169Z",
            "updated_at": "2024-09-09T15:00:00.000000Z",
            "chat_messages": [
                {"sender": "human", "text": "# Question", "attachments": [], "files": []},
                {"sender": "assistant", "text": "Answer", "attachments": [], "files": []}
            ]
        },
        {
            "uuid": "u-2",
            "name": "Empty",
            "created_at": "2024-09-10T14:22:31.424169Z",
            "chat_messages": []
        }
    ]"##;

    zip.start_file("conversations.json", options).unwrap();
    zip.write_all(conversations.as_bytes()).unwrap();
    zip.start_file("users.json", options).unwrap();
    zip.write_all(b"[]").unwrap();
    zip.finish().unwrap();

    zip_path
}

#[test]
fn converts_claude_zip_into_directory() {
    let dir = TempDir::new().unwrap();
    let input = build_fixture(&dir);
    let out_dir = dir.path().join("vault");

    Command::cargo_bin("afterchat")
        .map(|mut cmd| {
            cmd.args(["claude"]);
            cmd
        })
        .unwrap()
        .arg(&input)
        .arg("-o")
        .arg(&out_dir)
        .assert()
        .success();

    assert!(out_dir.exists());
    assert!(out_dir.join("export-failures.md").exists());

    let files: Vec<std::path::PathBuf> = fs::read_dir(&out_dir)
        .unwrap()
        .map(|entry| entry.unwrap().path())
        .collect();

    let entry_path = files
        .iter()
        .find(|path| {
            path.file_name()
                .unwrap()
                .to_string_lossy()
                .ends_with("-Hello World.md")
        })
        .expect("conversation file should be `{time}-Hello World.md`");

    let markdown = fs::read_to_string(entry_path).unwrap();
    assert!(markdown.starts_with("## Metadata\n"), "{markdown}");
    assert!(markdown.contains("- **Model:** `Unknown`\n"), "{markdown}");
    assert!(markdown.contains("- **Time:** 2024-09-09 "), "{markdown}");
    assert!(
        markdown.contains("- **URL:** https://claude.ai/chat/u-1\n"),
        "{markdown}"
    );
    assert!(
        markdown.contains("### 🧑‍💻 User\n\n**Question**\n"),
        "{markdown}"
    );
    assert!(
        markdown.contains("### 🤖 Assistant\n\nAnswer\n"),
        "{markdown}"
    );
}

#[test]
fn converts_claude_zip_into_explicit_zip() {
    let dir = TempDir::new().unwrap();
    let input = build_fixture(&dir);
    let out_zip = dir.path().join("out").join("exported.zip");

    Command::cargo_bin("afterchat")
        .map(|mut cmd| {
            cmd.args(["claude"]);
            cmd
        })
        .unwrap()
        .arg(&input)
        .arg("-o")
        .arg(&out_zip)
        .assert()
        .success();

    assert!(out_zip.exists());

    let file = fs::File::open(&out_zip).unwrap();
    let mut archive = zip::ZipArchive::new(file).unwrap();
    let names: Vec<String> = (0..archive.len())
        .map(|index| archive.by_index(index).unwrap().name().to_string())
        .collect();

    assert!(names.iter().any(|name| name == "export-failures.md"));
    assert!(names.iter().any(|name| name.ends_with("-Hello World.md")));
}

#[test]
fn unpacks_afterchat_zip_directly() {
    let dir = TempDir::new().unwrap();
    let afterchat_zip = dir.path().join("afterchat_vault.zip");

    {
        let file = fs::File::create(&afterchat_zip).unwrap();
        let mut zip = zip::ZipWriter::new(file);
        zip.start_file("sample.md", zip::write::SimpleFileOptions::default())
            .unwrap();
        zip.write_all(b"# Hello Claude Vault").unwrap();
        zip.finish().unwrap();
    }

    let out_dir = dir.path().join("unpacked");

    Command::cargo_bin("afterchat")
        .map(|mut cmd| {
            cmd.args(["claude"]);
            cmd
        })
        .unwrap()
        .arg(&afterchat_zip)
        .arg("-o")
        .arg(&out_dir)
        .assert()
        .success();

    assert!(out_dir.join("sample.md").exists());
    assert_eq!(
        fs::read_to_string(out_dir.join("sample.md")).unwrap(),
        "# Hello Claude Vault"
    );
}

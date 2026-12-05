use std::env;
use std::fs;
use std::path::PathBuf;

fn main() {
    let manifest_dir = PathBuf::from(env::var("CARGO_MANIFEST_DIR").expect("CARGO_MANIFEST_DIR"));
    let version_file = manifest_dir.join("../../gui-go/mygo.json");
    println!("cargo:rerun-if-changed={}", version_file.display());

    let raw = fs::read_to_string(&version_file).unwrap_or_else(|err| {
        panic!(
            "failed to read application version from {}: {err}",
            version_file.display()
        )
    });
    let version = json_string_field(&raw, "version").unwrap_or_else(|| {
        panic!(
            "missing string field \"version\" in {}",
            version_file.display()
        )
    });
    println!("cargo:rustc-env=AFTERCHAT_VERSION={version}");
}

/// Minimal extraction of a top-level JSON string field, avoiding a build-dependency.
fn json_string_field(raw: &str, field: &str) -> Option<String> {
    let marker = format!("\"{field}\"");
    let start = raw.find(&marker)? + marker.len();
    let rest = &raw[start..];
    let rest = &rest[rest.find(':')? + 1..];
    let rest = &rest[rest.find('"')? + 1..];
    let end = rest.find('"')?;
    Some(rest[..end].to_string())
}

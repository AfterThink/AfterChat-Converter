//! 廉价探测工具：文件名、ZIP 条目、JSON 顶层键、SQLite 文件头。

use std::fs::File;
use std::io::{BufReader, Read};
use std::path::{Path, PathBuf};

use serde::Deserializer;
use serde::de::{DeserializeSeed, IgnoredAny, MapAccess, SeqAccess, Visitor};
use walkdir::WalkDir;

pub fn filename_lower(path: &Path) -> String {
    path.file_name()
        .and_then(|name| name.to_str())
        .unwrap_or("")
        .to_ascii_lowercase()
}

pub fn extension(path: &Path) -> String {
    path.extension()
        .and_then(|ext| ext.to_str())
        .unwrap_or("")
        .to_ascii_lowercase()
}

/// 文件名里出现任一关键词时返回可读原因。
pub fn filename_hint(path: &Path, needles: &[&str]) -> Option<String> {
    let name = filename_lower(path);
    needles
        .iter()
        .find(|needle| name.contains(*needle))
        .map(|needle| format!("filename contains \"{needle}\""))
}

pub fn is_hex64_stem(path: &Path) -> bool {
    let name = filename_lower(path);
    let Some(stem) = name.strip_suffix(".json") else {
        return false;
    };
    stem.len() == 64 && stem.chars().all(|c| c.is_ascii_hexdigit())
}

pub fn has_sqlite_header(path: &Path) -> bool {
    let Ok(mut file) = File::open(path) else {
        return false;
    };
    let mut header = [0u8; 16];
    file.read_exact(&mut header).is_ok() && &header == b"SQLite format 3\0"
}

pub fn zip_entry_names(path: &Path) -> Option<Vec<String>> {
    let file = File::open(path).ok()?;
    let mut archive = zip::ZipArchive::new(file).ok()?;
    let mut names = Vec::with_capacity(archive.len());
    for index in 0..archive.len() {
        let entry = archive.by_index(index).ok()?;
        names.push(entry.name().to_string());
    }
    Some(names)
}

/// 读取 ZIP 里某个文件（按 basename 匹配）的前 `limit` 字节。
pub fn zip_entry_head(path: &Path, entry_name: &str, limit: usize) -> Option<String> {
    let file = File::open(path).ok()?;
    let mut archive = zip::ZipArchive::new(file).ok()?;
    let wanted = entry_name.to_ascii_lowercase();
    let suffix = format!("/{wanted}");
    let mut best: Option<(usize, usize)> = None;

    for index in 0..archive.len() {
        let entry = archive.by_index(index).ok()?;
        if entry.is_dir() {
            continue;
        }
        let name = entry.name().to_ascii_lowercase();
        if name != wanted && !name.ends_with(&suffix) {
            continue;
        }
        let depth = name.matches('/').count();
        if best.is_none_or(|(best_depth, _)| depth < best_depth) {
            best = Some((depth, index));
        }
    }

    let (_, index) = best?;
    let mut entry = archive.by_index(index).ok()?;
    let mut buf = vec![0u8; limit];
    let read = entry.read(&mut buf).ok()?;
    buf.truncate(read);
    Some(String::from_utf8_lossy(&buf).into_owned())
}

/// 目录里前 `limit` 个条目（含文件与子目录），最多下钻 `max_depth` 层。
pub fn walk_entries(root: &Path, max_depth: usize, limit: usize) -> Vec<PathBuf> {
    WalkDir::new(root)
        .max_depth(max_depth)
        .into_iter()
        .filter_map(Result::ok)
        .take(limit)
        .map(|entry| entry.into_path())
        .collect()
}

#[derive(Debug, Default)]
pub struct JsonShape {
    pub keys: Vec<String>,
}

impl JsonShape {
    pub fn has(&self, key: &str) -> bool {
        self.keys.iter().any(|k| k == key)
    }

    pub fn has_any(&self, keys: &[&str]) -> bool {
        keys.iter().any(|key| self.has(key))
    }
}

/// 流式读取 JSON 顶层键；顶层是数组时取第一个对象。
pub fn json_shape(path: &Path) -> Option<JsonShape> {
    let file = File::open(path).ok()?;
    let mut deserializer = serde_json::Deserializer::from_reader(BufReader::new(file));
    ShapeSeed.deserialize(&mut deserializer).ok()
}

struct ShapeSeed;

impl<'de> DeserializeSeed<'de> for ShapeSeed {
    type Value = JsonShape;

    fn deserialize<D>(self, deserializer: D) -> Result<Self::Value, D::Error>
    where
        D: Deserializer<'de>,
    {
        deserializer.deserialize_any(ShapeVisitor)
    }
}

struct ShapeVisitor;

impl<'de> Visitor<'de> for ShapeVisitor {
    type Value = JsonShape;

    fn expecting(&self, formatter: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        formatter.write_str("a JSON object or an array of objects")
    }

    fn visit_map<A>(self, mut map: A) -> Result<Self::Value, A::Error>
    where
        A: MapAccess<'de>,
    {
        let mut keys = Vec::new();
        while let Some(key) = map.next_key::<String>()? {
            keys.push(key);
            let _: IgnoredAny = map.next_value()?;
        }
        Ok(JsonShape { keys })
    }

    fn visit_seq<A>(self, mut seq: A) -> Result<Self::Value, A::Error>
    where
        A: SeqAccess<'de>,
    {
        let first: Option<JsonShape> = seq.next_element_seed(ShapeSeed)?;
        while seq.next_element::<IgnoredAny>()?.is_some() {}
        Ok(first.unwrap_or_default())
    }
}

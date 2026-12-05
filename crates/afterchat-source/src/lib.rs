//! 输入源契约：每个平台转换器实现 [`Source`]，CLI 只负责编排。
//!
//! 这里刻意不依赖 `chatformat`：本 crate 描述「输入是什么」，
//! `chatformat` 描述「输出长什么样」。

use std::path::{Path, PathBuf};

use anyhow::{Result, bail};

pub mod detect;

#[derive(Clone, Copy, Debug, Eq, PartialEq, Ord, PartialOrd)]
pub enum Confidence {
    Unknown,
    Likely,
    Definite,
}

impl Confidence {
    pub fn as_str(self) -> &'static str {
        match self {
            Confidence::Unknown => "unknown",
            Confidence::Likely => "likely",
            Confidence::Definite => "definite",
        }
    }
}

#[derive(Clone, Debug)]
pub struct Probe {
    pub confidence: Confidence,
    pub reason: String,
}

impl Probe {
    pub fn unknown() -> Self {
        Self {
            confidence: Confidence::Unknown,
            reason: String::new(),
        }
    }

    pub fn likely(reason: impl Into<String>) -> Self {
        Self {
            confidence: Confidence::Likely,
            reason: reason.into(),
        }
    }

    pub fn definite(reason: impl Into<String>) -> Self {
        Self {
            confidence: Confidence::Definite,
            reason: reason.into(),
        }
    }
}

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum OutputKind {
    File { ext: &'static str },
    Directory,
}

impl OutputKind {
    pub fn as_str(self) -> &'static str {
        match self {
            OutputKind::File { .. } => "file",
            OutputKind::Directory => "directory",
        }
    }

    pub fn ext(self) -> Option<&'static str> {
        match self {
            OutputKind::File { ext } => Some(ext),
            OutputKind::Directory => None,
        }
    }
}

#[derive(Clone, Debug)]
pub struct ConvertRequest {
    pub inputs: Vec<PathBuf>,
    pub output: Option<PathBuf>,
    pub show_progress: bool,
}

impl ConvertRequest {
    pub fn single_input(&self) -> Result<&Path> {
        match self.inputs.as_slice() {
            [input] => Ok(input),
            [] => bail!("no input provided"),
            _ => bail!("this source accepts exactly one input"),
        }
    }
}

#[derive(Clone, Debug, Default)]
pub struct ConvertReport {
    pub conversations: usize,
    pub failed: usize,
    pub outputs: Vec<PathBuf>,
    pub warnings: Vec<String>,
}

/// 一个可探测、可转换的输入源。
pub trait Source: Send + Sync {
    /// CLI 子命令与 JSON 里的稳定名字。
    fn name(&self) -> &'static str;

    /// 只看输入，不做转换、不产生副作用。
    fn probe(&self, input: &Path) -> Probe;

    /// 不给 `-o` 时该输入会产出文件还是目录。
    fn output_kind(&self, input: &Path) -> OutputKind;

    fn convert(&self, request: &ConvertRequest) -> Result<ConvertReport>;
}

use std::fmt;

/// 已支持的转换器来源。顺序即 auto 的兜底尝试顺序。
#[derive(Clone, Copy, Debug, Eq, PartialEq, Ord, PartialOrd, Hash)]
pub enum Source {
    AiStudio,
    Cherry,
    Qwen,
    Claude,
    Rikka,
    Chatgpt,
    Deepseek,
}

impl Source {
    pub const ALL: [Source; 7] = [
        Source::AiStudio,
        Source::Cherry,
        Source::Qwen,
        Source::Claude,
        Source::Rikka,
        Source::Chatgpt,
        Source::Deepseek,
    ];

    /// 命令行子命令与 JSON 里的名字。
    pub fn name(self) -> &'static str {
        match self {
            Source::AiStudio => "ai-studio",
            Source::Cherry => "cherry",
            Source::Qwen => "qwen",
            Source::Claude => "claude",
            Source::Rikka => "rikka",
            Source::Chatgpt => "chatgpt",
            Source::Deepseek => "deepseek",
        }
    }

    /// 平台 crate 的 `Source` 实现。
    pub fn implementation(self) -> &'static dyn afterchat_source::Source {
        match self {
            Source::AiStudio => &afterchat_ai_studio::Converter,
            Source::Cherry => &afterchat_cherry::Converter,
            Source::Qwen => &afterchat_qwen::Converter,
            Source::Claude => &afterchat_claude::Converter,
            Source::Rikka => &afterchat_rikka::Converter,
            Source::Chatgpt => &afterchat_chatgpt::Converter,
            Source::Deepseek => &afterchat_deepseek::Converter,
        }
    }
}

impl fmt::Display for Source {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(self.name())
    }
}

pub use afterchat_source::{Confidence, OutputKind};

#[derive(Clone, Debug)]
pub struct Probe {
    pub source: Source,
    pub confidence: Confidence,
    pub reason: String,
}

impl Probe {
    pub fn new(source: Source, confidence: Confidence, reason: impl Into<String>) -> Self {
        Self {
            source,
            confidence,
            reason: reason.into(),
        }
    }
}

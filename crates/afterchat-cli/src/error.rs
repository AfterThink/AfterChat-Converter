use std::fmt;

#[derive(Debug)]
pub enum CliError {
    Usage(String),
    Unsupported(String),
    NotFound(String),
    ParseFailed(String),
    ConversionFailed(String),
    Internal(String),
}

impl CliError {
    pub fn code(&self) -> &'static str {
        match self {
            CliError::Usage(_) => "usage",
            CliError::Unsupported(_) => "unsupported",
            CliError::NotFound(_) => "not_found",
            CliError::ParseFailed(_) => "parse_failed",
            CliError::ConversionFailed(_) => "conversion_failed",
            CliError::Internal(_) => "internal",
        }
    }

    pub fn exit_code(&self) -> i32 {
        match self {
            CliError::Usage(_) => 2,
            CliError::Unsupported(_) => 3,
            CliError::NotFound(_) => 4,
            CliError::ParseFailed(_) => 5,
            CliError::ConversionFailed(_) => 6,
            CliError::Internal(_) => 1,
        }
    }

    pub fn message(&self) -> &str {
        match self {
            CliError::Usage(m)
            | CliError::Unsupported(m)
            | CliError::NotFound(m)
            | CliError::ParseFailed(m)
            | CliError::ConversionFailed(m)
            | CliError::Internal(m) => m,
        }
    }
}

impl fmt::Display for CliError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str(self.message())
    }
}

impl std::error::Error for CliError {}

impl From<std::io::Error> for CliError {
    fn from(err: std::io::Error) -> Self {
        if err.kind() == std::io::ErrorKind::NotFound {
            CliError::NotFound(err.to_string())
        } else {
            CliError::Internal(err.to_string())
        }
    }
}

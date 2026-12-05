use std::path::{Path, PathBuf};

use crate::error::CliError;

pub struct UnpackResult {
    pub output: PathBuf,
    pub files: usize,
}

pub fn unpack(zip: &Path, output: Option<&Path>) -> Result<UnpackResult, CliError> {
    let meta = std::fs::metadata(zip).map_err(|err| {
        if err.kind() == std::io::ErrorKind::NotFound {
            CliError::NotFound(format!("input not found: {}", zip.display()))
        } else {
            CliError::NotFound(format!("cannot read {}: {err}", zip.display()))
        }
    })?;
    if meta.is_dir() {
        return Err(CliError::Unsupported(format!(
            "not a zip archive: {}",
            zip.display()
        )));
    }
    if !chatformat::is_afterchat_zip(zip) {
        return Err(CliError::Unsupported(format!(
            "not an AfterChat markdown archive: {}",
            zip.display()
        )));
    }

    let dest = match output {
        Some(path) => path.to_path_buf(),
        None => default_destination(zip),
    };
    let files = chatformat::unpack_zip(zip, &dest)
        .map_err(|err| CliError::ConversionFailed(format!("unpack failed: {err:#}")))?;
    Ok(UnpackResult {
        output: dest,
        files,
    })
}

fn default_destination(zip: &Path) -> PathBuf {
    let mut name = zip
        .file_stem()
        .map(|stem| stem.to_os_string())
        .unwrap_or_else(|| "afterchat_extracted".into());
    if name.is_empty() {
        name = "afterchat_extracted".into();
    }
    zip.parent().unwrap_or(Path::new(".")).join(name)
}

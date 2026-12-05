use std::collections::BTreeMap;
use std::fs;
use std::path::{Path, PathBuf};

use crate::error::CliError;
use crate::source::{Confidence, OutputKind, Probe, Source};

#[derive(Debug)]
pub struct Inspection {
    pub path: PathBuf,
    pub is_dir: bool,
    pub supported: bool,
    pub source: Option<Source>,
    pub confidence: Confidence,
    pub archive: bool,
    pub output_kind: OutputKind,
    pub output_ext: Option<&'static str>,
    pub candidates: Vec<Probe>,
    pub reason: Option<String>,
}

impl Inspection {
    pub fn best_order(&self) -> Vec<Source> {
        let mut ordered: Vec<Source> = Vec::new();
        for probe in &self.candidates {
            if !ordered.contains(&probe.source) {
                ordered.push(probe.source);
            }
        }
        for source in Source::ALL {
            if !ordered.contains(&source) {
                ordered.push(source);
            }
        }
        ordered
    }
}

pub fn inspect(path: &Path) -> Result<Inspection, CliError> {
    let meta = fs::metadata(path).map_err(|err| {
        if err.kind() == std::io::ErrorKind::NotFound {
            CliError::NotFound(format!("input not found: {}", path.display()))
        } else {
            CliError::NotFound(format!("cannot read {}: {err}", path.display()))
        }
    })?;
    let is_dir = meta.is_dir();

    if is_dir {
        let candidates = probe_all(path);
        return Ok(finish(path, is_dir, candidates, false));
    }

    let ext = extension(path);
    let supported = matches!(ext.as_str(), "zip" | "json" | "db" | "sqlite" | "");
    if !supported {
        return Ok(Inspection {
            path: path.to_path_buf(),
            is_dir,
            supported: false,
            source: None,
            confidence: Confidence::Unknown,
            archive: false,
            output_kind: OutputKind::Directory,
            output_ext: None,
            candidates: Vec::new(),
            reason: Some(format!("unsupported extension: .{ext}")),
        });
    }

    let archive = ext == "zip" && chatformat::is_afterchat_zip(path);
    if archive {
        return Ok(Inspection {
            path: path.to_path_buf(),
            is_dir,
            supported: true,
            source: None,
            confidence: Confidence::Definite,
            archive: true,
            output_kind: OutputKind::Directory,
            output_ext: None,
            candidates: Vec::new(),
            reason: Some("AfterChat markdown archive".into()),
        });
    }

    Ok(finish(path, is_dir, probe_all(path), false))
}

fn probe_all(path: &Path) -> Vec<Probe> {
    let mut candidates = Vec::new();
    for source in Source::ALL {
        let probe = source.implementation().probe(path);
        if probe.confidence != Confidence::Unknown {
            candidates.push(Probe::new(source, probe.confidence, probe.reason));
        }
    }
    dedupe(candidates)
}

fn finish(path: &Path, is_dir: bool, candidates: Vec<Probe>, archive: bool) -> Inspection {
    let chosen = pick(&candidates);
    let output_kind = chosen
        .map(|(source, _)| source.implementation().output_kind(path))
        .unwrap_or(OutputKind::Directory);

    Inspection {
        path: path.to_path_buf(),
        is_dir,
        supported: true,
        source: chosen.map(|(source, _)| source),
        confidence: chosen
            .map(|(_, confidence)| confidence)
            .unwrap_or(Confidence::Unknown),
        archive,
        output_kind,
        output_ext: output_kind.ext(),
        candidates,
        reason: if chosen.is_none() {
            Some("no source signature".into())
        } else {
            None
        },
    }
}

fn pick(candidates: &[Probe]) -> Option<(Source, Confidence)> {
    candidates
        .iter()
        .max_by(|a, b| {
            a.confidence
                .cmp(&b.confidence)
                .then_with(|| b.source.cmp(&a.source))
        })
        .map(|probe| (probe.source, probe.confidence))
}

fn dedupe(candidates: Vec<Probe>) -> Vec<Probe> {
    let mut best: BTreeMap<Source, Probe> = BTreeMap::new();
    for probe in candidates {
        best.entry(probe.source)
            .and_modify(|current| {
                if probe.confidence > current.confidence {
                    *current = probe.clone();
                }
            })
            .or_insert(probe);
    }
    let mut out: Vec<Probe> = best.into_values().collect();
    out.sort_by(|a, b| {
        b.confidence
            .cmp(&a.confidence)
            .then_with(|| a.source.cmp(&b.source))
    });
    out
}

fn extension(path: &Path) -> String {
    path.extension()
        .and_then(|ext| ext.to_str())
        .unwrap_or("")
        .to_ascii_lowercase()
}

#[cfg(test)]
mod tests {
    use super::*;

    fn probe(source: Source, confidence: Confidence) -> Probe {
        Probe::new(source, confidence, "test")
    }

    #[test]
    fn dedupe_keeps_highest_confidence() {
        let probes = dedupe(vec![
            probe(Source::Chatgpt, Confidence::Likely),
            probe(Source::Chatgpt, Confidence::Definite),
            probe(Source::Claude, Confidence::Likely),
        ]);
        assert_eq!(probes.len(), 2);
        assert_eq!(probes[0].source, Source::Chatgpt);
        assert_eq!(probes[0].confidence, Confidence::Definite);
        assert_eq!(probes[1].source, Source::Claude);
    }
}

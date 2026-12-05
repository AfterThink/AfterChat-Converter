mod archive;
mod error;
mod inspect;
mod source;

use std::io::IsTerminal;
use std::path::PathBuf;

use afterchat_source::ConvertRequest;
use clap::{Args, Parser, Subcommand};
use serde_json::json;

use crate::error::CliError;
use crate::inspect::Inspection;
use crate::source::{Confidence, OutputKind, Source};

#[derive(Parser, Debug)]
#[command(
    name = "afterchat",
    version = env!("AFTERCHAT_VERSION"),
    about = "Convert AI chat exports into AfterChat Markdown archives"
)]
struct Cli {
    /// Machine-readable output: one JSON object on stdout, logs on stderr
    #[arg(long, global = true)]
    json: bool,

    #[command(subcommand)]
    command: Command,
}

#[derive(Subcommand, Debug)]
enum Command {
    #[command(name = "ai-studio")]
    AiStudio(SourceArgs),
    Cherry(SourceArgs),
    Qwen(SourceArgs),
    Claude(SourceArgs),
    Rikka(SourceArgs),
    Chatgpt(SourceArgs),
    Deepseek(SourceArgs),
    Auto(AutoArgs),
    Inspect(InspectArgs),
    Unpack(UnpackArgs),
    List(ListArgs),
}

#[derive(Args, Debug)]
struct SourceArgs {
    #[arg(value_name = "INPUT", required = true, num_args = 1..)]
    input: Vec<PathBuf>,

    /// Output directory, or an explicit file path
    #[arg(short, long, value_name = "PATH")]
    output: Option<PathBuf>,
}

#[derive(Args, Debug)]
struct AutoArgs {
    #[arg(value_name = "INPUT")]
    input: PathBuf,

    #[arg(short, long, value_name = "PATH")]
    output: Option<PathBuf>,
}

#[derive(Args, Debug)]
struct InspectArgs {
    #[arg(value_name = "INPUT")]
    input: PathBuf,
}

#[derive(Args, Debug)]
struct UnpackArgs {
    #[arg(value_name = "ZIP")]
    input: PathBuf,

    #[arg(short, long, value_name = "DIR")]
    output: Option<PathBuf>,
}

#[derive(Args, Debug)]
struct ListArgs {}

fn main() {
    env_logger::Builder::from_env(env_logger::Env::default().default_filter_or("info")).init();
    let cli = Cli::parse();
    let json = cli.json;
    if let Err(err) = run(cli) {
        if json {
            println!(
                "{}",
                json!({
                    "ok": false,
                    "code": err.code(),
                    "message": err.message(),
                })
            );
        }
        eprintln!("afterchat: {}", err.message());
        std::process::exit(err.exit_code());
    }
}

fn run(cli: Cli) -> Result<(), CliError> {
    let json = cli.json;
    match cli.command {
        Command::AiStudio(args) => run_source(Source::AiStudio, args, json),
        Command::Cherry(args) => run_source(Source::Cherry, args, json),
        Command::Qwen(args) => run_source(Source::Qwen, args, json),
        Command::Claude(args) => run_source(Source::Claude, args, json),
        Command::Rikka(args) => run_source(Source::Rikka, args, json),
        Command::Chatgpt(args) => run_source(Source::Chatgpt, args, json),
        Command::Deepseek(args) => run_source(Source::Deepseek, args, json),
        Command::Auto(args) => run_auto(args, json),
        Command::Inspect(args) => run_inspect(args, json),
        Command::Unpack(args) => run_unpack(args, json),
        Command::List(_) => run_list(json),
    }
}

fn run_source(source: Source, args: SourceArgs, json: bool) -> Result<(), CliError> {
    if source != Source::Qwen && args.input.len() != 1 {
        return Err(CliError::Usage(format!(
            "{} accepts exactly one input",
            source.name()
        )));
    }

    let report = source
        .implementation()
        .convert(&ConvertRequest {
            inputs: args.input,
            output: args.output,
            show_progress: !json && std::io::stdout().is_terminal(),
        })
        .map_err(map_conversion_error)?;

    if json {
        print_convert_json(source, &report);
    } else {
        for output in &report.outputs {
            println!("wrote {}", output.display());
        }
    }
    Ok(())
}

fn run_auto(args: AutoArgs, json: bool) -> Result<(), CliError> {
    let inspection = inspect::inspect(&args.input)?;
    if !inspection.supported {
        return Err(CliError::Unsupported(
            inspection
                .reason
                .clone()
                .unwrap_or_else(|| "unsupported input".into()),
        ));
    }

    if inspection.archive {
        let result = archive::unpack(&args.input, args.output.as_deref())?;
        print_unpack(json, &result);
        return Ok(());
    }

    let mut order = inspection.best_order();
    if inspection.confidence == Confidence::Definite
        && let Some(source) = inspection.source
    {
        order = vec![source];
    }

    let mut failures = Vec::new();
    let mut parse_failure = false;
    for source in order {
        let result = source.implementation().convert(&ConvertRequest {
            inputs: vec![args.input.clone()],
            output: args.output.clone(),
            show_progress: false,
        });
        match result {
            Ok(report) => {
                if json {
                    print_convert_json(source, &report);
                } else {
                    for output in &report.outputs {
                        println!("wrote {}", output.display());
                    }
                }
                return Ok(());
            }
            Err(err) => {
                let failure = map_conversion_error(err);
                if matches!(failure, CliError::ParseFailed(_)) {
                    parse_failure = true;
                }
                failures.push(format!("[{}] {}", source.name(), failure.message()));
            }
        }
    }

    let message = format!("all converters failed:\n{}", failures.join("\n"));
    if parse_failure {
        Err(CliError::ParseFailed(message))
    } else {
        Err(CliError::ConversionFailed(message))
    }
}

fn run_inspect(args: InspectArgs, json: bool) -> Result<(), CliError> {
    let inspection = inspect::inspect(&args.input)?;
    if json {
        println!("{}", inspect_json(&inspection));
    } else {
        print_inspect_human(&inspection);
    }
    Ok(())
}

fn run_unpack(args: UnpackArgs, json: bool) -> Result<(), CliError> {
    let result = archive::unpack(&args.input, args.output.as_deref())?;
    print_unpack(json, &result);
    Ok(())
}

fn run_list(json: bool) -> Result<(), CliError> {
    if json {
        let sources: Vec<_> = Source::ALL
            .iter()
            .map(|source| json!({ "name": source.name() }))
            .collect();
        println!("{}", json!({ "ok": true, "sources": sources }));
    } else {
        for source in Source::ALL {
            println!("{}", source.name());
        }
    }
    Ok(())
}

fn print_convert_json(source: Source, report: &afterchat_source::ConvertReport) {
    let outputs: Vec<String> = report
        .outputs
        .iter()
        .map(|path| path.display().to_string())
        .collect();
    println!(
        "{}",
        json!({
            "ok": true,
            "source": source.name(),
            "outputs": outputs,
            "conversations": report.conversations,
            "failed": report.failed,
            "warnings": report.warnings,
        })
    );
}

fn print_unpack(json: bool, result: &archive::UnpackResult) {
    if json {
        println!(
            "{}",
            json!({
                "ok": true,
                "source": "afterchat",
                "outputs": [result.output.display().to_string()],
                "files": result.files,
            })
        );
    } else {
        println!(
            "unpacked {} files to {}",
            result.files,
            result.output.display()
        );
    }
}

fn inspect_json(inspection: &Inspection) -> serde_json::Value {
    let candidates: Vec<_> = inspection
        .candidates
        .iter()
        .map(|probe| {
            json!({
                "source": probe.source.name(),
                "confidence": probe.confidence.as_str(),
                "reason": probe.reason,
            })
        })
        .collect();

    json!({
        "ok": true,
        "path": inspection.path.display().to_string(),
        "kind": if inspection.is_dir { "dir" } else { "file" },
        "supported": inspection.supported,
        "source": inspection.source.map(|source| source.name()),
        "confidence": inspection.confidence.as_str(),
        "archive": inspection.archive,
        "outputKind": inspection.output_kind.as_str(),
        "outputExt": inspection.output_ext,
        "candidates": candidates,
        "reason": inspection.reason,
    })
}

fn print_inspect_human(inspection: &Inspection) {
    println!("path: {}", inspection.path.display());
    println!("kind: {}", if inspection.is_dir { "dir" } else { "file" });
    println!(
        "supported: {}{}",
        if inspection.supported { "yes" } else { "no" },
        inspection
            .reason
            .as_deref()
            .map(|reason| format!(" ({reason})"))
            .unwrap_or_default()
    );
    println!(
        "source: {}",
        inspection
            .source
            .map(|source| format!("{} ({})", source.name(), inspection.confidence.as_str()))
            .unwrap_or_else(|| "unknown".into())
    );
    println!(
        "output: {}",
        match inspection.output_kind {
            OutputKind::File { ext } => ext,
            OutputKind::Directory => "directory",
        }
    );
    for probe in &inspection.candidates {
        println!(
            "  candidate: {} ({}) — {}",
            probe.source.name(),
            probe.confidence.as_str(),
            probe.reason
        );
    }
}

fn map_conversion_error(err: anyhow::Error) -> CliError {
    let message = format!("{err:#}");
    let lower = message.to_ascii_lowercase();

    if lower.contains("not found")
        || lower.contains("does not exist")
        || message.contains("找不到文件")
    {
        return CliError::NotFound(message);
    }

    if lower.contains("failed to parse")
        || lower.contains("no exportable")
        || lower.contains("no matching")
        || lower.contains("not a ")
        || lower.contains("no chatgpt")
        || lower.contains("no claude")
        || lower.contains("no deepseek")
        || lower.contains("no qwen")
        || message.contains("格式")
        || message.contains("解析")
        || message.contains("未找到")
    {
        return CliError::ParseFailed(message);
    }

    CliError::ConversionFailed(message)
}

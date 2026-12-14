use crate::engine::program::LoadError;
use clap::Parser;
use std::{path::PathBuf, process::ExitCode};

mod engine;

#[derive(Parser)]
#[command(version, about = "Plantroom Controller")]
struct Args {
    /// Path to the program directory with yaml files.
    #[arg(long, default_value = "./program")]
    program: PathBuf,

    /// Path to the UI directory with the compiled HTML, JS and CSS files.
    #[arg(long)]
    ui: Option<PathBuf>,
}

fn main() -> ExitCode {
    match run() {
        Ok(()) => ExitCode::SUCCESS,
        Err(err) => {
            eprintln!("{err}");
            ExitCode::FAILURE
        }
    }
}

fn run() -> Result<(), String> {
    let args = Args::parse();
    let program_path = std::path::absolute(&args.program).map_err(|err| {
        format!(
            "Cannot resolve program directory '{}': {}",
            args.program.display(),
            err
        )
    })?;

    let program = engine::program::load_dir(&program_path).map_err(|err| match err {
        LoadError::NotFound => format!(
            "The program directory doesn't exist: {}",
            program_path.display()
        ),
        LoadError::ParserError(path, err) => format!(
            "Parser error: {}\n  at {}:line {}",
            err.msg,
            path.display(),
            err.line
        ),
        LoadError::Unknown(err) => {
            format!("Unknown error during parsing: {:?}", err)
        }
    })?;

    dbg!(program);
    Ok(())
}

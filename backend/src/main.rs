use crate::engine::program::LoadError;
use clap::{Command, arg, value_parser};
use std::{path::PathBuf, process::ExitCode};

mod engine;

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
    let matches = Command::new("Plantroom Controller")
        .version(env!("CARGO_PKG_VERSION"))
        .arg(
            arg!(--program <DIR> "Path to the program directory with yaml files.")
                .value_parser(value_parser!(PathBuf))
                .default_value("./program"),
        )
        .arg(
            arg!(--ui <DIR> "Path to the UI directory with the compiled HTML, JS and CSS files.")
                .value_parser(value_parser!(PathBuf)),
        )
        .get_matches();

    let program = matches
        .get_one::<PathBuf>("program")
        .ok_or("Program argument missing.")?;

    let program_path = std::path::absolute(&program).map_err(|err| {
        format!(
            "Cannot resolve program directory '{}': {}",
            program.display(),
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

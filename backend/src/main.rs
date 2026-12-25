use crate::api::UiReader;
use crate::engine::{builder, program::LoadError, runner::Runner};
use clap::{Command, arg, value_parser};
use log::{error, info};
use std::{path::PathBuf, process::ExitCode};
use tokio::net::TcpListener;

mod api;
mod driver;
mod engine;
mod logging;

#[tokio::main(flavor = "current_thread")]
async fn main() -> ExitCode {
    match run().await {
        Ok(()) => ExitCode::SUCCESS,
        Err(err) => {
            error!("{err}");
            ExitCode::FAILURE
        }
    }
}

async fn run() -> Result<(), String> {
    let matches = Command::new("Plantroom Controller")
        .version(env!("CARGO_PKG_VERSION"))
        .arg(
            arg!(--program <DIR> "Path to the program directory with yaml files.")
                .value_parser(value_parser!(PathBuf))
                .default_value("./program"),
        )
        .arg(
            arg!(--ui <DIR> "Path to the UI directory. Release builds use the embedded UI by default.")
                .value_parser(value_parser!(PathBuf))
                .required(false),
        )
        .arg(arg!(--addr <ADDR> "HTTP listen address.").default_value("127.0.0.1:5000"))
        .arg(arg!(-v --verbose ... "Show debug logs or trace logs when used twice."))
        .get_matches();

    logging::init(matches.get_count("verbose"));

    let program = matches
        .get_one::<PathBuf>("program")
        .ok_or("Program argument missing.")?;
    let ui = match matches.get_one::<PathBuf>("ui") {
        Some(dir) => UiReader::Directory(dir.clone()),
        None => UiReader::Embedded,
    };
    let addr = matches
        .get_one::<String>("addr")
        .ok_or("Address argument missing.")?;

    let program_path = std::path::absolute(program).map_err(|err| {
        format!(
            "Cannot resolve program directory '{}': {}",
            program.display(),
            err
        )
    })?;

    let modules = engine::program::load_dir(&program_path).map_err(|err| match err {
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

    let runtime =
        builder::build(&modules).map_err(|err| format!("Failed to build the program: {err}"))?;
    info!(
        "Loaded {} program files from {}",
        modules.len(),
        program_path.display()
    );

    let listener = TcpListener::bind(addr)
        .await
        .map_err(|err| format!("Cannot listen on {addr}: {err}"))?;
    info!("Serving on http://{addr}");

    let (runner, handle) = Runner::new(runtime);
    driver::mqtt::start(&handle);
    tokio::select! {
        () = runner.run() => Err("The runner stopped.".to_owned()),
        result = axum::serve(listener, api::router(handle, ui)) => {
            result.map_err(|err| format!("The HTTP server stopped: {err}"))
        }
    }
}

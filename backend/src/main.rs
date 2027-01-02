use crate::api::UiReader;
use crate::engine::{builder, program::parse_program, runner::Runner};
use crate::store::ProgramStorage;
use clap::{Command, arg, value_parser};
use log::{error, info};
use std::{path::PathBuf, process::ExitCode};
use tokio::net::TcpListener;

mod api;
mod driver;
mod engine;
mod logging;
mod store;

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
            arg!(--data <DIR> "Path to the data directory.")
                .value_parser(value_parser!(PathBuf))
                .default_value("./data"),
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

    let data = matches
        .get_one::<PathBuf>("data")
        .ok_or("Data argument missing.")?;
    let ui = match matches.get_one::<PathBuf>("ui") {
        Some(dir) => UiReader::Directory(dir.clone()),
        None => UiReader::Embedded,
    };
    let addr = matches
        .get_one::<String>("addr")
        .ok_or("Address argument missing.")?;

    let data_path = std::path::absolute(data).map_err(|err| {
        format!(
            "Cannot resolve data directory '{}': {}",
            data.display(),
            err
        )
    })?;

    let storage = ProgramStorage::new(&data_path);
    let program = storage.load().map_err(|err| {
        format!(
            "Cannot load the program from {}: {err}",
            data_path.display()
        )
    })?;
    let modules = parse_program(&program.modules)
        .map_err(|err| format!("Failed to parse the program: {err}"))?;

    let runtime =
        builder::build(&modules).map_err(|err| format!("Failed to build the program: {err}"))?;
    info!(
        "Loaded {} modules from {}",
        modules.len(),
        data_path.display()
    );

    let listener = TcpListener::bind(addr)
        .await
        .map_err(|err| format!("Cannot listen on {addr}: {err}"))?;
    info!("Serving on http://{addr}");

    let (runner, handle) = Runner::new(runtime);
    tokio::spawn(driver::mqtt::run(handle.clone()));
    tokio::select! {
        () = runner.run() => Err("The runner stopped.".to_owned()),
        result = axum::serve(listener, api::router(handle, storage, ui)) => {
            result.map_err(|err| format!("The HTTP server stopped: {err}"))
        }
    }
}

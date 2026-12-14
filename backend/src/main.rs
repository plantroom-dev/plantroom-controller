use std::{path::Path, process::ExitCode};

mod engine;

fn main() -> ExitCode {
    let args: Vec<String> = std::env::args().collect();
    let path = if args.len() >= 4 {
        &args[4]
    } else {
        "../local/program"
    };

    let program = engine::program::load_dir(Path::new(path));
    match program {
        Ok(program) => {
            dbg!(program);
            ExitCode::SUCCESS
        }
        Err(err) => {
            dbg!(err);
            ExitCode::FAILURE
        }
    }
}

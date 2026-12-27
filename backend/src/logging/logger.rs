use log::{Level, Log, Metadata, Record};

use super::*;

const CRATE: &str = env!("CARGO_CRATE_NAME");

pub struct Logger {
    writer: Writer,
}

impl Logger {
    pub fn new(writer: Writer) -> Logger {
        Logger { writer }
    }
}

impl Log for Logger {
    fn enabled(&self, metadata: &Metadata) -> bool {
        // Trace-level is incredibly noisy in Tungstenite so we limit normal logging to our own application.
        // I'm not even sure yet if logging errors from other crates makes any sense, since they return the errors
        // anyways. Heck, I'm not even sure if three's any value in using the Log crate here, it feels like we're just
        // reusing their warn! and info! macros and that's it. But it could be useful, not sure yet. We'll revisit if
        // this becomes problematic.
        let is_own = metadata.target().split("::").next() == Some(CRATE);
        metadata.level() <= log::max_level() && (is_own || metadata.level() <= Level::Warn)
    }

    fn log(&self, record: &Record) {
        if self.enabled(record.metadata()) {
            let module = module_name(record.target());
            self.writer.write(record.level(), module, record.args());
        }
    }

    fn flush(&self) {}
}

fn module_name(target: &str) -> &str {
    match target.split_once("::") {
        Some((CRATE, path)) => path,
        None if target == CRATE => "main",
        _ => target,
    }
}

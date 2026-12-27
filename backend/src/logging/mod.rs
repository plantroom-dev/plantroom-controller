mod local_time;
mod logger;
mod writer;

use local_time::*;
use logger::*;
use writer::*;

use log::LevelFilter;

pub fn init(verbosity: u8) {
    let logger = Box::leak(Box::new(Logger::new(Writer::detect())));
    if log::set_logger(logger).is_ok() {
        log::set_max_level(match verbosity {
            0 => LevelFilter::Info,
            1 => LevelFilter::Debug,
            _ => LevelFilter::Trace,
        });
    }
}

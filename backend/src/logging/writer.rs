//! We're covering the following use-cases in this order of priority:
//! - If terminal is attached, then the user is either a developer or they are evaluating the software. We can use
//!   pretty formatting.
//! - The controller is running as a systemd service. We use journald format.
//! - The standard output is redirected to /dev/null. The controller is most likely running through `start-stop-daemon`
//!   so we send logs to /dev/log in syslogd format. This is how Plantroom OS runs the controller.
//! - Nothing is true from above, most likely the controller is running in a container. We simple log to stdout without
//!   colors.

use std::fmt::Arguments;
use std::io::{IsTerminal, Write, stdout};

#[cfg(unix)]
use std::{
    fs::File,
    os::fd::AsFd,
    os::unix::{fs::MetadataExt, net::UnixDatagram},
};

use log::Level;

use super::*;

#[cfg(unix)]
const SYSLOG_PATH: &str = "/dev/log";
#[cfg(unix)]
const SYSLOG_FACILITY_DAEMON: u8 = 3 << 3;

pub enum Writer {
    Terminal,
    Plain,
    #[cfg(unix)]
    Journald,
    #[cfg(unix)]
    Syslog(UnixDatagram),
}

impl Writer {
    pub fn detect() -> Writer {
        if stdout().is_terminal() {
            return Writer::Terminal;
        }

        #[cfg(unix)]
        if let Some(writer) = detect_daemon() {
            return writer;
        }

        Writer::Plain
    }

    pub fn write(&self, level: Level, module: &str, message: &Arguments) {
        match self {
            Writer::Terminal => {
                let time = LocalTime::now();
                let color = color(level);
                let _ = writeln!(
                    stdout().lock(),
                    "\x1b[2m{time}\x1b[0m \x1b[{color}m{level:5}\x1b[0m \x1b[2m[{module}]\x1b[0m {message}"
                );
            }
            Writer::Plain => {
                let time = LocalTime::now();
                let _ = writeln!(stdout().lock(), "{time} {level:5} [{module}] {message}");
            }
            #[cfg(unix)]
            Writer::Journald => {
                let priority = priority(level);
                let mut stdout = stdout().lock();
                for line in message.to_string().lines() {
                    let _ = writeln!(stdout, "<{priority}>[{module}] {line}");
                }
            }
            #[cfg(unix)]
            Writer::Syslog(socket) => {
                let priority = SYSLOG_FACILITY_DAEMON | priority(level);
                let time = LocalTime::now();
                for line in message.to_string().lines() {
                    let packet = format!(
                        "<{priority}>{} {:2} {:02}:{:02}:{:02} {}[{}]: [{module}] {line}",
                        time.month_name(),
                        time.day,
                        time.hour,
                        time.minute,
                        time.second,
                        env!("CARGO_PKG_NAME"),
                        std::process::id()
                    );
                    let _ = socket.send_to(packet.as_bytes(), SYSLOG_PATH);
                }
            }
        }
    }
}

#[cfg(unix)]
fn detect_daemon() -> Option<Writer> {
    let stdout = File::from(stdout().as_fd().try_clone_to_owned().ok()?);
    let stdout = stdout.metadata().ok()?;

    let journal = std::env::var("JOURNAL_STREAM").unwrap_or_default();
    if journal == format!("{}:{}", stdout.dev(), stdout.ino()) {
        return Some(Writer::Journald);
    }

    if stdout.rdev() != std::fs::metadata("/dev/null").ok()?.rdev() {
        return None;
    }

    let socket = UnixDatagram::unbound().ok()?;
    socket.set_nonblocking(true).ok()?;
    Some(Writer::Syslog(socket))
}

fn color(level: Level) -> u8 {
    match level {
        Level::Error => 31,
        Level::Warn => 33,
        Level::Info => 32,
        Level::Debug => 34,
        Level::Trace => 35,
    }
}

#[cfg(unix)]
fn priority(level: Level) -> u8 {
    match level {
        Level::Error => 3,
        Level::Warn => 4,
        Level::Info => 6,
        Level::Debug | Level::Trace => 7,
    }
}

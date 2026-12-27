mod connection;
mod load;

use connection::*;
use load::*;

use crate::engine::runner::RunnerHandle;

pub fn start(runner: &RunnerHandle) {
    for connection in runner.read(|runtime| load(runtime, runner)) {
        tokio::spawn(connection.run());
    }
}

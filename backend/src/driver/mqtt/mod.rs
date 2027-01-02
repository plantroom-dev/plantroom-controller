mod connection;
mod load;

use connection::*;
use load::*;
use tokio::task::JoinSet;

use crate::engine::runner::RunnerHandle;

pub async fn run(runner: RunnerHandle) {
    let mut replaced = runner.watch_replaced();
    loop {
        let mut tasks = JoinSet::new();
        for connection in runner.read(|runtime| load(runtime, &runner)) {
            tasks.spawn(connection.run());
        }

        if replaced.changed().await.is_err() {
            return;
        }

        tasks.shutdown().await;
    }
}

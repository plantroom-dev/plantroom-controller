use std::collections::HashMap;
use std::sync::Arc;
use std::time::Duration;

use axum::body::Bytes;
use axum::extract::State;
use axum::extract::ws::{Message, WebSocket, WebSocketUpgrade};
use axum::response::Response;
use serde::Serialize;
use tokio::sync::broadcast::Receiver;
use tokio::time::{Instant, interval_at, timeout, timeout_at};

use super::state::{ComponentInfo, component_infos};
use crate::engine::model::Value;
use crate::engine::runner::RunnerHandle;

const WRITE_TIMEOUT: Duration = Duration::from_secs(10);
const PONG_TIMEOUT: Duration = Duration::from_secs(60);
const PING_INTERVAL: Duration = Duration::from_secs(30);

#[derive(Serialize)]
#[serde(tag = "type", rename_all = "lowercase")]
enum Event<'a> {
    Snapshot { snapshot: Vec<ComponentInfo<'a>> },
    Update { changes: &'a HashMap<String, Value> },
}

impl Event<'_> {
    fn to_message(&self) -> Message {
        let json = serde_json::to_string(self).expect("events are always serializable");
        Message::Text(json.into())
    }
}

pub async fn get_events(State(runner): State<RunnerHandle>, upgrade: WebSocketUpgrade) -> Response {
    upgrade.on_upgrade(async move |socket| {
        let (snapshot, changes) = runner.subscribe(|runtime| {
            Event::Snapshot {
                snapshot: component_infos(runtime),
            }
            .to_message()
        });
        stream(socket, snapshot, changes).await;
    })
}

async fn stream(
    mut socket: WebSocket,
    snapshot: Message,
    mut changes: Receiver<Arc<HashMap<String, Value>>>,
) {
    if !send(&mut socket, snapshot).await {
        return;
    }

    let mut ping = interval_at(Instant::now() + PING_INTERVAL, PING_INTERVAL);
    let mut deadline = Instant::now() + PONG_TIMEOUT;
    loop {
        let message = tokio::select! {
            // The reader only exists to notice a disconnect and to keep the connection alive.
            received = timeout_at(deadline, socket.recv()) => match received {
                Ok(Some(Ok(message))) => {
                    if matches!(message, Message::Pong(_)) {
                        deadline = Instant::now() + PONG_TIMEOUT;
                    }
                    continue;
                }
                _ => return,
            },
            _ = ping.tick() => Message::Ping(Bytes::new()),
            changes = changes.recv() => match changes {
                Ok(changes) => Event::Update { changes: &changes }.to_message(),
                // The client fell behind; reconnecting gives it a fresh snapshot.
                Err(_) => return,
            },
        };

        if !send(&mut socket, message).await {
            return;
        }
    }
}

async fn send(socket: &mut WebSocket, message: Message) -> bool {
    matches!(
        timeout(WRITE_TIMEOUT, socket.send(message)).await,
        Ok(Ok(()))
    )
}

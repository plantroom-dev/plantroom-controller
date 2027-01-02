mod common;
mod dashboard;
mod events;
mod program;
mod state;
mod ui;

use axum::Router;
use axum::extract::FromRef;
use axum::http::StatusCode;
use axum::routing::{get, post};

use crate::engine::runner::RunnerHandle;
use crate::store::ProgramStorage;
use common::error;
pub use ui::UiReader;

#[derive(Clone, FromRef)]
struct AppState {
    runner: RunnerHandle,
    storage: ProgramStorage,
}

pub fn router(runner: RunnerHandle, storage: ProgramStorage, ui_reader: UiReader) -> Router {
    let api = Router::new()
        .route(
            "/program",
            get(program::get_program).put(program::put_program),
        )
        .route("/state", get(state::get_state))
        .route("/events", get(events::get_events))
        .route("/dashboard", get(dashboard::get_dashboard))
        .route(
            "/dashboard/buttons/{id}/press",
            post(dashboard::press_button),
        )
        .route(
            "/dashboard/toggles/{id}/update",
            post(dashboard::update_toggle),
        )
        .fallback(async || error(StatusCode::NOT_FOUND, "not found"))
        .with_state(AppState { runner, storage });

    let ui = get(ui::get_ui).with_state(ui_reader);

    Router::new().nest("/api", api).fallback_service(ui)
}

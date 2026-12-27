mod common;
mod dashboard;
mod events;
mod state;
mod ui;

use axum::Router;
use axum::http::StatusCode;
use axum::routing::{get, post};

use crate::engine::runner::RunnerHandle;
use common::error;
pub use ui::UiReader;

pub fn router(runner: RunnerHandle, ui_reader: UiReader) -> Router {
    let api = Router::new()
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
        .with_state(runner);

    let ui = get(ui::get_ui).with_state(ui_reader);

    Router::new().nest("/api", api).fallback_service(ui)
}

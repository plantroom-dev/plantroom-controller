use std::collections::HashMap;

use axum::Json;
use axum::extract::{Path, Query, State};
use axum::http::StatusCode;
use axum::response::{IntoResponse, Response};
use serde::{Deserialize, Serialize};

use super::common::error;
use crate::engine::model::{Component, Property, Value};
use crate::engine::runner::{RunnerHandle, SubmitError};

#[derive(Serialize)]
struct Dashboard<'a> {
    buttons: Vec<Button<'a>>,
    toggles: Vec<Toggle<'a>>,
}

#[derive(Serialize)]
struct Button<'a> {
    id: &'a str,
    label: &'a str,
}

#[derive(Serialize)]
struct Toggle<'a> {
    id: &'a str,
    label: &'a str,
    state: bool,
}

#[derive(Deserialize)]
pub struct UpdateToggleQuery {
    state: bool,
}

pub async fn get_dashboard(State(runner): State<RunnerHandle>) -> Response {
    runner.read(|runtime| {
        let mut buttons = Vec::new();
        let mut toggles = Vec::new();
        for (component, properties) in runtime.components() {
            let id = component.id();
            let label = label(component, properties);
            match component.component_type().name {
                "Button" => buttons.push(Button { id, label }),
                "Toggle" => toggles.push(Toggle {
                    id,
                    label,
                    state: toggle_state(properties),
                }),
                _ => {}
            }
        }

        Json(Dashboard { buttons, toggles }).into_response()
    })
}

pub async fn press_button(State(runner): State<RunnerHandle>, Path(id): Path<String>) -> Response {
    match component_type(&runner, &id) {
        None => error(StatusCode::NOT_FOUND, "unknown component"),
        Some("Button") => submit(&runner, format!("{id}.Pressed"), Value::Bool(true)).await,
        Some(_) => error(StatusCode::BAD_REQUEST, "component is not a button"),
    }
}

pub async fn update_toggle(
    State(runner): State<RunnerHandle>,
    Path(id): Path<String>,
    Query(query): Query<UpdateToggleQuery>,
) -> Response {
    match component_type(&runner, &id) {
        None => error(StatusCode::NOT_FOUND, "unknown component"),
        Some("Toggle") => submit(&runner, format!("{id}.Output"), Value::Bool(query.state)).await,
        Some(_) => error(StatusCode::BAD_REQUEST, "component is not a toggle"),
    }
}

async fn submit(runner: &RunnerHandle, path: String, value: Value) -> Response {
    match runner.submit(HashMap::from([(path, value)])).await {
        Ok(()) => StatusCode::NO_CONTENT.into_response(),
        Err(SubmitError::UnknownPath(_)) => error(StatusCode::NOT_FOUND, "unknown property"),
        Err(SubmitError::Stopped) => error(StatusCode::SERVICE_UNAVAILABLE, "runner stopped"),
    }
}

fn component_type(runner: &RunnerHandle, id: &str) -> Option<&'static str> {
    runner.read(|runtime| {
        runtime
            .components()
            .find(|(component, _)| component.id() == id)
            .map(|(component, _)| component.component_type().name)
    })
}

fn label<'a>(component: &'a Component, properties: &'a [Property]) -> &'a str {
    properties
        .iter()
        .find(|property| property.schema().name == "Label")
        .map(Property::string)
        .filter(|label| !label.is_empty())
        .unwrap_or(component.id())
}

fn toggle_state(properties: &[Property]) -> bool {
    properties
        .iter()
        .find(|property| property.schema().name == "Output")
        .is_some_and(Property::bool)
}

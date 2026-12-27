use axum::Json;
use axum::extract::State;
use axum::response::{IntoResponse, Response};
use serde::Serialize;

use crate::engine::model::{PropertyKind, PropertyType, Value};
use crate::engine::runner::RunnerHandle;
use crate::engine::runtime::Runtime;

#[derive(Serialize)]
struct StateResponse<'a> {
    components: Vec<ComponentInfo<'a>>,
}

#[derive(Serialize)]
pub struct ComponentInfo<'a> {
    name: &'a str,
    r#type: &'a str,
    description: &'a str,
    properties: Vec<PropertyInfo<'a>>,
}

#[derive(Serialize)]
struct PropertyInfo<'a> {
    path: String,
    name: &'a str,
    kind: &'a str,
    r#type: &'a str,
    value: &'a Value,
}

pub async fn get_state(State(runner): State<RunnerHandle>) -> Response {
    runner.read(|runtime| {
        Json(StateResponse {
            components: component_infos(runtime),
        })
        .into_response()
    })
}

pub fn component_infos(runtime: &Runtime) -> Vec<ComponentInfo<'_>> {
    runtime
        .components()
        .map(|(component, properties)| ComponentInfo {
            name: component.id(),
            r#type: component.component_type().name,
            description: component.component_type().description,
            properties: properties
                .iter()
                .map(|property| {
                    let schema = property.schema();
                    PropertyInfo {
                        path: format!("{}.{}", component.id(), schema.name),
                        name: schema.name,
                        kind: kind_name(schema.kind),
                        r#type: type_name(schema.data_type),
                        value: property.get(),
                    }
                })
                .collect(),
        })
        .collect()
}

fn kind_name(kind: PropertyKind) -> &'static str {
    match kind {
        PropertyKind::Input => "input",
        PropertyKind::Output => "output",
        PropertyKind::Config => "config",
        PropertyKind::State => "state",
    }
}

fn type_name(data_type: PropertyType) -> &'static str {
    match data_type {
        PropertyType::Any => "any",
        PropertyType::Bool => "bool",
        PropertyType::Int => "int",
        PropertyType::Real => "real",
        PropertyType::String => "string",
    }
}

use std::collections::BTreeMap;

use axum::Json;
use axum::extract::State;
use axum::http::StatusCode;
use axum::response::{IntoResponse, Response};
use log::{error, info};
use serde::{Deserialize, Serialize};

use super::common;
use crate::engine::builder;
use crate::engine::program;
use crate::engine::runner::RunnerHandle;
use crate::store::{Program, ProgramStorage};

#[derive(Serialize, Deserialize)]
pub struct ProgramDocument {
    modules: BTreeMap<String, String>,
}

pub async fn get_program(State(storage): State<ProgramStorage>) -> Response {
    match storage.load() {
        Ok(program) => Json(ProgramDocument {
            modules: program.modules,
        })
        .into_response(),
        Err(err) => {
            error!("Cannot load the program: {err}");
            common::error(StatusCode::INTERNAL_SERVER_ERROR, "cannot load the program")
        }
    }
}

pub async fn put_program(
    State(runner): State<RunnerHandle>,
    State(storage): State<ProgramStorage>,
    Json(document): Json<ProgramDocument>,
) -> Response {
    let modules = match program::parse_program(&document.modules) {
        Ok(modules) => modules,
        Err(err) => return common::error(StatusCode::BAD_REQUEST, &err.to_string()),
    };

    let runtime = match builder::build(&modules) {
        Ok(runtime) => runtime,
        Err(err) => return common::error(StatusCode::BAD_REQUEST, &err.to_string()),
    };

    let program = Program {
        modules: document.modules,
    };
    if let Err(err) = storage.save(&program) {
        error!("Cannot save the program: {err}");
        return common::error(StatusCode::INTERNAL_SERVER_ERROR, "cannot save the program");
    }

    info!("Program replaced ({} modules)", modules.len());
    runner.replace(runtime);
    StatusCode::NO_CONTENT.into_response()
}

use std::fs;
use std::path::{Component, Path, PathBuf};

use axum::extract::State;
use axum::http::{
    StatusCode, Uri,
    header::{CACHE_CONTROL, CONTENT_TYPE},
};
use axum::response::{IntoResponse, Response};
use tokio::task::spawn_blocking;

struct UiFile {
    content_type: &'static str,
    cache_control: &'static str,
    content: Vec<u8>,
}

pub async fn get_ui(State(ui_dir): State<PathBuf>, uri: Uri) -> Response {
    // Reading files on the main thread would delay the runner.
    match spawn_blocking(move || read(&ui_dir, uri.path())).await {
        Ok(Some(file)) => (
            [
                (CONTENT_TYPE, file.content_type),
                (CACHE_CONTROL, file.cache_control),
            ],
            file.content,
        )
            .into_response(),
        _ => StatusCode::NOT_FOUND.into_response(),
    }
}

fn read(ui_dir: &Path, path: &str) -> Option<UiFile> {
    let relative = Path::new(path.trim_start_matches('/'));
    if !relative
        .components()
        .all(|component| matches!(component, Component::Normal(_)))
    {
        return None;
    }

    let mut file = ui_dir.join(relative);
    let mut cache_control = "no-cache";
    if !file.is_file() {
        file = ui_dir.join("index.html");
    } else if relative.starts_with("assets") {
        // Vite puts a content hash in the name of these files, so they never change.
        cache_control = "public, max-age=31536000, immutable";
    }

    Some(UiFile {
        content_type: content_type(&file),
        cache_control,
        content: fs::read(&file).ok()?,
    })
}

fn content_type(file: &Path) -> &'static str {
    match file.extension().and_then(|extension| extension.to_str()) {
        Some("html") => "text/html; charset=utf-8",
        Some("js") => "text/javascript; charset=utf-8",
        Some("css") => "text/css; charset=utf-8",
        Some("json") => "application/json",
        Some("svg") => "image/svg+xml",
        Some("png") => "image/png",
        Some("ico") => "image/x-icon",
        Some("woff2") => "font/woff2",
        _ => "application/octet-stream",
    }
}

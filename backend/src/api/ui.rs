use std::borrow::Cow;
use std::fs;
use std::path::{Component, Path, PathBuf};

use axum::extract::State;
use axum::http::{
    StatusCode, Uri,
    header::{CACHE_CONTROL, CONTENT_TYPE},
};
use axum::response::{IntoResponse, Response};
use include_dir::Dir;
use tokio::task::spawn_blocking;

#[cfg(debug_assertions)]
static EMBEDDED: Dir = Dir::new("", &[]);
#[cfg(not(debug_assertions))]
static EMBEDDED: Dir = include_dir::include_dir!("$CARGO_MANIFEST_DIR/../frontend/dist");

#[derive(Clone)]
pub enum UiReader {
    Directory(PathBuf),
    Embedded,
}

impl UiReader {
    pub async fn read(&self, path: &Path) -> Option<Cow<'static, [u8]>> {
        match self {
            Self::Directory(dir) => {
                let file = dir.join(path);
                // Reading files on the main thread would delay the runner.
                let content = spawn_blocking(move || fs::read(file)).await.ok()?.ok()?;
                Some(Cow::Owned(content))
            }
            Self::Embedded => EMBEDDED
                .get_file(path)
                .map(|file| Cow::Borrowed(file.contents())),
        }
    }
}

struct UiFile {
    content_type: &'static str,
    cache_control: &'static str,
    content: Cow<'static, [u8]>,
}

pub async fn get_ui(State(reader): State<UiReader>, uri: Uri) -> Response {
    let file = match read(&reader, uri.path()).await {
        None if is_page(uri.path()) => read(&reader, "/").await,
        file => file,
    };
    match file {
        Some(file) => (
            [
                (CONTENT_TYPE, file.content_type),
                (CACHE_CONTROL, file.cache_control),
            ],
            file.content,
        )
            .into_response(),
        None => StatusCode::NOT_FOUND.into_response(),
    }
}

fn is_page(path: &str) -> bool {
    Path::new(path).extension().is_none()
}

async fn read(reader: &UiReader, path: &str) -> Option<UiFile> {
    let relative = match path.trim_start_matches('/') {
        "" => Path::new("index.html"),
        path => Path::new(path),
    };
    if !relative
        .components()
        .all(|component| matches!(component, Component::Normal(_)))
    {
        return None;
    }

    let cache_control = if relative.starts_with("assets") {
        // Vite puts a content hash in the name of these files, so they never change.
        "public, max-age=31536000, immutable"
    } else {
        "no-cache"
    };

    Some(UiFile {
        content_type: content_type(relative),
        cache_control,
        content: reader.read(relative).await?,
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

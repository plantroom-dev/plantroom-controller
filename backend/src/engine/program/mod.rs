mod error;
mod model;
mod parser;

pub use error::{LoadError, ParserError};
pub use model::{Component, Data, Module, Template, Value};
pub use parser::load_dir;

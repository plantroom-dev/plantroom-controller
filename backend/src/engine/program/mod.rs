mod error;
mod model;
mod parser;

pub use error::{LoadError, ParserError};
pub use model::{Module, Template, Component, Value, Data};
pub use parser::load_dir;

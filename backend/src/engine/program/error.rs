#![allow(dead_code)]

use std::{error::Error, io, path::PathBuf};

use saphyr::MarkedYaml;

#[derive(Debug)]
pub struct ParserError {
    pub line: usize,
    pub col: usize,
    pub msg: String,
}

impl ParserError {
    pub fn new(yaml: &MarkedYaml, msg: &str) -> ParserError {
        ParserError {
            line: yaml.span.start.line(),
            col: yaml.span.start.col() + 1,
            msg: msg.to_owned(),
        }
    }
}

#[derive(Debug)]
pub enum LoadError {
    NotFound,
    ParserError(PathBuf, ParserError),
    Unknown(Box<dyn Error>),
}

impl From<io::Error> for LoadError {
    fn from(value: io::Error) -> Self {
        LoadError::Unknown(Box::new(value))
    }
}

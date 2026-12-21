#![allow(dead_code)]

use crate::engine::model::*;

pub struct Expression {
    source: String,
    dependencies: Vec<String>,
}

impl Expression {
    pub fn new(source: &str) -> Expression {
        Expression {
            source: source.to_owned(),
            dependencies: Vec::new(),
        }
    }

    pub fn source(&self) -> &str {
        &self.source
    }

    pub fn dependencies(&self) -> &[String] {
        &self.dependencies
    }

    pub fn eval<'a>(&self, _resolve: impl Fn(usize) -> &'a Value) -> Value {
        Value::Null
    }
}

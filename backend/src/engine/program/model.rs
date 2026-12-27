#![allow(dead_code)]

use std::{collections::HashMap, path::PathBuf};

#[derive(Debug)]
pub struct Module {
    pub path: PathBuf,
    pub notes: Option<String>,
    pub templates: Vec<Template>,
    pub components: Vec<Component>,
}

#[derive(Debug)]
pub struct Template {
    pub name: String,
    pub notes: Option<String>,
    pub children: Vec<Component>,
}

#[derive(Debug)]
pub struct Component {
    pub id: String,
    pub r#type: String,
    pub notes: Option<String>,
    pub children: Vec<Component>,
    pub fields: HashMap<String, Value>,
}

#[derive(Debug)]
pub struct Value {
    pub data: Data,
    pub line: usize,
}

#[derive(Debug)]
pub enum Data {
    Null,
    Boolean(bool),
    Integer(i64),
    Float(f64),
    String(String),
    Expression(String),
    Array(Vec<Value>),
    Map(HashMap<String, Value>),
}

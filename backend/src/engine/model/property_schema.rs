use super::*;

#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub enum PropertyType {
    Any,
    Bool,
    Int,
    Real,
    String,
}

#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub enum PropertyKind {
    Input,
    Output,
    Config,
}

pub struct PropertySchema {
    pub kind: PropertyKind,
    pub data_type: PropertyType,
    pub name: &'static str,
    pub description: &'static str,
    pub default: Value,
}

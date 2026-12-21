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
    /// Set by expressions (or by a constant in the program), read by the component.
    Input,
    /// Set by the component or by external input (`Runtime::apply`), readable by expressions.
    Output,
    /// Set once from the program before the runtime starts.
    Config,
    /// Internal component state. Set only by the component, readable by expressions, persisted, never set from the
    /// outside.
    State,
}

pub struct PropertySchema {
    pub kind: PropertyKind,
    pub data_type: PropertyType,
    pub name: &'static str,
    pub description: &'static str,
    pub default: Value,
}

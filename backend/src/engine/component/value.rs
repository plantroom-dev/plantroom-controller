use crate::engine::model::*;

pub static VALUE_TYPE: Type = Type {
    name: "Value",
    description: "A place for a fixed value or a calculation that other expressions can reference.",
    parent: None,
    primary: Some(&VALUE_VALUE),
    properties: &[&VALUE_VALUE],
    initialize: None,
    update: |_, _| i64::MAX,
};

pub static VALUE_VALUE: PropertySchema = PropertySchema {
    name: "Value",
    description: "A fixed value or a calculation that other expressions can reuse.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Any,
    default: Value::Null,
};

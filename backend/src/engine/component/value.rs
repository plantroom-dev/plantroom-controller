use crate::engine::model::*;

pub static VALUE_TYPE: Type = Type {
    name: "Value",
    description: "A place for a fixed value or a calculation that other expressions can reference.",
    parent: None,
    primary: Some(&VALUE_VALUE),
    properties: &[&VALUE_VALUE],
    initialize: None,
    update,
};

pub static VALUE_VALUE: PropertySchema = PropertySchema {
    name: "Value",
    description: "A fixed value or a calculation that other expressions can reuse.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Any,
    default: Value::Null,
};

fn update(_properties: &mut [Property], _now: i64) -> i64 {
    i64::MAX
}

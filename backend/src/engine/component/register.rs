use crate::engine::model::*;

pub static REGISTER_TYPE: Type = Type {
    name: "Register",
    description: "Stores a snapshot of `Input` when triggered by `Set` and holds it until the next trigger or reset.",
    parent: None,
    primary: Some(&REGISTER_VALUE),
    properties: &[
        &REGISTER_SET,
        &REGISTER_RESET,
        &REGISTER_INPUT,
        &REGISTER_DEFAULT,
        &REGISTER_VALUE,
    ],
    initialize: Some(initialize),
    update,
};

pub static REGISTER_SET: PropertySchema = PropertySchema {
    name: "Set",
    description: "Triggers a copy from `Input` to `Value` when it changes to `true`. `Reset` has to be inactive.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Bool,
    default: Value::Null,
};

pub static REGISTER_RESET: PropertySchema = PropertySchema {
    name: "Reset",
    description: "Sets `Value` to `Default` and prevents any updates while true.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Bool,
    default: Value::Null,
};

pub static REGISTER_INPUT: PropertySchema = PropertySchema {
    name: "Input",
    description: "The value to store when the register is triggered.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Any,
    default: Value::Null,
};

pub static REGISTER_DEFAULT: PropertySchema = PropertySchema {
    name: "Default",
    description: "The initial value of `Value`. Reset sets the `Value` back to this value.",
    kind: PropertyKind::Config,
    data_type: PropertyType::Any,
    default: Value::Null,
};

pub static REGISTER_VALUE: PropertySchema = PropertySchema {
    name: "Value",
    description: "The last stored value or `Default` if nothing has been stored yet.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Any,
    default: Value::Null,
};

fn initialize(properties: &mut [Property]) {
    let [_set, _reset, _input, default, value] = properties else {
        unreachable!()
    };

    value.set(default.get().clone());
}

fn update(_: &Context, properties: &mut [Property]) -> i64 {
    let [set, reset, input, default, value] = properties else {
        unreachable!()
    };

    if reset.bool() {
        value.set(default.get().clone());
    } else if set.bool() && set.changed() {
        value.set(input.get().clone());
    }

    i64::MAX
}

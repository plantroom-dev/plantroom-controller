use crate::engine::model::*;

pub static REGISTER_TYPE: Type = Type {
    name: "Register",
    description: "Stores a snapshot of `Input` when triggered by `Set` and holds it until the next trigger or reset.",
    parent: None,
    primary: Some(&REGISTER_OUTPUT),
    properties: &[
        &REGISTER_SET,
        &REGISTER_RESET,
        &REGISTER_INPUT,
        &REGISTER_DEFAULT,
        &REGISTER_OUTPUT,
    ],
    initialize: Some(initialize),
    update,
};

pub static REGISTER_SET: PropertySchema = PropertySchema {
    name: "Set",
    description: "Triggers a copy from `Input` to `Output` when it changes to `true`. `Reset` has to be inactive.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Bool,
    default: Value::Null,
};

pub static REGISTER_RESET: PropertySchema = PropertySchema {
    name: "Reset",
    description: "Sets `Output` to `Default` and prevents any updates while true.",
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
    description: "The initial value of `Output`. Reset sets the `Output` back to this value.",
    kind: PropertyKind::Config,
    data_type: PropertyType::Any,
    default: Value::Null,
};

pub static REGISTER_OUTPUT: PropertySchema = PropertySchema {
    name: "Output",
    description: "The last stored value or `Default` if nothing has been stored yet.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Any,
    default: Value::Null,
};

fn initialize(properties: &mut [Property]) {
    let [_set, _reset, _input, default, output] = properties else {
        unreachable!()
    };

    output.set(default.get().clone());
}

fn update(_: &Context, properties: &mut [Property]) -> i64 {
    let [set, reset, input, default, output] = properties else {
        unreachable!()
    };

    if reset.bool() {
        output.set(default.get().clone());
    } else if set.bool() && set.changed() {
        output.set(input.get().clone());
    }

    i64::MAX
}

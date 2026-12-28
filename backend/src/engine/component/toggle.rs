use crate::engine::model::*;

pub static TOGGLE_TYPE: Type = Type {
    name: "Toggle",
    description: "A simple toggle that can be switched on and off.",
    parent: None,
    primary: Some(&TOGGLE_OUTPUT),
    properties: &[&TOGGLE_LABEL, &TOGGLE_INPUT, &TOGGLE_OUTPUT],
    initialize: None,
    update,
};

pub static TOGGLE_LABEL: PropertySchema = PropertySchema {
    name: "Label",
    description: "The label of the toggle on the dashboard. The id of the component will be used if the label is not specified.",
    kind: PropertyKind::Config,
    data_type: PropertyType::String,
    default: Value::Null,
};

pub static TOGGLE_INPUT: PropertySchema = PropertySchema {
    name: "Input",
    description: "Updates the state of the toggle when set.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Bool,
    default: Value::Null,
};

pub static TOGGLE_OUTPUT: PropertySchema = PropertySchema {
    name: "Output",
    description: "Becomes `true` when the toggle is switched on, otherwise it's `false`.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Bool,
    default: Value::Bool(false),
};

fn update(_: &Context, properties: &mut [Property]) -> i64 {
    let [_label, input, output] = properties else {
        unreachable!()
    };

    if input.changed() && *input.get() != Value::Null {
        output.set(Value::Bool(input.bool()));
    }

    i64::MAX
}

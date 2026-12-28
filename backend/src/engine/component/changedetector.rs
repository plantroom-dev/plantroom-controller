use crate::engine::model::*;

pub static CHANGE_DETECTOR_TYPE: Type = Type {
    name: "ChangeDetector",
    description: "It outputs `true` for a step whenever the input changes. This way a change of a value can be used as a trigger, like starting a timer.",
    parent: None,
    primary: Some(&CHANGE_DETECTOR_OUTPUT),
    properties: &[&CHANGE_DETECTOR_INPUT, &CHANGE_DETECTOR_OUTPUT],
    initialize: None,
    update,
};

pub static CHANGE_DETECTOR_INPUT: PropertySchema = PropertySchema {
    name: "Input",
    description: "The value to watch.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Any,
    default: Value::Null,
};

pub static CHANGE_DETECTOR_OUTPUT: PropertySchema = PropertySchema {
    name: "Output",
    description: "Becomes `true` for one step when `Input` changes, otherwise it's `false`.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Bool,
    default: Value::Bool(false),
};

fn update(context: &Context, properties: &mut [Property]) -> i64 {
    let [input, output] = properties else {
        unreachable!()
    };

    if input.changed() {
        output.set(Value::Bool(true));
        return context.now;
    }

    output.set(Value::Bool(false));
    i64::MAX
}

use crate::engine::model::*;

pub static DEBOUNCE_TYPE: Type = Type {
    name: "Debounce",
    description: "Filters out quick changes by updating `Output` only after `Input` stays unchanged for `Duration`.",
    parent: None,
    primary: Some(&DEBOUNCE_OUTPUT),
    properties: &[
        &DEBOUNCE_INPUT,
        &DEBOUNCE_DURATION,
        &DEBOUNCE_OUTPUT,
        &DEBOUNCE_UPDATE_AT,
    ],
    initialize: None,
    update,
};

pub static DEBOUNCE_INPUT: PropertySchema = PropertySchema {
    name: "Input",
    description: "The value to monitor. Each change restarts the wait.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Any,
    default: Value::Null,
};

pub static DEBOUNCE_DURATION: PropertySchema = PropertySchema {
    name: "Duration",
    description: "How long `Input` must stay unchanged in milliseconds. A new duration takes effect the next time `Input` changes.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Int,
    default: Value::Null,
};

pub static DEBOUNCE_OUTPUT: PropertySchema = PropertySchema {
    name: "Output",
    description: "The last value that stayed unchanged for the full wait.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Any,
    default: Value::Null,
};

pub static DEBOUNCE_UPDATE_AT: PropertySchema = PropertySchema {
    name: "UpdateAt",
    description: "Timestamp when `Output` will be updated if `Input` stays unchanged, `null` while there is no pending update.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Int,
    default: Value::Null,
};

fn update(context: &Context, properties: &mut [Property]) -> i64 {
    let [input, duration, output, update_at] = properties else {
        unreachable!()
    };

    if input.changed() {
        update_at.set(Value::Int(context.now + duration.int()));
    } else if let Value::Int(t) = update_at.get()
        && context.now >= *t
    {
        output.set(input.get().clone());
        update_at.set(Value::Null);
    }

    match update_at.get() {
        Value::Int(t) => *t,
        _ => i64::MAX,
    }
}

use crate::engine::model::*;

pub static BUTTON_TYPE: Type = Type {
    name: "Button",
    description: "Creates a button on the dashboard that the user can interact with. It outputs `true` for one step to indicate a button press.",
    parent: None,
    primary: Some(&BUTTON_PRESSED),
    properties: &[&BUTTON_LABEL, &BUTTON_PRESSED],
    initialize: None,
    update,
};

pub static BUTTON_LABEL: PropertySchema = PropertySchema {
    name: "Label",
    description: "The label of the button on the dashboard. The id of the component will be used if the label is not specified.",
    kind: PropertyKind::Config,
    data_type: PropertyType::String,
    default: Value::Null,
};

pub static BUTTON_PRESSED: PropertySchema = PropertySchema {
    name: "Pressed",
    description: "Becomes `true` for one step after a button click, otherwise it's `false`.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Bool,
    default: Value::Bool(false),
};

fn update(_: &Context, properties: &mut [Property]) -> i64 {
    let [_label, pressed] = properties else {
        unreachable!()
    };

    // The pressed property is set by external input, we have to set it back so it's `true` only for a step.
    if pressed.bool() {
        pressed.set(Value::Bool(false));
    }

    i64::MAX
}

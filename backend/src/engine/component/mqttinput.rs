use crate::engine::model::*;

pub static MQTT_INPUT_TYPE: Type = Type {
    name: "MqttInput",
    description: "Subscribes to an MQTT topic and exposes the configured fields.",
    parent: None,
    primary: None,
    properties: &[&MQTT_INPUT_CONNECTION, &MQTT_INPUT_TOPIC],
    initialize: None,
    update,
};

pub static MQTT_INPUT_CONNECTION: PropertySchema = PropertySchema {
    name: "Connection",
    description: "The MqttConnection to use.",
    kind: PropertyKind::Config,
    data_type: PropertyType::String,
    default: Value::Null,
};

pub static MQTT_INPUT_TOPIC: PropertySchema = PropertySchema {
    name: "Topic",
    description: "The MQTT topic to subscribe to.",
    kind: PropertyKind::Config,
    data_type: PropertyType::String,
    default: Value::Null,
};

pub static MQTT_INPUT_FIELD_TYPE: Type = Type {
    name: "MqttInputField",
    description: "A JSON field of the messages received by an MqttInput.",
    parent: Some(&MQTT_INPUT_TYPE),
    primary: Some(&MQTT_INPUT_FIELD_VALUE),
    properties: &[&MQTT_INPUT_FIELD_PATH, &MQTT_INPUT_FIELD_VALUE],
    initialize: None,
    update,
};

pub static MQTT_INPUT_FIELD_PATH: PropertySchema = PropertySchema {
    name: "Path",
    description: "The JSON field of the incoming messages to read.",
    kind: PropertyKind::Config,
    data_type: PropertyType::String,
    default: Value::Null,
};

pub static MQTT_INPUT_FIELD_VALUE: PropertySchema = PropertySchema {
    name: "Value",
    description: "The last received value.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Any,
    default: Value::Null,
};

fn update(_properties: &mut [Property], _now: i64) -> i64 {
    i64::MAX
}

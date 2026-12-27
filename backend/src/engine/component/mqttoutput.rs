use crate::engine::model::*;

pub static MQTT_OUTPUT_TYPE: Type = Type {
    name: "MqttOutput",
    description: "Publishes the fields as a JSON object to an MQTT topic.",
    parent: None,
    primary: None,
    properties: &[
        &MQTT_OUTPUT_CONNECTION,
        &MQTT_OUTPUT_TOPIC,
        &MQTT_OUTPUT_QOS,
        &MQTT_OUTPUT_RETAIN,
    ],
    initialize: None,
    update,
};

pub static MQTT_OUTPUT_CONNECTION: PropertySchema = PropertySchema {
    name: "Connection",
    description: "The MqttConnection to use.",
    kind: PropertyKind::Config,
    data_type: PropertyType::String,
    default: Value::Null,
};

pub static MQTT_OUTPUT_TOPIC: PropertySchema = PropertySchema {
    name: "Topic",
    description: "The MQTT topic to publish to.",
    kind: PropertyKind::Config,
    data_type: PropertyType::String,
    default: Value::Null,
};

pub static MQTT_OUTPUT_QOS: PropertySchema = PropertySchema {
    name: "Qos",
    description: "The MQTT quality of service level to publish with. Values outside 0..2 are clamped.",
    kind: PropertyKind::Config,
    data_type: PropertyType::Int,
    default: Value::Int(0),
};

pub static MQTT_OUTPUT_RETAIN: PropertySchema = PropertySchema {
    name: "Retain",
    description: "Whether the broker retains the last message on the topic.",
    kind: PropertyKind::Config,
    data_type: PropertyType::Bool,
    default: Value::Bool(false),
};

pub static MQTT_OUTPUT_FIELD_TYPE: Type = Type {
    name: "MqttOutputField",
    description: "A JSON field of the messages published by an MqttOutput.",
    parent: Some(&MQTT_OUTPUT_TYPE),
    primary: Some(&MQTT_OUTPUT_FIELD_VALUE),
    properties: &[&MQTT_OUTPUT_FIELD_PATH, &MQTT_OUTPUT_FIELD_VALUE],
    initialize: None,
    update,
};

pub static MQTT_OUTPUT_FIELD_PATH: PropertySchema = PropertySchema {
    name: "Path",
    description: "The JSON field to publish.",
    kind: PropertyKind::Config,
    data_type: PropertyType::String,
    default: Value::Null,
};

pub static MQTT_OUTPUT_FIELD_VALUE: PropertySchema = PropertySchema {
    name: "Value",
    description: "The value to publish.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Any,
    default: Value::Null,
};

fn update(_properties: &mut [Property], _now: i64) -> i64 {
    i64::MAX
}

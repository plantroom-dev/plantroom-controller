use std::borrow::Cow;

use crate::engine::model::*;

pub const MQTT_STATUS_DISCONNECTED: &str = "Disconnected";
pub const MQTT_STATUS_CONNECTING: &str = "Connecting";
pub const MQTT_STATUS_CONNECTED: &str = "Connected";

pub const MQTT_ERROR_NETWORK: &str = "Network";
pub const MQTT_ERROR_AUTHENTICATION: &str = "Authentication";
pub const MQTT_ERROR_AUTHORIZATION: &str = "Authorization";
pub const MQTT_ERROR_UNKNOWN: &str = "Unknown";

pub static MQTT_CONNECTION_TYPE: &Type = &Type {
    name: "MqttConnection",
    description: "A connection to an MQTT broker over TCP.",
    parent: None,
    primary: Some(MQTT_CONNECTION_STATUS),
    properties: &[
        MQTT_CONNECTION_ADDRESS,
        MQTT_CONNECTION_PORT,
        MQTT_CONNECTION_USERNAME,
        MQTT_CONNECTION_PASSWORD,
        MQTT_CONNECTION_RECONNECT_INTERVAL,
        MQTT_CONNECTION_STATUS,
        MQTT_CONNECTION_ERROR,
    ],
    update,
};

pub static MQTT_CONNECTION_ADDRESS: &PropertySchema = &PropertySchema {
    name: "Address",
    description: "Hostname or IP address.",
    kind: PropertyKind::Config,
    data_type: PropertyType::String,
    default: Value::String(Cow::Borrowed("localhost")),
};

pub static MQTT_CONNECTION_PORT: &PropertySchema = &PropertySchema {
    name: "Port",
    description: "TCP port.",
    kind: PropertyKind::Config,
    data_type: PropertyType::Int,
    default: Value::Int(1883),
};

pub static MQTT_CONNECTION_USERNAME: &PropertySchema = &PropertySchema {
    name: "Username",
    description: "Username. Optional.",
    kind: PropertyKind::Config,
    data_type: PropertyType::String,
    default: Value::Null,
};

pub static MQTT_CONNECTION_PASSWORD: &PropertySchema = &PropertySchema {
    name: "Password",
    description: "Password. Optional.",
    kind: PropertyKind::Config,
    data_type: PropertyType::String,
    default: Value::Null,
};

pub static MQTT_CONNECTION_RECONNECT_INTERVAL: &PropertySchema = &PropertySchema {
    name: "ReconnectInterval",
    description: "The delay in milliseconds before retrying the connection to the broker after a failed attempt. Minimum 1000 ms.",
    kind: PropertyKind::Config,
    data_type: PropertyType::Int,
    default: Value::Int(5000),
};

pub static MQTT_CONNECTION_STATUS: &PropertySchema = &PropertySchema {
    name: "Status",
    description: "The status of the connection. Can be one of: Disconnected, Connecting, Connected.",
    kind: PropertyKind::Output,
    data_type: PropertyType::String,
    default: Value::String(Cow::Borrowed(MQTT_STATUS_DISCONNECTED)),
};

pub static MQTT_CONNECTION_ERROR: &PropertySchema = &PropertySchema {
    name: "Error",
    description: "An error code that describes the reason when the connection failed. Cleared when the connection recovers. Can be one of: Network, Authentication, Authorization, Unknown.",
    kind: PropertyKind::Output,
    data_type: PropertyType::String,
    default: Value::Null,
};

fn update(_properties: &mut [Property], _now: i64) -> i64 {
    i64::MAX
}

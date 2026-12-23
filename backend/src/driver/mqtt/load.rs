use std::hash::{BuildHasher, RandomState};
use std::time::Duration;

use rumqttc::{MqttOptions, QoS};

use super::*;
use crate::engine::component::*;
use crate::engine::model::*;
use crate::engine::runner::RunnerHandle;
use crate::engine::runtime::Runtime;

const KEEP_ALIVE: Duration = Duration::from_secs(30);
const MAX_PACKET_SIZE: usize = 1024 * 1024;

pub fn load(runtime: &Runtime, runner: &RunnerHandle) -> Vec<Connection> {
    let mut connections = Vec::new();
    for (component, properties) in runtime.components() {
        if !std::ptr::eq(component.component_type(), &MQTT_CONNECTION_TYPE) {
            continue;
        }

        let id = component.id();
        let port = find(properties, &MQTT_CONNECTION_PORT).int();
        let Ok(port) = u16::try_from(port) else {
            eprintln!("MqttConnection {id}: invalid port {port}, skipping");
            continue;
        };

        let mut options = MqttOptions::new(
            format!(
                "plantroom-controller-{:016x}",
                RandomState::new().hash_one(id)
            ),
            find(properties, &MQTT_CONNECTION_ADDRESS).string(),
            port,
        );
        options.set_keep_alive(KEEP_ALIVE);
        options.set_max_packet_size(MAX_PACKET_SIZE, MAX_PACKET_SIZE);

        let username = find(properties, &MQTT_CONNECTION_USERNAME).string();
        if !username.is_empty() {
            let password = find(properties, &MQTT_CONNECTION_PASSWORD).string();
            options.set_credentials(username, password);
        }

        let reconnect_interval = find(properties, &MQTT_CONNECTION_RECONNECT_INTERVAL).int();
        connections.push(Connection {
            id: id.to_owned(),
            options,
            reconnect_interval: Duration::from_millis(reconnect_interval.max(1000) as u64),
            inputs: Vec::new(),
            outputs: Vec::new(),
            runner: runner.clone(),
        });
    }

    for (component, properties) in runtime.components() {
        let id = component.id();
        if std::ptr::eq(component.component_type(), &MQTT_INPUT_TYPE) {
            let connection = find(properties, &MQTT_INPUT_CONNECTION).string();
            let topic = find(properties, &MQTT_INPUT_TOPIC).string();
            if let Some(connection) = resolve(&mut connections, "MqttInput", id, connection, topic)
            {
                connection.inputs.push(Input {
                    id: id.to_owned(),
                    topic: topic.to_owned(),
                    fields: load_fields(
                        runtime,
                        id,
                        &MQTT_INPUT_FIELD_PATH,
                        &MQTT_INPUT_FIELD_VALUE,
                    ),
                });
            }
        } else if std::ptr::eq(component.component_type(), &MQTT_OUTPUT_TYPE) {
            let connection = find(properties, &MQTT_OUTPUT_CONNECTION).string();
            let topic = find(properties, &MQTT_OUTPUT_TOPIC).string();
            if let Some(connection) = resolve(&mut connections, "MqttOutput", id, connection, topic)
            {
                connection.outputs.push(Output {
                    id: id.to_owned(),
                    topic: topic.to_owned(),
                    qos: match find(properties, &MQTT_OUTPUT_QOS).int() {
                        ..=0 => QoS::AtMostOnce,
                        1 => QoS::AtLeastOnce,
                        2.. => QoS::ExactlyOnce,
                    },
                    retain: find(properties, &MQTT_OUTPUT_RETAIN).bool(),
                    fields: load_fields(
                        runtime,
                        id,
                        &MQTT_OUTPUT_FIELD_PATH,
                        &MQTT_OUTPUT_FIELD_VALUE,
                    ),
                });
            }
        }
    }

    connections
}

fn resolve<'a>(
    connections: &'a mut [Connection],
    type_name: &str,
    id: &str,
    connection: &str,
    topic: &str,
) -> Option<&'a mut Connection> {
    if topic.is_empty() {
        eprintln!("{type_name} {id}: missing topic, skipping");
        return None;
    }

    let connection_index = connections.iter().position(|c| c.id == connection);
    if connection_index.is_none() {
        eprintln!("{type_name} {id}: unknown connection {connection:?}, skipping");
    }

    connection_index.map(|i| &mut connections[i])
}

fn load_fields(
    runtime: &Runtime,
    parent: &str,
    path: &PropertySchema,
    value: &PropertySchema,
) -> Vec<Field> {
    let mut fields = Vec::new();
    for (component, properties) in runtime.components() {
        if component.parent() != Some(parent) {
            continue;
        }

        let key = find(properties, path).string();
        if key.is_empty() {
            eprintln!(
                "{} {}: missing path, skipping",
                component.component_type().name,
                component.id()
            );
            continue;
        }

        fields.push(Field {
            key: key.to_owned(),
            property: format!("{}.{}", component.id(), value.name),
        });
    }

    fields
}

fn find<'a>(properties: &'a [Property], schema: &PropertySchema) -> &'a Property {
    properties
        .iter()
        .find(|property| std::ptr::eq(property.schema(), schema))
        .expect("the component type defines the property")
}

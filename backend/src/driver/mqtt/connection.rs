use std::collections::BTreeMap;
use std::io;
use std::net::IpAddr;
use std::time::Duration;

use log::{error, info, warn};
use rumqttc::{
    AsyncClient, ConnectReturnCode, ConnectionError, Event, EventLoop, MqttOptions, Packet,
    Publish, QoS, StateError, SubscribeReasonCode, matches, mqttbytes,
};
use tokio::time::sleep;

use crate::driver::dns;
use crate::engine::component::*;
use crate::engine::model::*;
use crate::engine::runner::{RunnerHandle, Values};

const KEEP_ALIVE: Duration = Duration::from_secs(30);
const MAX_PACKET_SIZE: usize = 1024 * 1024;
const REQUEST_CAPACITY: usize = 16;

pub struct Connection {
    pub id: String,
    pub client_id: String,
    pub address: String,
    pub port: u16,
    pub username: String,
    pub password: String,
    pub reconnect_interval: Duration,
    pub inputs: Vec<Input>,
    pub outputs: Vec<Output>,
    pub runner: RunnerHandle,
}

pub struct Input {
    pub id: String,
    pub topic: String,
    pub fields: Vec<Field>,
}

pub struct Output {
    pub id: String,
    pub topic: String,
    pub qos: QoS,
    pub retain: bool,
    pub fields: Vec<Field>,
}

pub struct Field {
    pub key: String,
    pub property: String,
}

impl Connection {
    pub async fn run(self) {
        loop {
            self.update(MQTT_STATUS_CONNECTING, None).await;

            let error = self.connect().await;
            let code = Value::String(error_code(&error).into());
            self.update(MQTT_STATUS_DISCONNECTED, Some(code)).await;
            sleep(self.reconnect_interval).await;
        }
    }

    async fn connect(&self) -> ConnectionError {
        let Some(addresses) = dns::resolve(&self.address).await else {
            warn!(
                "MqttConnection {}: Connecting to '{}' failed (could not resolve)",
                self.id, self.address
            );
            return io::Error::from(io::ErrorKind::NotFound).into();
        };

        let mut last_error = io::Error::from(io::ErrorKind::NotFound).into();
        for address in addresses {
            let (client, mut event_loop) = self.create_client(address);
            match event_loop.poll().await {
                Ok(_) => return self.communicate(client, event_loop).await,
                Err(error) => {
                    warn!(
                        "MqttConnection {}: Connecting to {address} failed ({error})",
                        self.id
                    );
                    if matches!(error, ConnectionError::ConnectionRefused(_)) {
                        return error;
                    }

                    last_error = error;
                }
            }
        }

        last_error
    }

    fn create_client(&self, address: IpAddr) -> (AsyncClient, EventLoop) {
        let mut options = MqttOptions::new(&self.client_id, address.to_string(), self.port);
        options.set_keep_alive(KEEP_ALIVE);
        options.set_max_packet_size(MAX_PACKET_SIZE, MAX_PACKET_SIZE);
        if !self.username.is_empty() {
            options.set_credentials(&self.username, &self.password);
        }

        let (client, mut event_loop) = AsyncClient::new(options, REQUEST_CAPACITY);
        event_loop
            .network_options
            .set_connection_timeout(self.reconnect_interval.as_secs());
        (client, event_loop)
    }

    async fn communicate(&self, client: AsyncClient, mut event_loop: EventLoop) -> ConnectionError {
        info!("MqttConnection {}: Connected", self.id);
        self.update(MQTT_STATUS_CONNECTED, Some(Value::Null)).await;
        let error = tokio::select! {
            error = self.receive(&mut event_loop) => error,
            never = self.send(&client) => never,
        };
        warn!("MqttConnection {}: Connection lost ({error})", self.id);
        error
    }

    async fn update(&self, status: &'static str, error: Option<Value>) {
        let mut values = Values::from([(
            format!("{}.{}", self.id, MQTT_CONNECTION_STATUS.name),
            Value::String(status.into()),
        )]);
        if let Some(error) = error {
            values.insert(format!("{}.{}", self.id, MQTT_CONNECTION_ERROR.name), error);
        }

        self.submit(values).await;
    }

    async fn submit(&self, values: Values) {
        if let Err(error) = self.runner.submit(values).await {
            error!("MqttConnection {}: Submit failed ({error:?})", self.id);
        }
    }

    async fn receive(&self, event_loop: &mut EventLoop) -> ConnectionError {
        loop {
            match event_loop.poll().await {
                Ok(Event::Incoming(Packet::Publish(message))) => self.handle_message(message).await,
                Ok(Event::Incoming(Packet::SubAck(ack)))
                    if ack.return_codes.contains(&SubscribeReasonCode::Failure) =>
                {
                    error!(
                        "MqttConnection {}: The broker rejected a subscription",
                        self.id
                    );
                }
                Ok(_) => {}
                Err(error) => return error,
            }
        }
    }

    async fn handle_message(&self, message: Publish) {
        let parsed: serde_json::Map<String, serde_json::Value> =
            match serde_json::from_slice(&message.payload) {
                Ok(parsed) => parsed,
                Err(error) => {
                    warn!(
                        "MqttConnection {}: Invalid JSON arrived on {} ({error})",
                        self.id, message.topic
                    );
                    return;
                }
            };

        let values: Values = self
            .inputs
            .iter()
            .filter(|input| matches(&message.topic, &input.topic))
            .flat_map(|input| &input.fields)
            .map(|field| (field.property.clone(), to_value(parsed.get(&field.key))))
            .collect();
        if !values.is_empty() {
            self.submit(values).await;
        }
    }

    async fn send(&self, client: &AsyncClient) -> ! {
        for input in &self.inputs {
            if let Err(error) = client.subscribe(&input.topic, QoS::AtMostOnce).await {
                error!(
                    "MqttInput {}: Subscribing to {} failed ({error})",
                    input.id, input.topic
                );
            }
        }

        let ((), mut changes) = self.runner.subscribe(|_| ());
        for output in &self.outputs {
            self.publish(client, output).await;
        }

        loop {
            let changes = changes.recv().await.ok();
            for output in &self.outputs {
                let changed = changes.as_ref().is_none_or(|changes| {
                    let mut fields = output.fields.iter();
                    fields.any(|field| changes.contains_key(&field.property))
                });
                if changed {
                    self.publish(client, output).await;
                }
            }
        }
    }

    async fn publish(&self, client: &AsyncClient, output: &Output) {
        let payload = self.runner.read(|runtime| {
            let values: BTreeMap<&str, &Value> = output
                .fields
                .iter()
                .filter_map(|field| Some((field.key.as_str(), runtime.get(&field.property)?)))
                .filter(|(_, value)| **value != Value::Null)
                .collect();
            serde_json::to_vec(&values).expect("values are always serializable")
        });

        if let Err(error) = client
            .publish(&output.topic, output.qos, output.retain, payload)
            .await
        {
            error!(
                "MqttOutput {}: Publishing to {} failed ({error})",
                output.id, output.topic
            );
        }
    }
}

fn to_value(json: Option<&serde_json::Value>) -> Value {
    match json {
        Some(serde_json::Value::Bool(b)) => Value::Bool(*b),
        Some(serde_json::Value::Number(n)) => match n.as_i64() {
            Some(i) => Value::Int(i),
            None => n.as_f64().map_or(Value::Null, Value::Real),
        },
        Some(serde_json::Value::String(s)) => Value::String(s.clone().into()),
        _ => Value::Null,
    }
}

fn error_code(error: &ConnectionError) -> &'static str {
    match error {
        ConnectionError::Io(_)
        | ConnectionError::NetworkTimeout
        | ConnectionError::FlushTimeout
        | ConnectionError::MqttState(
            StateError::Io(_)
            | StateError::ConnectionAborted
            | StateError::AwaitPingResp
            | StateError::Deserialization(mqttbytes::Error::Io(_)),
        ) => MQTT_ERROR_NETWORK,
        // Mosquitto sends NotAuthorized for a wrong password. BadUserNamePassword is covered for other MQTT servers.
        // Actual authorization issues cannot be detected during connection.
        ConnectionError::ConnectionRefused(
            ConnectReturnCode::BadUserNamePassword | ConnectReturnCode::NotAuthorized,
        ) => MQTT_ERROR_AUTHENTICATION,
        _ => MQTT_ERROR_UNKNOWN,
    }
}

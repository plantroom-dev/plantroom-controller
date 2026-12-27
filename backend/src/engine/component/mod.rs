#![allow(dead_code)]

mod button;
mod changedetector;
mod clock;
mod debounce;
mod mqttconnection;
mod mqttinput;
mod mqttoutput;
mod register;
mod timer;
mod toggle;
mod value;

pub use button::*;
pub use changedetector::*;
pub use clock::*;
pub use debounce::*;
pub use mqttconnection::*;
pub use mqttinput::*;
pub use mqttoutput::*;
pub use register::*;
pub use timer::*;
pub use toggle::*;
pub use value::*;

use crate::engine::model::Type;

pub static TYPES: &[&Type] = &[
    &BUTTON_TYPE,
    &CHANGE_DETECTOR_TYPE,
    &CLOCK_TYPE,
    &DEBOUNCE_TYPE,
    &MQTT_CONNECTION_TYPE,
    &MQTT_INPUT_TYPE,
    &MQTT_INPUT_FIELD_TYPE,
    &MQTT_OUTPUT_TYPE,
    &MQTT_OUTPUT_FIELD_TYPE,
    &REGISTER_TYPE,
    &TIMER_TYPE,
    &TOGGLE_TYPE,
    &VALUE_TYPE,
];

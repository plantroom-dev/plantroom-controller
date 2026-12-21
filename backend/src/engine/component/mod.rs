#![allow(dead_code)]

mod button;
mod changedetector;
mod debounce;
mod register;
mod timer;
mod toggle;
mod value;

pub use button::*;
pub use changedetector::*;
pub use debounce::*;
pub use register::*;
pub use timer::*;
pub use toggle::*;
pub use value::*;

use crate::engine::model::Type;

pub static TYPES: &[&Type] = &[
    BUTTON_TYPE,
    CHANGE_DETECTOR_TYPE,
    DEBOUNCE_TYPE,
    REGISTER_TYPE,
    TIMER_TYPE,
    TOGGLE_TYPE,
    VALUE_TYPE,
];

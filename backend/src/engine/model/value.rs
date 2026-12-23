use std::{borrow::Cow, error::Error, fmt::Display};

use serde::Serialize;

use super::*;

#[derive(Debug)]
pub struct ConversionError {
    pub value: Value,
    pub property_type: PropertyType,
    pub message: String,
}

impl Display for ConversionError {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(
            f,
            "Failed to convert {:?} to {:?} ({})",
            self.value, self.property_type, self.message
        )
    }
}

impl Error for ConversionError {}

#[derive(Clone, PartialEq, Debug, Serialize)]
#[serde(untagged)]
pub enum Value {
    Null,
    Bool(bool),
    Int(i64),
    Real(f64),
    String(Cow<'static, str>),
}

impl Value {
    pub fn truthy(&self) -> bool {
        match self {
            Value::Null => false,
            Value::Bool(b) => *b,
            Value::Int(i) => *i != 0,
            Value::Real(r) => *r != 0.0,
            Value::String(s) => !s.is_empty(),
        }
    }

    pub fn convert(self, property_type: PropertyType) -> Result<Value, ConversionError> {
        match (property_type, self) {
            (_, Value::Null) => Ok(Value::Null),
            (PropertyType::Any, value) => Ok(value),
            (PropertyType::Bool, value @ Value::Bool(_)) => Ok(value),
            (PropertyType::Int, value @ Value::Int(_)) => Ok(value),
            (PropertyType::Int, value @ Value::Real(r)) => {
                let r = r.trunc();
                if r >= i64::MIN as f64 && r <= i64::MAX as f64 {
                    Ok(Value::Int(r as i64))
                } else {
                    Err(ConversionError {
                        value,
                        property_type,
                        message: "Number too large".to_owned(),
                    })
                }
            }
            (PropertyType::Real, Value::Int(i)) => Ok(Value::Real(i as f64)),
            (PropertyType::Real, value @ Value::Real(_)) => Ok(value),
            (PropertyType::String, value @ Value::String(_)) => Ok(value),
            (_, value) => Err(ConversionError {
                value,
                property_type,
                message: "Unsupported conversion".to_owned(),
            }),
        }
    }
}

impl PartialEq<bool> for &Value {
    fn eq(&self, other: &bool) -> bool {
        match self {
            Value::Bool(bool) => bool == other,
            _ => false,
        }
    }
}

impl PartialEq<i64> for &Value {
    fn eq(&self, other: &i64) -> bool {
        match self {
            Value::Int(int) => int == other,
            _ => false,
        }
    }
}

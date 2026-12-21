use std::cmp::Ordering;

use crate::engine::model::*;

#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub(super) enum BinaryOp {
    Or,
    And,
    Equal,
    NotEqual,
    LessEqual,
    GreaterEqual,
    Less,
    Greater,
    Add,
    Subtract,
    Multiply,
    Divide,
}

impl BinaryOp {
    pub(super) fn apply(self, a: &Value, b: &Value) -> Value {
        if let (Value::Int(x), Value::Int(y)) = (a, b) {
            return self.int(*x, *y);
        }

        if let (Some(x), Some(y)) = (number(a), number(b)) {
            return self.real(x, y);
        }

        if self.arithmetic() {
            return Value::Null;
        }

        if let (Value::String(x), Value::String(y)) = (a, b) {
            return self.compare(Some(x.cmp(y)));
        }

        let equal = match (a, b) {
            (Value::Null, Value::Null) => true,
            (Value::Bool(x), Value::Bool(y)) => x == y,
            _ => false,
        };

        match self {
            BinaryOp::Equal => Value::Bool(equal),
            BinaryOp::NotEqual => Value::Bool(!equal),
            _ => Value::Bool(false),
        }
    }

    fn arithmetic(self) -> bool {
        matches!(
            self,
            BinaryOp::Add | BinaryOp::Subtract | BinaryOp::Multiply | BinaryOp::Divide
        )
    }

    fn int(self, a: i64, b: i64) -> Value {
        match self {
            BinaryOp::Add => Value::Int(a.wrapping_add(b)),
            BinaryOp::Subtract => Value::Int(a.wrapping_sub(b)),
            BinaryOp::Multiply => Value::Int(a.wrapping_mul(b)),
            BinaryOp::Divide => self.real(a as f64, b as f64),
            _ => self.compare(Some(a.cmp(&b))),
        }
    }

    fn real(self, a: f64, b: f64) -> Value {
        match self {
            BinaryOp::Add => Value::Real(a + b),
            BinaryOp::Subtract => Value::Real(a - b),
            BinaryOp::Multiply => Value::Real(a * b),
            BinaryOp::Divide if b == 0.0 => Value::Null,
            BinaryOp::Divide => Value::Real(a / b),
            _ => self.compare(a.partial_cmp(&b)),
        }
    }

    fn compare(self, ordering: Option<Ordering>) -> Value {
        let result = match ordering {
            None => self == BinaryOp::NotEqual,
            Some(ordering) => match self {
                BinaryOp::Equal => ordering.is_eq(),
                BinaryOp::NotEqual => ordering.is_ne(),
                BinaryOp::Less => ordering.is_lt(),
                BinaryOp::LessEqual => ordering.is_le(),
                BinaryOp::Greater => ordering.is_gt(),
                BinaryOp::GreaterEqual => ordering.is_ge(),
                _ => false,
            },
        };

        Value::Bool(result)
    }
}

fn number(value: &Value) -> Option<f64> {
    match value {
        Value::Int(i) => Some(*i as f64),
        Value::Real(r) => Some(*r),
        _ => None,
    }
}

use crate::engine::model::*;

#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub(super) enum UnaryOp {
    Not,
    Negate,
    Plus,
}

impl UnaryOp {
    pub(super) fn apply(self, value: Value) -> Value {
        match (self, value) {
            (UnaryOp::Not, value) => Value::Bool(!value.truthy()),
            (UnaryOp::Negate, Value::Int(i)) => Value::Int(i.wrapping_neg()),
            (UnaryOp::Negate, Value::Real(r)) => Value::Real(-r),
            (UnaryOp::Plus, value @ (Value::Int(_) | Value::Real(_))) => value,
            _ => Value::Null,
        }
    }
}

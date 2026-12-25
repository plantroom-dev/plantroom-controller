use super::*;
use crate::engine::model::*;

#[derive(Debug)]
pub(super) enum Node {
    Literal(Value),
    Reference(usize),
    Unary(UnaryOp, Box<Node>),
    Binary(BinaryOp, Box<Node>, Box<Node>),
    Coalesce(Box<Node>, Box<Node>),
    Conditional(Box<Node>, Box<Node>, Box<Node>),
}

impl Node {
    pub(super) fn eval<'a>(&self, resolve: &impl Fn(usize) -> &'a Value) -> Value {
        match self {
            Node::Literal(value) => value.clone(),
            Node::Reference(index) => resolve(*index).clone(),
            Node::Unary(op, a) => op.apply(a.eval(resolve)),
            Node::Coalesce(a, b) => match a.eval(resolve) {
                Value::Null => b.eval(resolve),
                value => value,
            },
            Node::Conditional(condition, yes, no) => {
                if condition.eval(resolve).truthy() {
                    yes.eval(resolve)
                } else {
                    no.eval(resolve)
                }
            }
            Node::Binary(BinaryOp::And, a, b) => {
                Value::Bool(a.eval(resolve).truthy() && b.eval(resolve).truthy())
            }
            Node::Binary(BinaryOp::Or, a, b) => {
                Value::Bool(a.eval(resolve).truthy() || b.eval(resolve).truthy())
            }
            Node::Binary(op, a, b) => op.apply(&a.eval(resolve), &b.eval(resolve)),
        }
    }
}

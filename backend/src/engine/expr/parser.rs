use super::*;
use crate::engine::model::*;

const LEVELS: &[&[(&str, BinaryOp)]] = &[
    &[("||", BinaryOp::Or)],
    &[("&&", BinaryOp::And)],
    &[("==", BinaryOp::Equal), ("!=", BinaryOp::NotEqual)],
    &[
        ("<=", BinaryOp::LessEqual),
        (">=", BinaryOp::GreaterEqual),
        ("<", BinaryOp::Less),
        (">", BinaryOp::Greater),
    ],
    &[("+", BinaryOp::Add), ("-", BinaryOp::Subtract)],
    &[("*", BinaryOp::Multiply), ("/", BinaryOp::Divide)],
];

const UNARY: &[(&str, UnaryOp)] = &[
    ("!", UnaryOp::Not),
    ("-", UnaryOp::Negate),
    ("+", UnaryOp::Plus),
];

fn letter(c: u8) -> bool {
    c == b'_' || c.is_ascii_alphabetic()
}

fn digit(c: u8) -> bool {
    c.is_ascii_digit()
}

pub(super) fn parse(source: &str) -> Result<(Node, Vec<String>)> {
    let mut parser = Parser {
        s: source,
        i: 0,
        dependencies: Vec::new(),
    };

    let root = parser.expression()?;
    parser.whitespace();
    if parser.i != source.len() {
        return Err(parser.fail("expected end of expression"));
    }

    Ok((root, parser.dependencies))
}

struct Parser<'a> {
    s: &'a str,
    i: usize,
    dependencies: Vec<String>,
}

type Result<T> = std::result::Result<T, ParseError>;

impl Parser<'_> {
    fn fail(&self, message: &'static str) -> ParseError {
        ParseError {
            offset: self.i,
            message,
        }
    }

    fn peek(&self) -> Option<u8> {
        self.s.as_bytes().get(self.i).copied()
    }

    fn whitespace(&mut self) {
        while matches!(self.peek(), Some(b' ' | b'\t' | b'\r' | b'\n')) {
            self.i += 1;
        }
    }

    fn digits(&mut self) {
        while self.peek().is_some_and(digit) {
            self.i += 1;
        }
    }

    fn take(&mut self, c: u8) -> bool {
        if self.peek() == Some(c) {
            self.i += 1;
            true
        } else {
            false
        }
    }

    fn operator<T: Copy>(&mut self, ops: &[(&str, T)]) -> Option<T> {
        self.whitespace();
        let rest = &self.s[self.i..];
        let &(token, op) = ops.iter().find(|(token, _)| rest.starts_with(token))?;
        self.i += token.len();
        Some(op)
    }

    fn expression(&mut self) -> Result<Node> {
        let condition = self.coalesce()?;
        self.whitespace();
        if !self.take(b'?') {
            return Ok(condition);
        }

        let yes = self.expression()?;
        if !self.take(b':') {
            return Err(self.fail("expected ':' after true branch"));
        }

        let no = self.expression()?;
        Ok(Node::Conditional(
            Box::new(condition),
            Box::new(yes),
            Box::new(no),
        ))
    }

    fn coalesce(&mut self) -> Result<Node> {
        let left = self.binary(0)?;
        if self.operator(&[("??", ())]).is_none() {
            return Ok(left);
        }

        let right = self.coalesce()?;
        Ok(Node::Coalesce(Box::new(left), Box::new(right)))
    }

    fn binary(&mut self, level: usize) -> Result<Node> {
        let Some(&ops) = LEVELS.get(level) else {
            return self.unary();
        };

        let mut left = self.binary(level + 1)?;
        while let Some(op) = self.operator(ops) {
            let right = self.binary(level + 1)?;
            left = Node::Binary(op, Box::new(left), Box::new(right));
        }

        Ok(left)
    }

    fn unary(&mut self) -> Result<Node> {
        match self.operator(UNARY) {
            Some(op) => Ok(Node::Unary(op, Box::new(self.unary()?))),
            None => self.atom(),
        }
    }

    fn atom(&mut self) -> Result<Node> {
        self.whitespace();
        let Some(c) = self.peek() else {
            return Err(self.fail("expected expression"));
        };

        match c {
            b'(' => {
                self.i += 1;
                let node = self.expression()?;
                if !self.take(b')') {
                    return Err(self.fail("expected closing ')'"));
                }
                Ok(node)
            }
            c if letter(c) => self.name(),
            c if digit(c) => self.number(),
            b'"' => self.string(),
            _ => Err(self.fail("expected name or literal")),
        }
    }

    fn name(&mut self) -> Result<Node> {
        let start = self.i;
        loop {
            if !self.peek().is_some_and(letter) {
                return Err(self.fail("expected name after '.'"));
            }
            self.i += 1;
            while self.peek().is_some_and(|c| letter(c) || digit(c)) {
                self.i += 1;
            }
            if !self.take(b'.') {
                break;
            }
        }

        let name = &self.s[start..self.i];
        let node = match name {
            "null" => Node::Literal(Value::Null),
            "true" => Node::Literal(Value::Bool(true)),
            "false" => Node::Literal(Value::Bool(false)),
            _ => {
                let index = match self.dependencies.iter().position(|d| d == name) {
                    Some(index) => index,
                    None => {
                        self.dependencies.push(name.to_owned());
                        self.dependencies.len() - 1
                    }
                };
                Node::Reference(index)
            }
        };

        Ok(node)
    }

    fn number(&mut self) -> Result<Node> {
        let start = self.i;
        self.digits();

        let value = if self.take(b'.') {
            if !self.peek().is_some_and(digit) {
                return Err(self.fail("expected fractional digits"));
            }
            self.digits();
            self.s[start..self.i]
                .parse::<f64>()
                .ok()
                .filter(|r| r.is_finite())
                .map(Value::Real)
        } else {
            self.s[start..self.i].parse().ok().map(Value::Int)
        };

        value.map(Node::Literal).ok_or(ParseError {
            offset: start,
            message: "number out of range",
        })
    }

    fn string(&mut self) -> Result<Node> {
        self.i += 1;
        let mut string = String::new();
        while self.i < self.s.len() {
            if self.take(b'"') {
                return Ok(Node::Literal(Value::String(string.into())));
            }

            let c = self
                .char()
                .ok_or_else(|| self.fail("invalid string character or escape"))?;
            string.push(c);
        }

        Err(self.fail("expected closing quote"))
    }

    fn char(&mut self) -> Option<char> {
        let rest = &self.s[self.i..];
        let c = rest.chars().next()?;
        if c != '\\' {
            self.i += c.len_utf8();
            return Some(c);
        }

        let escape = *rest.as_bytes().get(1)?;
        let (value, len) = match escape {
            b'a' => (0x07, 2),
            b'b' => (0x08, 2),
            b'f' => (0x0c, 2),
            b'n' => (b'\n' as u32, 2),
            b'r' => (b'\r' as u32, 2),
            b't' => (b'\t' as u32, 2),
            b'v' => (0x0b, 2),
            b'\\' => (b'\\' as u32, 2),
            b'"' => (b'"' as u32, 2),
            b'x' => (hex(rest.get(2..4)?)?, 4),
            b'u' => (hex(rest.get(2..6)?)?, 6),
            b'U' => (hex(rest.get(2..10)?)?, 10),
            b'0'..=b'7' => {
                let digits = rest.get(1..4)?;
                if !digits.bytes().all(|c| matches!(c, b'0'..=b'7')) {
                    return None;
                }
                let value = u32::from_str_radix(digits, 8).ok()?;
                if value > 0xff {
                    return None;
                }
                (value, 4)
            }
            _ => return None,
        };

        let c = char::from_u32(value)?;
        self.i += len;
        Some(c)
    }
}

fn hex(digits: &str) -> Option<u32> {
    if !digits.bytes().all(|c| c.is_ascii_hexdigit()) {
        return None;
    }
    u32::from_str_radix(digits, 16).ok()
}

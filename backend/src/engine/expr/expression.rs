use super::*;
use crate::engine::model::*;

#[derive(Debug)]
pub struct Expression {
    source: String,
    root: Node,
    dependencies: Vec<String>,
}

impl Expression {
    pub fn parse(source: &str) -> Result<Expression, ParseError> {
        let (root, dependencies) = parse(source)?;
        Ok(Expression {
            source: source.to_owned(),
            root,
            dependencies,
        })
    }

    pub fn source(&self) -> &str {
        &self.source
    }

    pub fn dependencies(&self) -> &[String] {
        &self.dependencies
    }

    pub fn eval<'a>(&self, resolve: impl Fn(usize) -> &'a Value) -> Value {
        self.root.eval(&resolve)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn eval(source: &str) -> Value {
        Expression::parse(source)
            .unwrap_or_else(|err| panic!("{source:?}: {err}"))
            .eval(|_| &Value::Null)
    }

    #[test]
    fn constant_expressions() {
        let cases = [
            ("null", Value::Null),
            ("true", Value::Bool(true)),
            ("false", Value::Bool(false)),
            ("42", Value::Int(42)),
            ("42.0", Value::Real(42.0)),
            (r#""""#, Value::String("".into())),
            (
                r#""café: \"on\"\n""#,
                Value::String("café: \"on\"\n".into()),
            ),
            (
                r#""\x41\101\u00e9\U0001F600\t""#,
                Value::String("AAé😀\t".into()),
            ),
            ("\ttrue\n ?  1\r\n : 2 ", Value::Int(1)),
            (r#""pressed" ? 1 : 2"#, Value::Int(1)),
            (r#""" ? 1 : 2"#, Value::Int(2)),
            ("null ? 1 : 2", Value::Int(2)),
            ("0 ? 1 : 2", Value::Int(2)),
            ("0.0 ? 1 : 2", Value::Int(2)),
            ("0.5 ? 1 : 2", Value::Int(1)),
            ("true ? 0 : true ? 1 : 2", Value::Int(0)),
        ];
        for (source, want) in cases {
            assert_eq!(eval(source), want, "{source:?}");
        }
    }

    #[test]
    fn operators() {
        let cases = [
            ("2+3*4", Value::Int(14)),
            ("(2+3)*4", Value::Int(20)),
            ("10-3-2", Value::Int(5)),
            ("10/4", Value::Real(2.5)),
            ("12/2/3", Value::Real(2.0)),
            ("3+0.5", Value::Real(3.5)),
            ("1--2", Value::Int(3)),
            ("-(1+2)*+2", Value::Int(-6)),
            ("-2.5", Value::Real(-2.5)),
            ("1<2", Value::Bool(true)),
            ("2<=2", Value::Bool(true)),
            ("2>3", Value::Bool(false)),
            ("2>=2", Value::Bool(true)),
            ("3==3.0", Value::Bool(true)),
            ("null!=null", Value::Bool(false)),
            (r#""a" < "b""#, Value::Bool(true)),
            (r#""pressed" == "pressed""#, Value::Bool(true)),
            ("false==true", Value::Bool(false)),
            (r#""pressed" && true"#, Value::Bool(true)),
            (r#"false || """#, Value::Bool(false)),
            ("!!null", Value::Bool(false)),
            ("!0", Value::Bool(true)),
            ("true || false && false ? 1 : 2", Value::Int(1)),
            ("(false ? 2 : 3) + 1", Value::Int(4)),
            ("1+2*3>=7 == true", Value::Bool(true)),
            ("null+1", Value::Null),
            ("1/0", Value::Null),
            ("1/0.0", Value::Null),
            (r#""1" == 1"#, Value::Bool(false)),
            ("false!=null", Value::Bool(true)),
            ("null<=2", Value::Bool(false)),
            (r#"-"a""#, Value::Null),
            ("null ?? 1", Value::Int(1)),
            ("0 ?? 1", Value::Int(0)),
            ("false ?? true", Value::Bool(false)),
            ("null ?? null ?? 3", Value::Int(3)),
            ("null + 1 ?? 5", Value::Int(5)),
            ("null ?? true ? 1 : 2", Value::Int(1)),
            ("true ? null ?? 1 : 2", Value::Int(1)),
        ];
        for (source, want) in cases {
            assert_eq!(eval(source), want, "{source:?}");
        }
    }

    #[test]
    fn malformed_expressions() {
        let cases = [
            ("Device..Action", 7, "expected name after '.'"),
            ("1.", 2, "expected fractional digits"),
            ("999999999999999999999999", 0, "number out of range"),
            (r#""bad\q""#, 4, "invalid string character or escape"),
            (r#""\u12""#, 1, "invalid string character or escape"),
            (r#""é"#, 3, "expected closing quote"),
            ("true ? 1 :", 10, "expected expression"),
            ("true ? 1", 8, "expected ':' after true branch"),
            ("1 ??", 4, "expected expression"),
            ("(1", 2, "expected closing ')'"),
            ("1 2", 2, "expected end of expression"),
            ("*", 0, "expected name or literal"),
            ("", 0, "expected expression"),
        ];
        for (source, offset, message) in cases {
            let err = Expression::parse(source).unwrap_err();
            assert_eq!(err, ParseError { offset, message }, "{source:?}");
        }
    }

    #[test]
    fn references() {
        let expression =
            Expression::parse("A.Value + B * A.Value > Limit_2 ? true : null").unwrap();
        assert_eq!(expression.dependencies(), ["A.Value", "B", "Limit_2"]);

        let values = [Value::Int(2), Value::Real(1.5), Value::Int(4)];
        assert_eq!(expression.eval(|i| &values[i]), Value::Bool(true));

        let values = [Value::Int(1), Value::Int(1), Value::Int(4)];
        assert_eq!(expression.eval(|i| &values[i]), Value::Null);
    }

    #[test]
    fn short_circuit() {
        let expression = Expression::parse("A && B || C ? D : E").unwrap();
        let values = [
            Value::Bool(false),
            Value::Null,
            Value::Bool(true),
            Value::Int(7),
        ];
        let got = expression.eval(|i| {
            assert!(i != 1 && i != 4, "evaluated dependency {i}");
            &values[i]
        });
        assert_eq!(got, Value::Int(7));
    }
}

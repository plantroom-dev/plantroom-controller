use std::collections::HashSet;
use std::fmt;
use std::path::{Path, PathBuf};

use super::component::TYPES;
use super::expr::Expression;
use super::model::{Component, PropertyKind, Type, Value};
use super::program::{self, Data, Module};
use super::runtime::Runtime;

#[derive(Debug)]
pub struct BuildError {
    pub path: PathBuf,
    pub line: Option<usize>,
    pub msg: String,
}

impl BuildError {
    fn new(path: &Path, line: Option<usize>, msg: String) -> BuildError {
        BuildError {
            path: path.to_owned(),
            line,
            msg,
        }
    }
}

impl fmt::Display for BuildError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        write!(f, "{}", self.path.display())?;
        if let Some(line) = self.line {
            write!(f, ":{line}")?;
        }

        write!(f, ": {}", self.msg)
    }
}

impl std::error::Error for BuildError {}

pub fn build(modules: &[Module]) -> Result<Runtime, BuildError> {
    let mut components = Vec::new();
    let mut ids = HashSet::new();
    for module in modules {
        let error = |msg| BuildError::new(&module.path, None, msg);

        if !module.templates.is_empty() {
            return Err(error("templates not supported".to_owned()));
        }

        create_components(&module.components, None, &mut ids, &mut components).map_err(error)?;
    }

    let mut runtime = Runtime::new(components);
    for module in modules {
        set_properties(&mut runtime, &module.path, &module.components)?;
    }

    runtime.initialize();
    Ok(runtime)
}

fn create_components<'a>(
    specs: &'a [program::Component],
    parent: Option<(&str, &'static Type)>,
    ids: &mut HashSet<&'a str>,
    components: &mut Vec<Component>,
) -> Result<(), String> {
    for spec in specs {
        let id = spec.id.as_str();
        if !is_identifier(id) {
            return Err(format!("invalid Id {id:?}"));
        }

        if !ids.insert(id) {
            return Err(format!("duplicate Id {id:?}"));
        }

        let Some(&component_type) = TYPES.iter().find(|t| t.name == spec.r#type) else {
            return Err(format!("{id}: unknown Type {:?}", spec.r#type));
        };

        let component = match (component_type.parent, parent) {
            (None, None) => Component::new(id, component_type),
            (Some(expected), Some((parent_id, actual))) if std::ptr::eq(expected, actual) => {
                Component::with_parent(id, component_type, parent_id)
            }
            (Some(expected), _) => {
                return Err(format!(
                    "{id}: {} must be a child of {}",
                    component_type.name, expected.name
                ));
            }
            (None, Some(_)) => {
                return Err(format!("{id}: {} cannot be a child", component_type.name));
            }
        };

        components.push(component);
        create_components(&spec.children, Some((id, component_type)), ids, components)?;
    }

    Ok(())
}

fn set_properties(
    runtime: &mut Runtime,
    module_path: &Path,
    specs: &[program::Component],
) -> Result<(), BuildError> {
    for spec in specs {
        let mut fields: Vec<_> = spec.fields.iter().collect();
        fields.sort_by_key(|(name, value)| (value.line, name.as_str()));

        for (name, value) in fields {
            let path = format!("{}.{name}", spec.id);
            set_property(runtime, &path, value).map_err(|msg| {
                BuildError::new(module_path, Some(value.line), format!("{path}: {msg}"))
            })?;
        }

        set_properties(runtime, module_path, &spec.children)?;
    }

    Ok(())
}

fn set_property(runtime: &mut Runtime, path: &str, value: &program::Value) -> Result<(), String> {
    let schema = runtime.schema(path).ok_or("unknown property")?;
    match schema.kind {
        PropertyKind::Input | PropertyKind::Config => {}
        PropertyKind::Output => return Err("cannot set the value of an output".to_owned()),
        PropertyKind::State => return Err("cannot set the internal state".to_owned()),
    }

    let mut constant = match &value.data {
        Data::Expression(_) if schema.kind == PropertyKind::Config => {
            return Err("configuration cannot be an expression".to_owned());
        }
        Data::Expression(source) => {
            let expression = Expression::parse(source).map_err(|err| err.to_string())?;
            return runtime
                .bind(path, expression)
                .map_err(|err| err.to_string());
        }
        Data::Null => Value::Null,
        Data::Boolean(b) => Value::Bool(*b),
        Data::Integer(i) => Value::Int(*i),
        Data::Float(f) => Value::Real(*f),
        Data::String(s) => Value::String(s.clone().into()),
        Data::Array(_) | Data::Map(_) => return Err("invalid value".to_owned()),
    };

    constant = constant
        .convert(schema.data_type)
        .map_err(|err| err.to_string())?;
    runtime.set(path, constant);
    Ok(())
}

fn is_identifier(name: &str) -> bool {
    name.starts_with(|c: char| c.is_ascii_alphabetic() || c == '_')
        && name.chars().all(|c| c.is_ascii_alphanumeric() || c == '_')
}

#[cfg(test)]
mod tests {
    use super::*;

    fn build_source(source: &str) -> Result<Runtime, BuildError> {
        build(&[program::parse(Path::new("x.yaml"), source).unwrap()])
    }

    #[test]
    fn rejects_bad_programs() {
        let cases = [
            ("Templates: [{Name: x}]", "x.yaml: templates not supported"),
            (
                "Components: [{Id: x, Type: Value, Children: [{Id: y, Type: Value}]}]",
                "x.yaml: y: Value cannot be a child",
            ),
            (
                "Components: [{Id: x, Type: Value}, {Id: x, Type: Timer}]",
                r#"x.yaml: duplicate Id "x""#,
            ),
            (
                "Components: [{Id: x, Type: Missing}]",
                r#"x.yaml: x: unknown Type "Missing""#,
            ),
            (
                "Components: [{Id: x, Type: Timer, Typo: 1}]",
                "x.yaml:1: x.Typo: unknown property",
            ),
            (
                "Components: [{Id: x, Type: Timer, Active: true}]",
                "x.yaml:1: x.Active: cannot set the value of an output",
            ),
            (
                "Components: [{Id: x, Type: Timer, Duration: 120s}]",
                r#"x.yaml:1: x.Duration: Failed to convert String("120s") to Int (Unsupported conversion)"#,
            ),
            (
                "Components: [{Id: x, Type: Value, Value: !expr 'x.'}]",
                "x.yaml:1: x.Value: byte 2: expected name after '.'",
            ),
            (
                "Components: [{Id: x, Type: Value, Value: !expr 'false && missing.Value'}]",
                r#"x.yaml:1: x.Value: unknown reference "missing.Value""#,
            ),
        ];
        for (source, want) in cases {
            let Err(err) = build_source(source) else {
                panic!("{source:?} was accepted");
            };
            assert_eq!(err.to_string(), want, "{source:?}");
        }
    }
}

use std::collections::{BTreeMap, HashMap};

use saphyr::{LoadableYamlNode, MarkedYaml, Marker, Scalar, YamlData};

use super::*;

/// Internal error without the module name, so that it doesn't have to be passed through every parsing function. It's
/// converted to a [`ParserError`] at the top level, where the module is known.
struct Error {
    marker: Marker,
    msg: String,
}

impl Error {
    fn new(yaml: &MarkedYaml, msg: &str) -> Error {
        Error {
            marker: yaml.span.start,
            msg: msg.to_owned(),
        }
    }
}

pub fn parse_program(sources: &BTreeMap<String, String>) -> Result<Vec<Module>, ParserError> {
    sources
        .iter()
        .map(|(name, source)| parse_module(name, source))
        .collect()
}

pub fn parse_module(module: &str, source: &str) -> Result<Module, ParserError> {
    parse_module_inner(module, source).map_err(|err| ParserError {
        module: module.to_owned(),
        line: err.marker.line(),
        col: err.marker.col() + 1,
        msg: err.msg,
    })
}

fn parse_module_inner(name: &str, source: &str) -> Result<Module, Error> {
    let yaml = MarkedYaml::load_from_str(source).map_err(|err| Error {
        marker: *err.marker(),
        msg: err.info().to_owned(),
    })?;

    if yaml.is_empty() {
        return Err(Error {
            marker: Marker::new(0, 1, 0),
            msg: "No document in YAML file.".to_owned(),
        });
    } else if yaml.len() > 1 {
        return Err(Error::new(
            &yaml[1],
            "Multiple documents are not supported.",
        ));
    }

    let mapping = yaml[0]
        .data
        .as_mapping()
        .ok_or_else(|| Error::new(&yaml[0], "Mapping was expected."))?;

    let mut notes = None;
    let mut components = Vec::new();
    let mut templates = Vec::new();
    for (key, value) in mapping {
        let key_str = parse_key(key)?;
        match key_str.as_str() {
            "Notes" => notes = Some(parse_string(value)?),
            "Components" => components = parse_components(value)?,
            "Templates" => templates = parse_templates(value)?,
            _ => {
                return Err(Error::new(key, &format!("Unexpected key: {}", key_str)));
            }
        }
    }

    Ok(Module {
        name: name.to_owned(),
        notes,
        components,
        templates,
    })
}

fn parse_templates(yaml: &MarkedYaml) -> Result<Vec<Template>, Error> {
    let sequence = yaml
        .data
        .as_sequence()
        .ok_or_else(|| Error::new(yaml, "Sequence was expected."))?;

    sequence.iter().map(parse_template).collect()
}

fn parse_template(yaml: &MarkedYaml) -> Result<Template, Error> {
    let mapping = yaml
        .data
        .as_mapping()
        .ok_or_else(|| Error::new(yaml, "Mapping was expected."))?;

    let mut name = None;
    let mut notes = None;
    let mut children = Vec::new();
    for (key, value) in mapping {
        let key_str = parse_key(key)?;
        match key_str.as_str() {
            "Name" => name = Some(parse_string(value)?),
            "Notes" => notes = Some(parse_string(value)?),
            "Children" => children = parse_components(value)?,
            _ => return Err(Error::new(key, &format!("Unexpected key: {key_str}"))),
        }
    }

    Ok(Template {
        name: name.ok_or_else(|| Error::new(yaml, "Name is required."))?,
        notes,
        children,
    })
}

fn parse_components(yaml: &MarkedYaml) -> Result<Vec<Component>, Error> {
    let sequence = yaml
        .data
        .as_sequence()
        .ok_or_else(|| Error::new(yaml, "Sequence was expected."))?;

    sequence.iter().map(parse_component).collect()
}

fn parse_component(yaml: &MarkedYaml) -> Result<Component, Error> {
    let mapping = yaml
        .data
        .as_mapping()
        .ok_or_else(|| Error::new(yaml, "Mapping was expected."))?;

    let mut id = None;
    let mut r#type = None;
    let mut notes = None;
    let mut children = Vec::new();
    let mut fields = HashMap::new();
    for (key, value) in mapping {
        let key_str = parse_key(key)?;
        match key_str.as_str() {
            "Id" => id = Some(parse_string(value)?),
            "Type" => r#type = Some(parse_string(value)?),
            "Notes" => notes = Some(parse_string(value)?),
            "Children" => children = parse_components(value)?,
            _ => {
                fields.insert(key_str, parse_value(value)?);
            }
        }
    }

    Ok(Component {
        id: id.ok_or_else(|| Error::new(yaml, "Id is missing."))?,
        r#type: r#type.ok_or_else(|| Error::new(yaml, "Type is missing."))?,
        notes,
        children,
        fields,
    })
}

fn parse_value(yaml: &MarkedYaml) -> Result<Value, Error> {
    Ok(Value {
        data: parse_data(yaml)?,
        line: yaml.span.start.line(),
    })
}

fn parse_data(yaml: &MarkedYaml) -> Result<Data, Error> {
    match &yaml.data {
        YamlData::Value(scalar) => Ok(parse_scalar(scalar)),
        YamlData::Sequence(items) => {
            let values: Result<_, _> = items.iter().map(parse_value).collect();

            Ok(Data::Array(values?))
        }
        YamlData::Mapping(map) => {
            let entries: Result<_, _> = map
                .iter()
                .map(|(k, v)| Ok((parse_key(k)?, parse_value(v)?)))
                .collect();

            Ok(Data::Map(entries?))
        }
        YamlData::Tagged(tag, node) => {
            if tag.handle != "!" || tag.suffix != "expr" {
                return Err(Error::new(yaml, "Unsupported tag."));
            }

            parse_string(node).map(Data::Expression)
        }
        _ => Err(Error::new(yaml, "Unexpected.")),
    }
}

fn parse_string(yaml: &MarkedYaml) -> Result<String, Error> {
    let str = yaml
        .data
        .as_str()
        .ok_or_else(|| Error::new(yaml, "String was expected."))?;

    Ok(str.to_owned())
}

fn parse_key(yaml: &MarkedYaml) -> Result<String, Error> {
    let str = yaml
        .data
        .as_str()
        .ok_or_else(|| Error::new(yaml, "Non-string keys are not supported."))?;

    Ok(str.to_owned())
}

fn parse_scalar(scalar: &Scalar) -> Data {
    match scalar {
        Scalar::Null => Data::Null,
        Scalar::Boolean(bool) => Data::Boolean(*bool),
        Scalar::Integer(int) => Data::Integer(*int),
        Scalar::FloatingPoint(float) => Data::Float(float.into_inner()),
        Scalar::String(cow) => Data::String(cow.as_ref().to_owned()),
    }
}

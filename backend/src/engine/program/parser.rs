use std::collections::HashMap;
use std::path::Path;
use std::{fs, io};

use saphyr::{LoadableYamlNode, MarkedYaml, Scalar, YamlData};

use super::*;

pub fn load_dir(dir: &Path) -> Result<Vec<Module>, LoadError> {
    let entries = fs::read_dir(dir).map_err(|err| match err.kind() {
        io::ErrorKind::NotFound => LoadError::NotFound,
        _ => LoadError::Unknown(Box::new(err)),
    })?;

    let mut modules = Vec::new();
    for entry in entries {
        let path = entry?.path();
        let Some(ext) = path.extension() else {
            continue;
        };

        if ext != "yml" && ext != "yaml" {
            continue;
        }

        let data = fs::read_to_string(&path)?;
        let yaml = MarkedYaml::load_from_str(&data).map_err(|err| {
            LoadError::ParserError(
                path.clone(),
                ParserError {
                    line: err.marker().line(),
                    col: err.marker().col() + 1,
                    msg: err.info().to_owned(),
                },
            )
        })?;

        if yaml.is_empty() {
            return Err(LoadError::ParserError(
                path.clone(),
                ParserError {
                    line: 1,
                    col: 1,
                    msg: "No document in YAML file.".to_owned(),
                },
            ));
        } else if yaml.len() > 1 {
            return Err(LoadError::ParserError(
                path.clone(),
                ParserError::new(&yaml[1], "Multiple documents are not supported."),
            ));
        }

        let module = parse_module(&path, &yaml[0])
            .map_err(|err| LoadError::ParserError(path.clone(), err))?;
        modules.push(module);
    }

    Ok(modules)
}

fn parse_module(path: &Path, yaml: &MarkedYaml) -> Result<Module, ParserError> {
    let mapping = yaml
        .data
        .as_mapping()
        .ok_or_else(|| ParserError::new(yaml, "Mapping was expected."))?;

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
                return Err(ParserError::new(
                    key,
                    &format!("Unexpected key: {}", key_str),
                ));
            }
        }
    }

    Ok(Module {
        path: path.to_owned(),
        notes,
        components,
        templates,
    })
}

fn parse_templates(yaml: &MarkedYaml) -> Result<Vec<Template>, ParserError> {
    let sequence = yaml
        .data
        .as_sequence()
        .ok_or_else(|| ParserError::new(yaml, "Sequence was expected."))?;

    sequence.iter().map(parse_template).collect()
}

fn parse_template(yaml: &MarkedYaml) -> Result<Template, ParserError> {
    let mapping = yaml
        .data
        .as_mapping()
        .ok_or_else(|| ParserError::new(yaml, "Mapping was expected."))?;

    let mut name = None;
    let mut notes = None;
    let mut children = Vec::new();
    for (key, value) in mapping {
        let key_str = parse_key(key)?;
        match key_str.as_str() {
            "Name" => name = Some(parse_string(value)?),
            "Notes" => notes = Some(parse_string(value)?),
            "Children" => children = parse_components(value)?,
            _ => return Err(ParserError::new(key, &format!("Unexpected key: {key_str}"))),
        }
    }

    Ok(Template {
        name: name.ok_or_else(|| ParserError::new(yaml, "Name is required."))?,
        notes,
        children,
    })
}

fn parse_components(yaml: &MarkedYaml) -> Result<Vec<Component>, ParserError> {
    let sequence = yaml
        .data
        .as_sequence()
        .ok_or_else(|| ParserError::new(yaml, "Sequence was expected."))?;

    sequence.iter().map(parse_component).collect()
}

fn parse_component(yaml: &MarkedYaml) -> Result<Component, ParserError> {
    let mapping = yaml
        .data
        .as_mapping()
        .ok_or_else(|| ParserError::new(yaml, "Mapping was expected."))?;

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
        id: id.ok_or_else(|| ParserError::new(yaml, "Id is missing."))?,
        r#type: r#type.ok_or_else(|| ParserError::new(yaml, "Type is missing."))?,
        notes,
        children,
        fields,
    })
}

fn parse_value(yaml: &MarkedYaml) -> Result<Value, ParserError> {
    Ok(Value {
        data: parse_data(yaml)?,
        line: yaml.span.start.line(),
    })
}

fn parse_data(yaml: &MarkedYaml) -> Result<Data, ParserError> {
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
                return Err(ParserError::new(yaml, "Unsupported tag."));
            }

            parse_string(node).map(Data::Expression)
        }
        _ => Err(ParserError::new(yaml, "Unexpected.")),
    }
}

fn parse_string(yaml: &MarkedYaml) -> Result<String, ParserError> {
    let str = yaml
        .data
        .as_str()
        .ok_or_else(|| ParserError::new(yaml, "String was expected."))?;

    Ok(str.to_owned())
}

fn parse_key(yaml: &MarkedYaml) -> Result<String, ParserError> {
    let str = yaml
        .data
        .as_str()
        .ok_or_else(|| ParserError::new(yaml, "Non-string keys are not supported."))?;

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

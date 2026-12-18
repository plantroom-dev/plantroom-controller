pub struct Type {
    pub name: &'static str,
    pub description: &'static str,
    pub primary: Option<&'static PropertySchema>,
    pub new: fn() -> Box<dyn Instance>,
}

pub enum PropertyType {
    Any,
    Bool,
    Int,
    Real,
    String,
}

pub enum PropertyKind {
    Input,
    Output,
    Config,
}

pub struct PropertySchema {
    pub kind: PropertyKind,
    pub data_type: PropertyType,
    pub name: &'static str,
    pub description: &'static str,
}

#[derive(Clone, PartialEq, Debug)]
pub enum Value {
    Null,
    Bool(bool),
    Int(i64),
    Real(f64),
    String(String),
}

// --------------------------------------------------------------------------------------------------------------------
// Property
// --------------------------------------------------------------------------------------------------------------------

static EMPTY_STRING: &str = "";

pub struct Property {
    schema: &'static PropertySchema,
    original: Value,
    current: Value,
}

impl Property {
    pub fn new(schema: &'static PropertySchema) -> Property {
        Property {
            schema,
            original: Value::Null,
            current: Value::Null,
        }
    }

    pub fn with(mut self, value: Value) -> Property {
        self.original = value.clone();
        self.current = value;
        self
    }

    pub fn string(&self) -> &str {
        match &self.current {
            Value::String(string) => string,
            _ => EMPTY_STRING,
        }
    }

    pub fn bool(&self) -> bool {
        match &self.current {
            Value::Bool(bool) => *bool,
            _ => false,
        }
    }

    pub fn set_bool(&mut self, value: bool) -> &mut Property {
        self.current = Value::Bool(value);
        self
    }

    pub fn int(&self) -> i64 {
        match &self.current {
            Value::Int(int) => *int,
            _ => 0,
        }
    }

    pub fn set_int(&mut self, value: i64) {
        self.current = Value::Int(value);
    }

    pub fn get(&self) -> &Value {
        &self.current
    }

    pub fn set(&mut self, value: Value) {
        self.current = value;
    }

    pub fn changed(&self) -> bool {
        self.current != self.original
    }

    pub fn commit(&mut self) {
        self.original.clone_from(&self.current);
    }
}

// --------------------------------------------------------------------------------------------------------------------
// Instance
// --------------------------------------------------------------------------------------------------------------------

pub trait Instance {
    fn component_type(&self) -> &'static Type;
    fn properties(&self) -> Vec<&Property>;
    fn update(&mut self, t: i64) -> i64;
}

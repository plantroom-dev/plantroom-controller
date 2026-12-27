use super::*;

static EMPTY_STRING: &str = "";

pub struct Property {
    schema: &'static PropertySchema,

    // The value of the property at the last commit. Properties might go through transient states during expression
    // reevaluation and we don't want those transient states to trigger components.
    original: Value,
    current: Value,
}

impl Property {
    pub fn new(schema: &'static PropertySchema) -> Property {
        Property {
            schema,
            original: schema.default.clone(),
            current: schema.default.clone(),
        }
    }

    pub fn schema(&self) -> &'static PropertySchema {
        self.schema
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

    pub fn int(&self) -> i64 {
        match &self.current {
            Value::Int(int) => *int,
            _ => 0,
        }
    }

    pub fn is_null(&self) -> bool {
        matches!(self.current, Value::Null)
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

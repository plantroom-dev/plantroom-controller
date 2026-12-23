use super::*;

pub struct Component {
    id: String,
    component_type: &'static Type,
    parent: Option<String>,
}

impl Component {
    pub fn new(id: &str, component_type: &'static Type) -> Component {
        Component {
            id: id.to_owned(),
            component_type,
            parent: None,
        }
    }

    pub fn with_parent(id: &str, component_type: &'static Type, parent: &str) -> Component {
        Component {
            id: id.to_owned(),
            component_type,
            parent: Some(parent.to_owned()),
        }
    }

    pub fn id(&self) -> &str {
        &self.id
    }

    pub fn component_type(&self) -> &'static Type {
        self.component_type
    }

    pub fn parent(&self) -> Option<&str> {
        self.parent.as_deref()
    }
}

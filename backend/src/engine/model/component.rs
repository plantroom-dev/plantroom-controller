use super::*;

pub struct Component {
    id: String,
    component_type: &'static Type,
}

impl Component {
    pub fn new(id: &str, component_type: &'static Type) -> Component {
        Component {
            id: id.to_owned(),
            component_type,
        }
    }

    pub fn id(&self) -> &str {
        &self.id
    }

    pub fn component_type(&self) -> &'static Type {
        self.component_type
    }
}

use jiff::tz::TimeZone;

use super::*;

pub struct Context {
    pub now: i64,
    pub timezone: TimeZone,
}

/// A component type: a fixed list of property schemas and a stateless update function operating on them. All
/// component state lives in properties (see `PropertyKind::State`), so a component is fully described by its values.
pub struct Type {
    pub name: &'static str,
    pub description: &'static str,

    /// The only component type that can contain this component. Components without a parent type can only be placed at
    /// the top level.
    pub parent: Option<&'static Type>,

    /// The property a bare component reference (`Timer` instead of `Timer.Active`) refers to. Must be one of
    /// `properties`; it is matched by pointer identity, so schemas must be `static` items.
    pub primary: Option<&'static PropertySchema>,

    /// The component's properties. The order is the order of the slice passed to `update`.
    pub properties: &'static [&'static PropertySchema],

    pub initialize: Option<fn(properties: &mut [Property])>,

    /// Updates the component state. It considers property values, their changed flags and the advancement of time,
    /// and returns the timestamp the component will have to be updated again in the future. Any changed inputs will
    /// trigger an update immediately so the component can reevaluate its state.
    ///
    /// Returning `now` indicates that the component needs to be updated again immediately in a subsequent runtime
    /// step. This is useful for generating pulses. Returning `i64::MAX` indicates that the component does not need
    /// to be updated again unless an input property changes.
    pub update: fn(context: &Context, properties: &mut [Property]) -> i64,
}

impl Type {
    pub fn create_properties(&self) -> Vec<Property> {
        let mut properties = Vec::new();
        for schema in self.properties {
            properties.push(Property::new(schema));
        }

        properties
    }
}

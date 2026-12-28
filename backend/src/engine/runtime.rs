#![allow(dead_code)]

use std::collections::{HashMap, HashSet};
use std::fmt;
use std::ops::{Index, IndexMut, Range};

use jiff::tz::TimeZone;
use log::{info, warn};

use crate::engine::model::*;

use super::expr::Expression;

#[derive(Clone, PartialEq, Debug)]
pub enum RuntimeError {
    InvalidPath(String),
    NotAnOutput(String),
    SetFailed(String),
    DidNotConverge,
}

#[derive(Clone, PartialEq, Debug)]
pub enum BindError {
    UnknownProperty(String),
    UnknownReference(String),
    NotAnInput(String),
    AlreadyBound(String),
}

impl fmt::Display for BindError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            BindError::UnknownProperty(path) => write!(f, "unknown property {path:?}"),
            BindError::UnknownReference(path) => write!(f, "unknown reference {path:?}"),
            BindError::NotAnInput(path) => write!(f, "{path:?} is not an input"),
            BindError::AlreadyBound(path) => write!(f, "{path:?} already has an expression"),
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
struct ComponentIndex(usize);

impl<T> Index<ComponentIndex> for Vec<T> {
    type Output = T;

    fn index(&self, index: ComponentIndex) -> &T {
        &self[index.0]
    }
}

impl<T> IndexMut<ComponentIndex> for Vec<T> {
    fn index_mut(&mut self, index: ComponentIndex) -> &mut T {
        &mut self[index.0]
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
struct PropertyIndex(usize);

impl<T> Index<PropertyIndex> for Vec<T> {
    type Output = T;

    fn index(&self, index: PropertyIndex) -> &T {
        &self[index.0]
    }
}

impl<T> IndexMut<PropertyIndex> for Vec<T> {
    fn index_mut(&mut self, index: PropertyIndex) -> &mut T {
        &mut self[index.0]
    }
}

struct Binding {
    target: PropertyIndex,
    expression: Expression,
    inputs: Vec<PropertyIndex>,
}

struct ComponentInfo {
    properties: Range<usize>,
    scheduled: i64,
}

struct PropertyInfo {
    parent: ComponentIndex,
    path: String,
    binding: Option<usize>,
    dependents: Vec<usize>,
}

pub struct Runtime {
    components: Vec<Component>,
    component_info: Vec<ComponentInfo>,

    properties: Vec<Property>,
    property_info: Vec<PropertyInfo>,

    lookup: HashMap<String, PropertyIndex>,

    bindings: Vec<Binding>,
    dirty: HashSet<usize>,

    due: Vec<ComponentIndex>,
    /// Temporary storage for expression results, so that evaluation within an iteration is order-independent. Kept
    /// here to avoid allocation in each step.
    pending: Vec<(PropertyIndex, Value)>,

    /// The system timezone identified during initialization.
    timezone: TimeZone,
}

const MAX_ITERATIONS: usize = 100;

impl Runtime {
    pub fn new(components: Vec<Component>) -> Runtime {
        let mut component_info = Vec::with_capacity(components.len());
        let mut properties = Vec::new();
        let mut property_info = Vec::new();
        let mut lookup = HashMap::new();

        for (i, component) in components.iter().enumerate() {
            let component_index = ComponentIndex(i);
            let definition = component.component_type();
            let start = properties.len();

            for property in definition.create_properties() {
                let property_index = PropertyIndex(properties.len());
                let path = format!("{}.{}", component.id(), property.schema().name);

                lookup.insert(path.clone(), property_index);
                if definition
                    .primary
                    .is_some_and(|p| std::ptr::eq(p, property.schema()))
                {
                    lookup.insert(component.id().to_owned(), property_index);
                }

                properties.push(property);
                property_info.push(PropertyInfo {
                    parent: component_index,
                    path,
                    binding: None,
                    dependents: Vec::new(),
                });
            }

            component_info.push(ComponentInfo {
                properties: start..properties.len(),
                // We schedule all components so they will be updated immediately, even if they don't have a binding.
                scheduled: 0,
            });
        }

        let timezone = match TimeZone::try_system() {
            Ok(timezone) => {
                match timezone.iana_name() {
                    Some(name) => info!("System timezone: {}", name),
                    None => info!("System timezone: {:?}", timezone),
                }
                timezone
            }
            Err(err) => {
                warn!("Failed to identify system timezone: {}", err);
                TimeZone::UTC
            }
        };

        Runtime {
            components,
            component_info,
            properties,
            property_info,
            lookup,
            bindings: Vec::new(),
            dirty: HashSet::new(),
            due: Vec::new(),
            pending: Vec::new(),
            timezone,
        }
    }

    pub fn bind(&mut self, target: &str, expression: Expression) -> Result<(), BindError> {
        let property_index = *self
            .lookup
            .get(target)
            .ok_or_else(|| BindError::UnknownProperty(target.to_owned()))?;

        if self.properties[property_index].schema().kind != PropertyKind::Input {
            return Err(BindError::NotAnInput(target.to_owned()));
        }

        if self.property_info[property_index].binding.is_some() {
            return Err(BindError::AlreadyBound(target.to_owned()));
        }

        let mut inputs = Vec::new();
        for path in expression.dependencies() {
            let Some(&input) = self.lookup.get(path) else {
                return Err(BindError::UnknownReference(path.to_owned()));
            };

            inputs.push(input);
        }

        let binding_id = self.bindings.len();
        for &input in &inputs {
            let dependents = &mut self.property_info[input].dependents;
            if !dependents.contains(&binding_id) {
                dependents.push(binding_id);
            }
        }

        self.bindings.push(Binding {
            target: property_index,
            expression,
            inputs,
        });
        self.property_info[property_index].binding = Some(binding_id);
        self.dirty.insert(binding_id);
        Ok(())
    }

    /// I can't even find a meaningful description here, this feels like a hack.
    /// The goal was to implement the Default value for a Register, but Runtime simply doesn't have a place
    /// where it knows when all config properties are set and it can call the initializer.
    /// So this really seems out of place.
    pub fn initialize(&mut self) {
        for (component, info) in self.components.iter().zip(&self.component_info) {
            if let Some(initialize) = component.component_type().initialize {
                let properties = &mut self.properties[info.properties.clone()];
                initialize(properties);
            };
        }
    }

    pub fn apply(
        &mut self,
        now: i64,
        changes: &mut HashMap<String, Value>,
        input: HashMap<&str, Value>,
    ) -> (bool, Vec<RuntimeError>) {
        let mut errors = Vec::new();
        let mut changed = false;

        for (path, value) in input {
            let Some(&property_index) = self.lookup.get(path) else {
                errors.push(RuntimeError::InvalidPath(path.to_owned()));
                continue;
            };

            let property = &mut self.properties[property_index];
            if property.schema().kind != PropertyKind::Output {
                errors.push(RuntimeError::NotAnOutput(path.to_owned()));
                continue;
            }

            let value = value
                .convert(property.schema().data_type)
                .unwrap_or_else(|err| {
                    errors.push(RuntimeError::SetFailed(format!(
                        "Input error at {path}: {err}"
                    )));
                    Value::Null
                });

            property.set(value);
            if !property.changed() {
                continue;
            }

            // We reset the changed flag. Components don't need it for output properties and this way the changed flag
            // will clearly identify if an output property was changed by the component update.
            property.commit();

            let info = &self.property_info[property_index];
            changed = true;
            changes.insert(info.path.clone(), property.get().clone());
            self.component_info[info.parent].scheduled = now;
            self.dirty.extend(&info.dependents);
        }

        (changed, errors)
    }

    pub fn step(
        &mut self,
        now: i64,
        changes: &mut HashMap<String, Value>,
    ) -> (i64, Vec<RuntimeError>) {
        let mut errors = Vec::new();

        // We evaluate expressions repeatedly until they converge to a stable state. We want to make sure that longer
        // paths (e.g. through Values) are not delayed compared to shorter paths, otherwise the user would need to fight
        // race conditions and they might need to introduce unneeded Values just to fix timing issues.
        let mut iteration = 0;
        while !self.dirty.is_empty() {
            if iteration >= MAX_ITERATIONS {
                self.dirty.clear();
                errors.push(RuntimeError::DidNotConverge);
                break;
            }
            iteration += 1;

            // Evaluate all dirty expressions first, so the evaluation is independent of order.
            for &b in &self.dirty {
                let binding = &self.bindings[b];
                let value = binding
                    .expression
                    .eval(|i| self.properties[binding.inputs[i]].get());
                self.pending.push((binding.target, value));
            }
            self.dirty.clear();

            // Apply pending expression results.
            for (property_index, value) in self.pending.drain(..) {
                let property = &mut self.properties[property_index];
                let value = value
                    .convert(property.schema().data_type)
                    .unwrap_or_else(|err| {
                        errors.push(RuntimeError::SetFailed(format!(
                            "Expression error at {}: {}",
                            self.property_info[property_index].path, err
                        )));
                        Value::Null
                    });

                // We're not relying on the changed flag here, because a recursive expression flips it to true and then
                // it has to reevaluate itself again. We have to check if the value changes in this iteration, otherwise
                // we would keep iterating over the same expression even if its value no longer changes.
                if *property.get() == value {
                    continue;
                }

                property.set(value);
                let info = &self.property_info[property_index];
                self.component_info[info.parent].scheduled = now;
                self.dirty.extend(&info.dependents);
            }
        }

        // Find due components.
        self.due.clear();
        self.due.extend(
            self.component_info
                .iter()
                .enumerate()
                .filter(|(_, info)| info.scheduled <= now)
                .map(|(i, _)| ComponentIndex(i)),
        );

        // Update components.
        let context = Context {
            now,
            timezone: self.timezone.clone(),
        };
        for &component_index in &self.due {
            let info = &mut self.component_info[component_index];
            let definition = self.components[component_index].component_type();
            info.scheduled =
                (definition.update)(&context, &mut self.properties[info.properties.clone()]);

            for i in info.properties.clone() {
                let property_index = PropertyIndex(i);
                let property = &mut self.properties[property_index];
                if !property.changed() {
                    continue;
                }

                // Expressions update inputs, components update outputs and state. We collect all of them to publish
                // the changed values, but we only need to mark dependent expressions of outputs and state. Inputs were
                // completely handled in the expression phase.
                property.commit();
                let info = &self.property_info[property_index];
                changes.insert(info.path.clone(), property.get().clone());

                if property.schema().kind != PropertyKind::Input {
                    self.dirty.extend(&info.dependents);
                }
            }
        }

        // If there are dirty bindings, we return `now` to continue the update loop, otherwise the earliest scheduled
        // update.
        let next = if self.dirty.is_empty() {
            self.component_info
                .iter()
                .map(|info| info.scheduled)
                .min()
                .unwrap_or(i64::MAX)
        } else {
            now
        };

        (next, errors)
    }

    pub fn components(&self) -> impl Iterator<Item = (&Component, &[Property])> {
        self.components
            .iter()
            .zip(&self.component_info)
            .map(|(component, info)| (component, &self.properties[info.properties.clone()]))
    }

    pub fn schema(&self, path: &str) -> Option<&'static PropertySchema> {
        self.lookup
            .get(path)
            .map(|&property_index| self.properties[property_index].schema())
    }

    pub fn get(&self, path: &str) -> Option<&Value> {
        self.lookup
            .get(path)
            .map(|&property_index| self.properties[property_index].get())
    }

    pub fn set(&mut self, path: &str, value: Value) {
        if let Some(&property_index) = self.lookup.get(path) {
            self.properties[property_index].set(value);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::engine::component::*;

    #[test]
    fn pump_trace() {
        let mut runtime = Runtime::new(vec![
            Component::new("Button", &BUTTON_TYPE),
            Component::new("Timer", &TIMER_TYPE),
            Component::new("Relay", &VALUE_TYPE),
        ]);
        runtime.set("Timer.Duration", Value::Int(120_000));
        runtime
            .bind("Timer.Start", Expression::parse("Button").unwrap())
            .unwrap();
        runtime
            .bind("Relay.Value", Expression::parse("Timer").unwrap())
            .unwrap();

        let mut changes = HashMap::new();

        let steps = [
            (0, false, [false, false, false]),
            (0, true, [false, true, false]),
            (0, false, [false, true, true]),
            (120_000, false, [false, false, true]),
            (120_000, false, [false, false, false]),
        ];
        for (i, (now, press, want)) in steps.into_iter().enumerate() {
            if press {
                runtime.apply(
                    now,
                    &mut changes,
                    HashMap::from([("Button", Value::Bool(true))]),
                );
            }

            runtime.step(now, &mut changes);
            let got = [
                runtime.get("Button.Pressed").unwrap(),
                runtime.get("Timer.Active").unwrap(),
                runtime.get("Relay.Value").unwrap(),
            ];
            assert_eq!(got, want, "step {i}");
        }
    }

    #[test]
    fn expressions_sample_together() {
        let mut runtime = Runtime::new(vec![
            Component::new("Source", &TOGGLE_TYPE),
            Component::new("Mirror", &VALUE_TYPE),
            Component::new("Detector", &CHANGE_DETECTOR_TYPE),
        ]);

        runtime
            .bind("Mirror.Value", Expression::parse("Source").unwrap())
            .unwrap();
        runtime
            .bind("Detector.Input", Expression::parse("Mirror").unwrap())
            .unwrap();

        let steps = [
            // First step registers a change because the change detector input goes from `null` to `false`.
            (None, [false, false, false, true]),
            (None, [false, false, false, false]),
            (Some(true), [true, true, true, true]),
            (None, [true, true, true, false]),
            (Some(false), [false, false, false, true]),
            (None, [false, false, false, false]),
        ];
        for (input, want) in steps.into_iter() {
            if let Some(input) = input {
                runtime.apply(
                    0,
                    &mut HashMap::new(),
                    HashMap::from([("Source", Value::Bool(input))]),
                );
            }

            runtime.step(0, &mut HashMap::new());
            assert_eq!(runtime.get("Source.Output").unwrap(), want[0]);
            assert_eq!(runtime.get("Mirror.Value").unwrap(), want[1]);
            assert_eq!(runtime.get("Detector.Input").unwrap(), want[2]);
            assert_eq!(runtime.get("Detector.Output").unwrap(), want[3]);
        }
    }

    #[test]
    fn expression_chain() {
        let mut runtime = Runtime::new(vec![
            Component::new("A", &VALUE_TYPE),
            Component::new("B", &VALUE_TYPE),
            Component::new("C", &VALUE_TYPE),
        ]);
        runtime
            .bind("A.Value", Expression::parse("1").unwrap())
            .unwrap();
        runtime
            .bind("B.Value", Expression::parse("A").unwrap())
            .unwrap();
        runtime
            .bind("C.Value", Expression::parse("B").unwrap())
            .unwrap();

        // Chains of expressions are evaluated in a single step.
        runtime.step(0, &mut HashMap::new());
        assert_eq!(runtime.get("C.Value").unwrap(), 1);
    }

    #[test]
    fn recursive_expression() {
        let mut runtime = Runtime::new(vec![Component::new("A", &VALUE_TYPE)]);
        runtime
            .bind("A.Value", Expression::parse("A == null ? 1 : A").unwrap())
            .unwrap();

        // Converging recursive expressions are evaluated without infinite loops.
        let (_, errors) = runtime.step(0, &mut HashMap::new());
        assert_eq!(errors.len(), 0);
        assert_eq!(runtime.get("A.Value").unwrap(), 1);
    }

    #[test]
    fn diverging_expression_is_disabled() {
        let mut runtime = Runtime::new(vec![Component::new("A", &VALUE_TYPE)]);
        runtime
            .bind(
                "A.Value",
                Expression::parse("A == null ? 1 : A + 1").unwrap(),
            )
            .unwrap();

        // The first step stops after 100 iterations and returns a runtime error.
        let (_, errors) = runtime.step(0, &mut HashMap::new());
        assert_eq!(errors, vec![RuntimeError::DidNotConverge]);
        assert_eq!(runtime.get("A.Value").unwrap(), 100);

        // Following steps should not reevaluate the diverging expression.
        let (_, errors) = runtime.step(0, &mut HashMap::new());
        assert_eq!(errors.len(), 0);
        assert_eq!(runtime.get("A.Value").unwrap(), 100);
    }

    #[test]
    fn transient_changes_should_not_set_changed() {
        let mut runtime = Runtime::new(vec![
            Component::new("Toggle", &TOGGLE_TYPE),
            Component::new("Value", &VALUE_TYPE),
            Component::new("ChangeDetector", &CHANGE_DETECTOR_TYPE),
        ]);

        runtime
            .bind("Value.Value", Expression::parse("Toggle").unwrap())
            .unwrap();
        runtime
            .bind(
                "ChangeDetector.Input",
                Expression::parse("Toggle == Value").unwrap(),
            )
            .unwrap();

        runtime.step(0, &mut HashMap::new()); // We make sure everything is initialized and settled

        // Transient changes during expression evaluation should not set the changed flag, they should be invisible to
        // components. This setup needs to evaluate the expressions in two iterations. At the end of the first
        // iteration, Toggle is not equal to Value, so the ChangeDetector Input becomes false, then at the end of the
        // second iteration it becomes true again. The change detector should not be aware of this transient state and
        // it shouldn't be triggered.
        runtime.apply(
            0,
            &mut HashMap::new(),
            HashMap::from([("Toggle.Output", Value::Bool(true))]),
        );
        runtime.step(0, &mut HashMap::new());
        assert_eq!(runtime.get("ChangeDetector.Output").unwrap(), false)
    }
}

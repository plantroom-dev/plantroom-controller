use crate::engine::model::*;

pub static TIMER_TYPE: Type = Type {
    name: "Timer",
    description: "A countdown timer that can be used to implement delays or timeouts.",
    parent: None,
    primary: Some(&TIMER_ACTIVE),
    properties: &[
        &TIMER_DURATION,
        &TIMER_START,
        &TIMER_RESET,
        &TIMER_ACTIVE,
        &TIMER_COMPLETE_AT,
    ],
    initialize: None,
    update,
};

pub static TIMER_DURATION: PropertySchema = PropertySchema {
    name: "Duration",
    description: "Countdown duration in milliseconds. Read when the timer starts or restarts.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Int,
    default: Value::Null,
};

pub static TIMER_START: PropertySchema = PropertySchema {
    name: "Start",
    description: "Starts the timer when when it changes to `true`. If `Restartable` is set, repeated start signals will restart the timer, otherwise they are ignored until the countdown is completed.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Bool,
    default: Value::Null,
};

pub static TIMER_RESET: PropertySchema = PropertySchema {
    name: "Reset",
    description: "Stops the timer and keeps it from starting while true.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Bool,
    default: Value::Null,
};

pub static TIMER_ACTIVE: PropertySchema = PropertySchema {
    name: "Active",
    description: "It's `true` while the timer is running, otherwise it's `false`.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Bool,
    default: Value::Bool(false),
};

pub static TIMER_COMPLETE_AT: PropertySchema = PropertySchema {
    name: "CompleteAt",
    description: "Timestamp when the running countdown completes, `null` while the timer is not running.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Int,
    default: Value::Null,
};

fn update(context: &Context, properties: &mut [Property]) -> i64 {
    let [duration, start, reset, active, complete_at] = properties else {
        unreachable!()
    };

    if reset.bool() {
        active.set(Value::Bool(false));
        complete_at.set(Value::Null);
    } else if start.bool() && start.changed() {
        active.set(Value::Bool(true));
        complete_at.set(Value::Int(context.now + duration.int()));
    } else if active.bool() && context.now >= complete_at.int() {
        active.set(Value::Bool(false));
        complete_at.set(Value::Null);
    }

    match complete_at.get() {
        Value::Int(t) => *t,
        _ => i64::MAX,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::engine::runtime::Runtime;
    use std::collections::HashMap;

    #[test]
    fn test() {
        let mut runtime = Runtime::new(vec![Component::new("Timer", &TIMER_TYPE)]);
        runtime.set("Timer.Duration", Value::Int(1000));
        runtime.set("Timer.Start", Value::Bool(true));

        let (mut next, _) = runtime.step(0, &mut HashMap::new());

        assert_eq!(1000, next);
        assert_eq!(Value::Bool(true), *runtime.get("Timer.Active").unwrap());
        assert_eq!(Value::Int(1000), *runtime.get("Timer.CompleteAt").unwrap());

        (next, _) = runtime.step(next, &mut HashMap::new());

        assert_eq!(i64::MAX, next);
        assert_eq!(Value::Bool(false), *runtime.get("Timer.Active").unwrap());
        assert_eq!(Value::Null, *runtime.get("Timer.CompleteAt").unwrap());
    }
}

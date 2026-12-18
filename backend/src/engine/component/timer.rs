use super::*;

static TIMER_TYPE: &Type = &Type {
    name: "Timer",
    description: "A countdown timer that can be used to implement delays or timeouts.",
    primary: Some(TIMER_ACTIVE),
    new: || -> Box<dyn Instance> { Box::new(Timer::new()) },
};

static TIMER_DURATION: &PropertySchema = &PropertySchema {
    name: "Duration",
    description: "Countdown duration in milliseconds. Read when the timer starts or restarts.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Int,
};

static TIMER_START: &PropertySchema = &PropertySchema {
    name: "Start",
    description: "Starts the timer when when it changes to `true`. If `Restartable` is set, repeated start signals will restart the timer, otherwise they are ignored until the countdown is completed.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Bool,
};

static TIMER_RESET: &PropertySchema = &PropertySchema {
    name: "Reset",
    description: "Stops the timer and keeps it from starting while true.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Bool,
};

static TIMER_ACTIVE: &PropertySchema = &PropertySchema {
    name: "Active",
    description: "It's `true` while the timer is running, otherwise it's `false`.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Bool,
};

pub struct Timer {
    duration: Property,
    start: Property,
    reset: Property,
    active: Property,

    complete_at: i64,
}

impl Timer {
    fn new() -> Timer {
        Timer {
            duration: Property::new(TIMER_DURATION),
            start: Property::new(TIMER_START),
            reset: Property::new(TIMER_RESET),
            active: Property::new(TIMER_ACTIVE).with(Value::Bool(false)),
            complete_at: i64::MAX,
        }
    }
}

impl Instance for Timer {
    fn component_type(&self) -> &'static Type {
        TIMER_TYPE
    }

    fn properties(&self) -> Vec<&Property> {
        vec![&self.duration, &self.start, &self.reset, &self.active]
    }

    fn update(&mut self, t: i64) -> i64 {
        if self.reset.bool() {
            self.active.set(Value::Bool(false));
            self.complete_at = i64::MAX;
        } else if self.start.bool() && self.start.changed() {
            self.active.set(Value::Bool(true));
            self.complete_at = t + self.duration.int();
        } else if self.active.bool() && t >= self.complete_at {
            self.active.set(Value::Bool(false));
            self.complete_at = i64::MAX;
        }

        self.complete_at
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test() {
        let mut timer = Timer::new();
        timer.duration.set(Value::Int(1000));
        timer.start.set(Value::Bool(true));

        let mut next = timer.update(0);

        timer.start.commit();

        assert_eq!(1000, next);
        assert_eq!(Value::Bool(true), *timer.active.get());

        next = timer.update(next);

        assert_eq!(i64::MAX, next);
        assert_eq!(Value::Bool(false), *timer.active.get());
    }
}

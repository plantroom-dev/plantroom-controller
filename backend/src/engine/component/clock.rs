use jiff::Timestamp;

use crate::engine::model::*;

pub static CLOCK_TYPE: Type = Type {
    name: "Clock",
    description: "A clock that can be used to read the local time and to generate a tick at a fixed interval.",
    parent: None,
    primary: Some(&CLOCK_TICK),
    properties: &[
        &CLOCK_INTERVAL,
        &CLOCK_OFFSET,
        &CLOCK_LAST_UPDATE,
        &CLOCK_NEXT_UPDATE,
        &CLOCK_TICK,
        &CLOCK_MILLISECOND,
        &CLOCK_SECOND,
        &CLOCK_MINUTE,
        &CLOCK_HOUR,
        &CLOCK_DAY,
        &CLOCK_DAY_OF_WEEK,
        &CLOCK_MONTH,
        &CLOCK_YEAR,
    ],
    initialize: None,
    update,
};

pub static CLOCK_INTERVAL: PropertySchema = PropertySchema {
    name: "Interval",
    description: "The interval at which the clock produces a tick and updates the outputs.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Int,
    default: Value::Int(60000),
};

pub static CLOCK_OFFSET: PropertySchema = PropertySchema {
    name: "Offset",
    description: "The ticks can be shifted in time by this amount. For example adding 30 seconds to a 1 minute interval will generate the ticks at the 30th second of each minute.",
    kind: PropertyKind::Input,
    data_type: PropertyType::Int,
    default: Value::Int(0),
};

pub static CLOCK_LAST_UPDATE: PropertySchema = PropertySchema {
    name: "LastUpdate",
    description: "The timestamp of the last update. `null` until the first update.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Int,
    default: Value::Null,
};

pub static CLOCK_NEXT_UPDATE: PropertySchema = PropertySchema {
    name: "NextUpdate",
    description: "The timestamp of the next update based on the `Interval` and the `Offset` properties.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Int,
    default: Value::Null,
};

pub static CLOCK_TICK: PropertySchema = PropertySchema {
    name: "Tick",
    description: "Becomes `true` for one step after each tick.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Bool,
    default: Value::Bool(false),
};

pub static CLOCK_MILLISECOND: PropertySchema = PropertySchema {
    name: "Millisecond",
    description: "The millisecond part of the time from 0 to 999. `null` until the first update.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Int,
    default: Value::Null,
};

pub static CLOCK_SECOND: PropertySchema = PropertySchema {
    name: "Second",
    description: "The second part of the time from 0 to 59. `null` until the first update.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Int,
    default: Value::Null,
};

pub static CLOCK_MINUTE: PropertySchema = PropertySchema {
    name: "Minute",
    description: "The minute part of the time from 0 to 59. `null` until the first update.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Int,
    default: Value::Null,
};

pub static CLOCK_HOUR: PropertySchema = PropertySchema {
    name: "Hour",
    description: "The hour part of the time from 0 to 23. `null` until the first update.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Int,
    default: Value::Null,
};

pub static CLOCK_DAY: PropertySchema = PropertySchema {
    name: "Day",
    description: "The day of the date from 1 to 31. `null` until the first update.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Int,
    default: Value::Null,
};

pub static CLOCK_DAY_OF_WEEK: PropertySchema = PropertySchema {
    name: "DayOfWeek",
    description: "The day of the week from 1 as Monday to 7 as Sunday. `null` until the first update.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Int,
    default: Value::Null,
};

pub static CLOCK_MONTH: PropertySchema = PropertySchema {
    name: "Month",
    description: "The month of the date from 1 as January and 12 as December. `null` until the first update.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Int,
    default: Value::Null,
};

pub static CLOCK_YEAR: PropertySchema = PropertySchema {
    name: "Year",
    description: "The year of the date. `null` until the first update.",
    kind: PropertyKind::Output,
    data_type: PropertyType::Int,
    default: Value::Null,
};

fn update(context: &Context, properties: &mut [Property]) -> i64 {
    let [
        interval,
        offset,
        last_update,
        next_update,
        tick,
        millisecond,
        second,
        minute,
        hour,
        day,
        day_of_the_week,
        month,
        year,
    ] = properties
    else {
        unreachable!()
    };

    if last_update.is_null() || interval.changed() || offset.changed() {
        let int = interval.int();
        if int <= 0 {
            // We disable the clock with an invalid interval.
            tick.set(Value::Bool(false));
            next_update.set(Value::Null);
            return i64::MAX;
        }

        let off = offset.int();
        let next = context.now + (off - context.now).rem_euclid(int);
        next_update.set(Value::Int(next));
    }

    if tick.bool() {
        tick.set(Value::Bool(false));
        return next_update.int();
    }

    if next_update.int() == context.now {
        last_update.set(Value::Int(context.now));
        next_update.set(Value::Int(context.now + interval.int()));
        tick.set(Value::Bool(true));

        let ts = Timestamp::from_millisecond(context.now).unwrap();
        let dt = ts.to_zoned_datetime(context.timezone.clone()).datetime();

        millisecond.set(Value::Int(dt.millisecond() as i64));
        second.set(Value::Int(dt.second() as i64));
        minute.set(Value::Int(dt.minute() as i64));
        hour.set(Value::Int(dt.hour() as i64));
        day.set(Value::Int(dt.day() as i64));
        day_of_the_week.set(Value::Int(dt.weekday().to_monday_one_offset() as i64));
        month.set(Value::Int(dt.month() as i64));
        year.set(Value::Int(dt.year() as i64));

        // We schedule a subsequent update instantly to turn the tick off.
        return context.now;
    }

    next_update.int()
}

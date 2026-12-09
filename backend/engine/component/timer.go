package component

import "math"

var timerType = Type{
	Name:        "Timer",
	Description: "A countdown timer that can be used to implement delays or timeouts.",
	Primary:     &timerActive,
	New:         func() Instance { return NewTimer() },
}

var timerDuration = PropertySchema{
	Name:        "Duration",
	Description: "Countdown duration in milliseconds. Read when the timer starts or restarts.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeInt,
}

var timerStart = PropertySchema{
	Name:        "Start",
	Description: "Starts the timer when when it changes to `true`. If `Restartable` is set, repeated start signals will restart the timer, otherwise they are ignored until the countdown is completed.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeBool,
}

var timerReset = PropertySchema{
	Name:        "Reset",
	Description: "Stops the timer and keeps it from starting while true.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeBool,
}

var timerActive = PropertySchema{
	Name:        "Active",
	Description: "It's `true` while the timer is running, otherwise it's `false`.",
	Kind:        PropertyKindOutput,
	Type:        PropertyTypeBool,
}

func NewTimer() *timer {
	return &timer{
		Duration:   Property{Schema: &timerDuration},
		Start:      Property{Schema: &timerStart},
		Reset:      Property{Schema: &timerReset},
		Active:     Property{Schema: &timerActive, value: false},
		completeAt: math.MaxInt64,
	}
}

var _ Instance = (*timer)(nil)

type timer struct {
	Duration Property
	Start    Property
	Reset    Property
	Active   Property

	completeAt int64
}

func (t *timer) Type() *Type {
	return &timerType
}

func (t *timer) GetProperties() []*Property {
	return []*Property{&t.Duration, &t.Start, &t.Reset, &t.Active}
}

func (t *timer) Initialize() {}

func (t *timer) Update(now int64) int64 {
	if t.Reset.Bool() {
		t.Active.Set(false)
		t.completeAt = math.MaxInt64
	} else if t.Start.Bool() && t.Start.Changed() {
		t.Active.Set(true)
		t.completeAt = now + int64(t.Duration.Int())
	} else if t.Active.Bool() {
		if now >= t.completeAt {
			t.Active.Set(false)
			t.completeAt = math.MaxInt64
		}
	}

	return t.completeAt
}

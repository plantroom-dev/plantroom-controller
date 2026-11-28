package model

var timerDefinition = EntityDefinition{
	Name:        "Timer",
	Description: "A countdown timer that can be used to implement delays or timeouts.",
	Primary:     &timerActive,
	New:         func() Entity { return NewTimer() },
}

var timerDuration = PropertyDefinition{
	Name:        "Duration",
	Description: "Countdown duration in milliseconds. Read when the timer starts or restarts.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeInt,
}

var timerStart = PropertyDefinition{
	Name:        "Start",
	Description: "Starts the timer when when it changes to `true`. If `Restartable` is set, repeated start signals will restart the timer, otherwise they are ignored until the countdown is completed.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeBool,
}

var timerRestartable = PropertyDefinition{
	Name:        "Restartable",
	Description: "Allows the `Start` signal to restart an already running timer.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeBool,
}

var timerActive = PropertyDefinition{
	Name:        "Active",
	Description: "It's `true` while the timer is running, otherwise it's `false`.",
	Kind:        PropertyKindOutput,
	Type:        PropertyTypeBool,
}

func NewTimer() *timer {
	return &timer{
		Duration:    Property{Definition: &timerDuration},
		Start:       Property{Definition: &timerStart},
		Restartable: Property{Definition: &timerRestartable},
		Active:      Property{Definition: &timerActive},
	}
}

var _ Entity = (*timer)(nil)

type timer struct {
	Duration    Property
	Start       Property
	Restartable Property
	Active      Property

	remaining int
}

func (t *timer) Definition() *EntityDefinition {
	return &timerDefinition
}

func (t *timer) GetProperties() []*Property {
	return []*Property{&t.Duration, &t.Start, &t.Restartable, &t.Active}
}

func (t *timer) Update(dt int) {
	if t.Start.Bool() && t.Start.Changed && (!t.Active.Bool() || t.Restartable.Bool()) {
		t.Active.Set(true)
		t.remaining = t.Duration.Int()
	} else if t.Active.Bool() {
		t.remaining -= dt
		if t.remaining <= 0 {
			t.remaining = 0
			t.Active.Set(false)
		}
	}
}

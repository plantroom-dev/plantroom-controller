package model

var timerDuration = PropertyDefinition{
	Name: "Duration",
	Kind: PropertyKindInput,
	Type: PropertyTypeInt,
}

var timerStart = PropertyDefinition{
	Name: "Start",
	Kind: PropertyKindInput,
	Type: PropertyTypeBool,
}

var timerRestartable = PropertyDefinition{
	Name: "Restartable",
	Kind: PropertyKindInput,
	Type: PropertyTypeBool,
}

var timerActive = PropertyDefinition{
	Name: "Active",
	Kind: PropertyKindOutput,
	Type: PropertyTypeBool,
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

func (t *timer) GetProperties() []*Property {
	return []*Property{&t.Duration, &t.Start, &t.Restartable, &t.Active}
}

func (t *timer) Update(dt int) {
	if t.Start.Bool() && (!t.Active.Bool() || t.Restartable.Bool()) {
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

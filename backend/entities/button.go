package entities

import "time"

var buttonPressed = PropertyDefinition{
	Name: "Pressed",
	Kind: PropertyKindOutput,
	Type: PropertyTypeBool,
}

func NewButton() *button {
	return &button{
		Pressed: Property{Definition: &buttonPressed},
	}
}

var _ Entity = (*button)(nil)

type button struct {
	Pressed Property
}

func (b *button) GetProperties() []*Property {
	return []*Property{&b.Pressed}
}

func (b *button) Update(dt time.Duration) {
	// The pressed property will be set by external input, we have to set it back so the pressed property is true only
	// for a tick.
	if b.Pressed.Bool() {
		b.Pressed.Value = false
	}
}

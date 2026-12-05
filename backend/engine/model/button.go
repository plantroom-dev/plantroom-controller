package model

import "math"

var buttonDefinition = EntityDefinition{
	Name:        "Button",
	Description: "Creates a button on the dashboard that the user can interact with. It outputs `true` for one step to indicate a button press.",
	Primary:     &buttonPressed,
	New:         func() Entity { return NewButton() },
}

var buttonLabel = PropertyDefinition{
	Name:        "Label",
	Description: "The label of the button on the dashboard. The id of the entity will be used if the label is not specified.",
	Kind:        PropertyKindConfig,
	Type:        PropertyTypeString,
}

var buttonPressed = PropertyDefinition{
	Name:        "Pressed",
	Description: "Becomes `true` for one step after a button click, otherwise it's `false`.",
	Kind:        PropertyKindOutput,
	Type:        PropertyTypeBool,
}

func NewButton() *button {
	return &button{
		Label:   Property{Definition: &buttonLabel},
		Pressed: Property{Definition: &buttonPressed, value: false},
	}
}

var _ Entity = (*button)(nil)

type button struct {
	Label   Property
	Pressed Property
}

func (b *button) Definition() *EntityDefinition {
	return &buttonDefinition
}

func (b *button) GetProperties() []*Property {
	return []*Property{&b.Pressed, &b.Label}
}

func (b *button) Update(now int64) int64 {
	// The pressed property will be set by external input, we have to set it back so the pressed property is true only
	// for a step.
	if b.Pressed.Bool() {
		b.Pressed.Set(false)
	}

	return math.MaxInt64
}

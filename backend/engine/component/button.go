package component

import "math"

var buttonType = Type{
	Name:        "Button",
	Description: "Creates a button on the dashboard that the user can interact with. It outputs `true` for one step to indicate a button press.",
	Primary:     &buttonPressed,
	New:         func() Instance { return NewButton() },
}

var buttonLabel = PropertySchema{
	Name:        "Label",
	Description: "The label of the button on the dashboard. The id of the component will be used if the label is not specified.",
	Kind:        PropertyKindConfig,
	Type:        PropertyTypeString,
}

var buttonPressed = PropertySchema{
	Name:        "Pressed",
	Description: "Becomes `true` for one step after a button click, otherwise it's `false`.",
	Kind:        PropertyKindOutput,
	Type:        PropertyTypeBool,
}

func NewButton() *button {
	return &button{
		Label:   Property{Schema: &buttonLabel},
		Pressed: Property{Schema: &buttonPressed, value: false},
	}
}

var _ Instance = (*button)(nil)

type button struct {
	Label   Property
	Pressed Property
}

func (b *button) Type() *Type {
	return &buttonType
}

func (b *button) GetProperties() []*Property {
	return []*Property{&b.Pressed, &b.Label}
}

func (b *button) Initialize() {}

func (b *button) Update(now int64) int64 {
	// The pressed property will be set by external input, we have to set it back so the pressed property is true only
	// for a step.
	if b.Pressed.Bool() {
		b.Pressed.Set(false)
	}

	return math.MaxInt64
}

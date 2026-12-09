package component

import "math"

var (
	ToggleType = &Type{
		Name:        "Toggle",
		Description: "A simple toggle that can be switched on and off.",
		Primary:     ToggleOutput,
		New:         func() Instance { return NewToggle() },
	}

	ToggleLabel = &PropertySchema{
		Name:        "Label",
		Description: "The label of the toggle on the dashboard. The id of the component will be used if the label is not specified.",
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeString,
	}

	ToggleInput = &PropertySchema{
		Name:        "Input",
		Description: "Updates the state of the toggle when set to `true`.",
		Kind:        PropertyKindInput,
		Type:        PropertyTypeBool,
	}

	ToggleOutput = &PropertySchema{
		Name:        "Output",
		Description: "Becomes `true` the toggle is switched on, otherwise it's `false`.",
		Kind:        PropertyKindOutput,
		Type:        PropertyTypeBool,
	}
)

func NewToggle() *toggle {
	return &toggle{
		Label:  Property{Schema: ToggleLabel},
		Input:  Property{Schema: ToggleInput},
		Output: Property{Schema: ToggleOutput, value: false},
	}
}

var _ Instance = (*toggle)(nil)

type toggle struct {
	Label  Property
	Input  Property
	Output Property
}

func (s *toggle) Type() *Type {
	return ToggleType
}

func (s *toggle) Properties() []*Property {
	return []*Property{&s.Label, &s.Input, &s.Output}
}

func (s *toggle) Initialize() {}

func (s *toggle) Update(now int64) int64 {
	if s.Input.Changed() && s.Input.Value() != nil {
		s.Output.Set(s.Input.Bool())
	}

	return math.MaxInt64
}

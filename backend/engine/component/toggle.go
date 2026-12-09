package component

import "math"

var toggleType = Type{
	Name:        "Toggle",
	Description: "A simple toggle that can be switched on and off.",
	Primary:     &toggleOutput,
	New:         func() Instance { return NewToggle() },
}

var toggleLabel = PropertySchema{
	Name:        "Label",
	Description: "The label of the toggle on the dashboard. The id of the component will be used if the label is not specified.",
	Kind:        PropertyKindConfig,
	Type:        PropertyTypeString,
}

var toggleInput = PropertySchema{
	Name:        "Input",
	Description: "Updates the state of the toggle when set to `true`.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeBool,
}

var toggleOutput = PropertySchema{
	Name:        "Output",
	Description: "Becomes `true` the toggle is switched on, otherwise it's `false`.",
	Kind:        PropertyKindOutput,
	Type:        PropertyTypeBool,
}

func NewToggle() *toggle {
	return &toggle{
		Label:  Property{Schema: &toggleLabel},
		Input:  Property{Schema: &toggleInput},
		Output: Property{Schema: &toggleOutput, value: false},
	}
}

var _ Instance = (*toggle)(nil)

type toggle struct {
	Label  Property
	Input  Property
	Output Property
}

func (s *toggle) Type() *Type {
	return &toggleType
}

func (s *toggle) GetProperties() []*Property {
	return []*Property{&s.Label, &s.Input, &s.Output}
}

func (s *toggle) Initialize() {}

func (s *toggle) Update(now int64) int64 {
	if s.Input.Changed() && s.Input.Value() != nil {
		s.Output.Set(s.Input.Bool())
	}

	return math.MaxInt64
}

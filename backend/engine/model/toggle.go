package model

import "math"

var toggleDefinition = EntityDefinition{
	Name:        "Toggle",
	Description: "A simple toggle that can be switched on and off.",
	Primary:     &toggleOutput,
	New:         func() Entity { return NewToggle() },
}

var toggleLabel = PropertyDefinition{
	Name:        "Label",
	Description: "The label of the toggle on the dashboard. The id of the entity will be used if the label is not specified.",
	Kind:        PropertyKindConfig,
	Type:        PropertyTypeString,
}

var toggleInput = PropertyDefinition{
	Name:        "Input",
	Description: "Updates the state of the toggle when set to `true`.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeBool,
}

var toggleOutput = PropertyDefinition{
	Name:        "Output",
	Description: "Becomes `true` the toggle is switched on, otherwise it's `false`.",
	Kind:        PropertyKindOutput,
	Type:        PropertyTypeBool,
}

func NewToggle() *toggle {
	return &toggle{
		Label:  Property{Definition: &toggleLabel},
		Input:  Property{Definition: &toggleInput},
		Output: Property{Definition: &toggleOutput, value: false},
	}
}

var _ Entity = (*toggle)(nil)

type toggle struct {
	Label  Property
	Input  Property
	Output Property
}

func (s *toggle) Definition() *EntityDefinition {
	return &toggleDefinition
}

func (s *toggle) GetProperties() []*Property {
	return []*Property{&s.Label, &s.Input, &s.Output}
}

func (s *toggle) Update(now int64) int64 {
	if s.Input.Changed() && s.Input.Value() != nil {
		s.Output.Set(s.Input.Bool())
	}

	return math.MaxInt64
}

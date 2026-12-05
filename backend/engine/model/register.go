package model

import "math"

var registerDefinition = EntityDefinition{
	Name:        "Register",
	Description: "Stores a snapshot of `Input` when triggered by `Set` and holds it until the next trigger or reset.",
	Primary:     &registerOutput,
	New:         func() Entity { return NewRegister() },
}

var registerSet = PropertyDefinition{
	Name:        "Set",
	Description: "Triggers a copy from `Input` to `Output` when it changes to `true`. `Reset` has to be inactive.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeBool,
}

var registerReset = PropertyDefinition{
	Name:        "Reset",
	Description: "Sets `Output` to `null` and prevents any updates while true.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeBool,
}

var registerInput = PropertyDefinition{
	Name:        "Input",
	Description: "The value to store when the register is triggered.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeAny,
}

var registerOutput = PropertyDefinition{
	Name:        "Output",
	Description: "The last stored value or `null` if there isn't any.",
	Kind:        PropertyKindOutput,
	Type:        PropertyTypeAny,
}

func NewRegister() *register {
	return &register{
		set:    Property{Definition: &registerSet},
		reset:  Property{Definition: &registerReset},
		input:  Property{Definition: &registerInput},
		output: Property{Definition: &registerOutput},
	}
}

var _ Entity = (*register)(nil)

type register struct {
	set    Property
	reset  Property
	input  Property
	output Property
}

func (m *register) Definition() *EntityDefinition {
	return &registerDefinition
}

func (m *register) GetProperties() []*Property {
	return []*Property{&m.set, &m.reset, &m.input, &m.output}
}

func (m *register) Update(now int64) int64 {
	if m.reset.Bool() {
		m.output.Set(nil)
	} else if m.set.Bool() && m.set.Changed() {
		m.output.Set(m.input.Value())
	}

	return math.MaxInt64
}

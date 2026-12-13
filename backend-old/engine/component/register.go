package component

import "math"

var (
	RegisterType = &Type{
		Name:        "Register",
		Description: "Stores a snapshot of `Input` when triggered by `Set` and holds it until the next trigger or reset.",
		Primary:     RegisterOutput,
		New:         func() Instance { return NewRegister() },
	}

	RegisterSet = &PropertySchema{
		Name:        "Set",
		Description: "Triggers a copy from `Input` to `Output` when it changes to `true`. `Reset` has to be inactive.",
		Kind:        PropertyKindInput,
		Type:        PropertyTypeBool,
	}

	RegisterReset = &PropertySchema{
		Name:        "Reset",
		Description: "Sets `Output` to `null` and prevents any updates while true.",
		Kind:        PropertyKindInput,
		Type:        PropertyTypeBool,
	}

	RegisterInput = &PropertySchema{
		Name:        "Input",
		Description: "The value to store when the register is triggered.",
		Kind:        PropertyKindInput,
		Type:        PropertyTypeAny,
	}
	RegisterOutput = &PropertySchema{
		Name:        "Output",
		Description: "The last stored value or `null` if there isn't any.",
		Kind:        PropertyKindOutput,
		Type:        PropertyTypeAny,
	}
)

func NewRegister() *register {
	return &register{
		set:    Property{Schema: RegisterSet},
		reset:  Property{Schema: RegisterReset},
		input:  Property{Schema: RegisterInput},
		output: Property{Schema: RegisterOutput},
	}
}

var _ Instance = (*register)(nil)

type register struct {
	set    Property
	reset  Property
	input  Property
	output Property
}

func (m *register) Type() *Type {
	return RegisterType
}

func (m *register) Properties() []*Property {
	return []*Property{&m.set, &m.reset, &m.input, &m.output}
}

func (m *register) Initialize() {}

func (m *register) Update(now int64) int64 {
	if m.reset.Bool() {
		m.output.Set(nil)
	} else if m.set.Bool() && m.set.Changed() {
		m.output.Set(m.input.Value())
	}

	return math.MaxInt64
}

package model

var memoryDefinition = EntityDefinition{
	Name:        "Memory",
	Description: "Stores a snapshot of `Input` when triggered by `Set` and holds it until the next trigger or reset.",
	Primary:     &memoryOutput,
	New:         func() Entity { return NewMemory() },
}

var memorySet = PropertyDefinition{
	Name:        "Set",
	Description: "Triggers a copy from `Input` to `Output` when it changes to `true`. `Reset` has to be inactive.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeBool,
}

var memoryReset = PropertyDefinition{
	Name:        "Reset",
	Description: "Sets `Output` to `null` and prevents any updates while true.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeBool,
}

var memoryInput = PropertyDefinition{
	Name:        "Input",
	Description: "The value to store when the memory is triggered.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeAny,
}

var memoryOutput = PropertyDefinition{
	Name:        "Output",
	Description: "The last stored value or `null` if there isn't any.",
	Kind:        PropertyKindOutput,
	Type:        PropertyTypeAny,
}

func NewMemory() *memory {
	return &memory{
		set:    Property{Definition: &memorySet},
		reset:  Property{Definition: &memoryReset},
		input:  Property{Definition: &memoryInput},
		output: Property{Definition: &memoryOutput},
	}
}

var _ Entity = (*memory)(nil)

type memory struct {
	set    Property
	reset  Property
	input  Property
	output Property
}

func (m *memory) Definition() *EntityDefinition {
	return &memoryDefinition
}

func (m *memory) GetProperties() []*Property {
	return []*Property{&m.set, &m.reset, &m.input, &m.output}
}

func (m *memory) Update(now int64) {
	if m.reset.Bool() {
		m.output.Set(nil)
	} else if m.set.Bool() && m.set.Changed {
		m.output.Set(m.input.Value())
	}
}

package entities

import "time"

var _ Entity = (*memory)(nil)

type memory struct {
	set    Property
	reset  Property
	input  Property
	output Property
}

func (m *memory) GetProperties() []*Property {
	return []*Property{&m.set, &m.reset, &m.input, &m.output}
}

func (m *memory) Update(dt time.Duration) {
	if m.reset.Bool() {
		m.output.Value = nil
	} else if m.set.Bool() && m.set.Changed {
		m.output.Value = m.input.Value
	}
}

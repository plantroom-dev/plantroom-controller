package model

var _ Entity = (*debounce)(nil)

type debounce struct {
	input    Property
	duration Property
	output   Property

	remaining int
}

func (d *debounce) getProperties() []*Property {
	return []*Property{&d.input, &d.duration, &d.output}
}

func (d *debounce) update(dt int) {
	if d.input.Changed {
		d.remaining = d.duration.Int()
	} else if d.remaining > 0 {
		d.remaining -= dt
		if d.remaining <= 0 {
			d.output.Value = d.input.Value
		}
	}
}

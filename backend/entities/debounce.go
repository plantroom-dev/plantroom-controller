package entities

import "time"

var _ Entity = (*debounce)(nil)

type debounce struct {
	input    Property
	duration Property
	output   Property

	remaining time.Duration
}

func (d *debounce) GetProperties() []*Property {
	return []*Property{&d.input, &d.duration, &d.output}
}

func (d *debounce) Update(dt time.Duration) {
	if d.input.Changed {
		d.remaining = d.duration.Duration()
	} else if d.remaining > 0 {
		d.remaining -= dt
		if d.remaining <= 0 {
			d.output.Value = d.input.Value
		}
	}
}

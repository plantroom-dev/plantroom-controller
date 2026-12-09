package component

import "math"

var (
	DebounceType = &Type{
		Name:        "Debounce",
		Description: "Filters out quick changes by updating `Output` only after `Input` stays unchanged for `Duration`.",
		Primary:     DebounceOutput,
		New:         func() Instance { return NewDebounce() },
	}

	DebounceInput = &PropertySchema{
		Name:        "Input",
		Description: "The value to monitor. Each change restarts the wait.",
		Kind:        PropertyKindInput,
		Type:        PropertyTypeAny,
	}

	DebounceDuration = &PropertySchema{
		Name:        "Duration",
		Description: "How long `Input` must stay unchanged in milliseconds. A new duration takes effect the next time `Input` changes.",
		Kind:        PropertyKindInput,
		Type:        PropertyTypeInt,
	}

	DebounceOutput = &PropertySchema{
		Name:        "Output",
		Description: "The last value that stayed unchanged for the full wait.",
		Kind:        PropertyKindOutput,
		Type:        PropertyTypeAny,
	}
)

func NewDebounce() *debounce {
	return &debounce{
		input:    Property{Schema: DebounceInput},
		duration: Property{Schema: DebounceDuration},
		output:   Property{Schema: DebounceOutput},
		updateAt: math.MaxInt64,
	}
}

var _ Instance = (*debounce)(nil)

type debounce struct {
	input    Property
	duration Property
	output   Property

	updateAt int64
}

func (d *debounce) Type() *Type {
	return DebounceType
}

func (d *debounce) Properties() []*Property {
	return []*Property{&d.input, &d.duration, &d.output}
}

func (d *debounce) Initialize() {}

func (d *debounce) Update(now int64) int64 {
	if d.input.Changed() {
		d.updateAt = now + int64(d.duration.Int())
	} else if d.updateAt != math.MaxInt64 {
		if now >= d.updateAt {
			d.output.Set(d.input.Value())
			d.updateAt = math.MaxInt64
		}
	}

	return d.updateAt
}

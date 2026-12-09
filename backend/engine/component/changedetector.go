package component

import "math"

var (
	ChangeDetectorType = &Type{
		Name:        "Change detector",
		Description: "It outputs `true` for a step whenever the input changes. This way a change of a value can be used as a trigger, like starting a timer.",
		Primary:     ChangeDetectorOutput,
		New:         func() Instance { return NewChangeDetector() },
	}

	ChangeDetectorInput = &PropertySchema{
		Name:        "Input",
		Description: "The value to watch.",
		Kind:        PropertyKindInput,
		Type:        PropertyTypeAny,
	}

	ChangeDetectorOutput = &PropertySchema{
		Name:        "Output",
		Description: "Becomes `true` for one step when `Input` changes, otherwise it's `false`.",
		Kind:        PropertyKindOutput,
		Type:        PropertyTypeBool,
	}
)

func NewChangeDetector() *changeDetector {
	return &changeDetector{
		Input:  Property{Schema: ChangeDetectorInput},
		Output: Property{Schema: ChangeDetectorOutput, value: false},
	}
}

var _ Instance = (*changeDetector)(nil)

type changeDetector struct {
	Input  Property
	Output Property
}

func (cd *changeDetector) Type() *Type {
	return ChangeDetectorType
}

func (cd *changeDetector) Properties() []*Property {
	return []*Property{&cd.Input, &cd.Output}
}

func (cd *changeDetector) Initialize() {}

func (cd *changeDetector) Update(now int64) int64 {
	if cd.Input.Changed() {
		cd.Output.Set(true)
		return now
	}

	cd.Output.Set(false)
	return math.MaxInt64
}

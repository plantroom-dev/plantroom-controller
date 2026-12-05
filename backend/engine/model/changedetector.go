package model

import "math"

var changeDetectorDefinition = EntityDefinition{
	Name:        "Change detector",
	Description: "It outputs `true` for a step whenever the input changes. This way a change of a value can be used as a trigger, like starting a timer.",
	Primary:     &changeDetectorOutput,
	New:         func() Entity { return NewChangeDetector() },
}

var changeDetectorInput = PropertyDefinition{
	Name:        "Input",
	Description: "The value to watch.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeAny,
}

var changeDetectorOutput = PropertyDefinition{
	Name:        "Output",
	Description: "Becomes `true` for one step when `Input` changes, otherwise it's `false`.",
	Kind:        PropertyKindOutput,
	Type:        PropertyTypeBool,
}

func NewChangeDetector() *changeDetector {
	return &changeDetector{
		Input:  Property{Definition: &changeDetectorInput},
		Output: Property{Definition: &changeDetectorOutput, value: false},
	}
}

var _ Entity = (*changeDetector)(nil)

type changeDetector struct {
	Input  Property
	Output Property
}

func (cd *changeDetector) Definition() *EntityDefinition {
	return &changeDetectorDefinition
}

func (cd *changeDetector) GetProperties() []*Property {
	return []*Property{&cd.Input, &cd.Output}
}

func (cd *changeDetector) Update(now int64) int64 {
	if cd.Input.Changed() {
		cd.Output.Set(true)
	} else if cd.Output.Bool() == true {
		cd.Output.Set(false)
	}

	return math.MaxInt64
}

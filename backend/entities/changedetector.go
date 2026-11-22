package model

var changeDetectorDefinition = EntityDefinition{
	Name:        "Change detector",
	Description: "It outputs `true` for the duration of a tick whenever the input changes. This way a change of a value can be used as a trigger, like starting a timer.",
}

var changeDetectorInput = PropertyDefinition{
	Name: "Input",
	Kind: PropertyKindInput,
	Type: PropertyTypeAny,
}

var changeDetectorOutput = PropertyDefinition{
	Name: "Output",
	Kind: PropertyKindOutput,
	Type: PropertyTypeAny,
}

func NewChangeDetector() *changeDetector {
	return &changeDetector{
		input:  Property{Definition: &changeDetectorInput},
		output: Property{Definition: &changeDetectorOutput},
	}
}

var _ Entity = (*changeDetector)(nil)

type changeDetector struct {
	input  Property
	output Property
}

func (cd *changeDetector) getProperties() []*Property {
	return []*Property{&cd.input, &cd.output}
}

func (cd *changeDetector) update(dt int) {
	if cd.input.Changed {
		cd.output.Value = true
	} else if cd.output.Bool() == true {
		cd.output.Value = false
	}
}

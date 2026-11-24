package entities

import "time"

var variableValue = PropertyDefinition{
	Name: "Value",
	Kind: PropertyKindInput,
	Type: PropertyTypeAny,
}

func NewVariable() *variable {
	return &variable{
		Value: Property{Definition: &variableValue},
	}
}

var _ Entity = (*variable)(nil)

type variable struct {
	Value Property
}

func (v *variable) GetProperties() []*Property {
	return []*Property{&v.Value}
}

func (v *variable) Update(dt time.Duration) {
}

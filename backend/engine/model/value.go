package model

import "math"

var valueDefinition = EntityDefinition{
	Name:        "Value",
	Description: "A place for a fixed value or a calculation that other expressions can reference.",
	Primary:     &valueValue,
	New:         func() Entity { return NewValue() },
}

var valueValue = PropertyDefinition{
	Name:        "Value",
	Description: "A fixed value or a calculation that other expressions can reuse.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeAny,
}

func NewValue() *value {
	return &value{
		Value: Property{Definition: &valueValue},
	}
}

var _ Entity = (*value)(nil)

type value struct {
	Value Property
}

func (v *value) Definition() *EntityDefinition {
	return &valueDefinition
}

func (v *value) GetProperties() []*Property {
	return []*Property{&v.Value}
}

func (v *value) Update(now int64) int64 {
	return math.MaxInt64
}

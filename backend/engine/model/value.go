package model

import "math"

var valueType = ComponentType{
	Name:        "Value",
	Description: "A place for a fixed value or a calculation that other expressions can reference.",
	Primary:     &valueValue,
	New:         func() Component { return NewValue() },
}

var valueValue = PropertySchema{
	Name:        "Value",
	Description: "A fixed value or a calculation that other expressions can reuse.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeAny,
}

func NewValue() *value {
	return &value{
		Value: Property{Schema: &valueValue},
	}
}

var _ Component = (*value)(nil)

type value struct {
	Value Property
}

func (v *value) Type() *ComponentType {
	return &valueType
}

func (v *value) GetProperties() []*Property {
	return []*Property{&v.Value}
}

func (v *value) Update(now int64) int64 {
	return math.MaxInt64
}

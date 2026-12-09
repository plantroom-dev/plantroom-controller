package component

import "math"

var valueType = Type{
	Name:        "Value",
	Description: "A place for a fixed value or a calculation that other expressions can reference.",
	Primary:     &valueValue,
	New:         func() Instance { return NewValue() },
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

var _ Instance = (*value)(nil)

type value struct {
	Value Property
}

func (v *value) Type() *Type {
	return &valueType
}

func (v *value) GetProperties() []*Property {
	return []*Property{&v.Value}
}

func (v *value) Initialize() {}

func (v *value) Update(now int64) int64 {
	return math.MaxInt64
}

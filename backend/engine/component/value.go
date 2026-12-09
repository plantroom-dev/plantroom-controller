package component

import "math"

var (
	ValueType = &Type{
		Name:        "Value",
		Description: "A place for a fixed value or a calculation that other expressions can reference.",
		Primary:     ValueValue,
		New:         func() Instance { return NewValue() },
	}

	ValueValue = &PropertySchema{
		Name:        "Value",
		Description: "A fixed value or a calculation that other expressions can reuse.",
		Kind:        PropertyKindInput,
		Type:        PropertyTypeAny,
	}
)

func NewValue() *value {
	return &value{
		Value: Property{Schema: ValueValue},
	}
}

var _ Instance = (*value)(nil)

type value struct {
	Value Property
}

func (v *value) Type() *Type {
	return ValueType
}

func (v *value) Properties() []*Property {
	return []*Property{&v.Value}
}

func (v *value) Initialize() {}

func (v *value) Update(now int64) int64 {
	return math.MaxInt64
}

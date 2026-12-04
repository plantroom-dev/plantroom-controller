package model

var variableDefinition = EntityDefinition{
	Name:        "Variable",
	Description: "A place for a fixed value or a calculation that other expressions can reference.",
	Primary:     &variableValue,
	New:         func() Entity { return NewVariable() },
}

var variableValue = PropertyDefinition{
	Name:        "Value",
	Description: "A fixed value or a calculation that other expressions can reuse.",
	Kind:        PropertyKindInput,
	Type:        PropertyTypeAny,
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

func (v *variable) Definition() *EntityDefinition {
	return &variableDefinition
}

func (v *variable) GetProperties() []*Property {
	return []*Property{&v.Value}
}

func (v *variable) Update(now int64) {
}

package model

import (
	"math"
)

type EntityDefinition struct {
	Name        string
	Description string
	Primary     *PropertyDefinition
	New         func() Entity
}

var EntityDefinitions = map[string]EntityDefinition{
	buttonDefinition.Name:         buttonDefinition,
	changeDetectorDefinition.Name: changeDetectorDefinition,
	debounceDefinition.Name:       debounceDefinition,
	memoryDefinition.Name:         memoryDefinition,
	timerDefinition.Name:          timerDefinition,
	variableDefinition.Name:       variableDefinition,
	toggleDefinition.Name:         toggleDefinition,
}

type PropertyType int

const (
	PropertyTypeAny PropertyType = iota
	PropertyTypeBool
	PropertyTypeInt
	PropertyTypeReal
	PropertyTypeString
)

type PropertyKind int

const (
	PropertyKindInput PropertyKind = iota
	PropertyKindOutput
	PropertyKindConfig
)

type PropertyDefinition struct {
	Kind        PropertyKind
	Type        PropertyType
	Name        string
	Description string
}

type Property struct {
	Definition *PropertyDefinition
	value      any

	// Indicates whether the value has changed since the last time the entity saw it. The flag is cleared after each
	// entity update, so it cannot be used to detect if an output property was just changed.
	Changed bool
}

func (p *Property) Value() any {
	return p.value
}

func (p *Property) Bool() bool {
	value, _ := p.value.(bool)
	return value
}

func (p *Property) Int() int {
	value, _ := p.value.(int)
	return value
}

// Sets the value of the property. It checks the property type and performs a type conversion if necessary. Returns
// true if the value was accepted, otherwise the property is set to nil and the function returns false.
// In the future we could return runtime errors here so we can log when an expression result is not compatible with the
// target property.
func (p *Property) Set(value any) bool {
	if value == nil {
		if p.value != nil {
			p.value = value
			p.Changed = true
		}

		return true
	}

	switch p.Definition.Type {
	case PropertyTypeBool:
		if _, ok := value.(bool); !ok {
			value = nil
		}
	case PropertyTypeInt:
		switch v := value.(type) {
		case int:
		case float64:
			v = math.Trunc(v)
			if v >= float64(math.MinInt) && v < -float64(math.MinInt) {
				value = int(v)
			} else {
				value = nil
			}
		default:
			value = nil
		}
	case PropertyTypeString:
		if _, ok := value.(string); !ok {
			value = nil
		}
	case PropertyTypeReal:
		switch v := value.(type) {
		case int:
			value = float64(v)
		case float64:
		default:
			value = nil
		}
	}

	if p.value != value {
		p.value = value
		p.Changed = true
	}

	return value != nil
}

type Entity interface {
	Definition() *EntityDefinition
	GetProperties() []*Property
	Update(now int64)
}

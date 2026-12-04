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
	Changed    bool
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

// Set updates the value of the property and returns true if the value has changed.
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

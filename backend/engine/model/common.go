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
	registerDefinition.Name:       registerDefinition,
	timerDefinition.Name:          timerDefinition,
	valueDefinition.Name:          valueDefinition,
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

	// The value of the property before expression reevaluation starts. Properties might go through transient states
	// during expression reevaluation and we don't want those transient states to trigger entities. We want all
	// expressions to converge and only then check if a property has actually changed or not.
	originalValue any

	value any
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
	}

	return value != nil
}

// Indicates whether this property has changed during the current step.
func (p *Property) Changed() bool {
	return p.value != p.originalValue
}

// Commit finalizes the property's value and clears the Changed flag. This method is called at the end of each
// step.
func (p *Property) Commit() {
	p.originalValue = p.value
}

type Entity interface {
	Definition() *EntityDefinition
	GetProperties() []*Property

	// Updates the entity state. It considers property values, their Changed flags and the advancement of time and
	// returns the timestamp the entity will have to be updated again in the future. Any changed inputs will trigger
	// an update immediately so the entity can reevalute its state.
	//
	// Returning `now` indicates that the entity needs to be updated immediately in a subsequent runtime step. This is
	// useful for generating pulses. Returning `math.MaxInt64` indicates that the entity does not need to be
	// updated again unless an input property changes.
	Update(now int64) int64
}

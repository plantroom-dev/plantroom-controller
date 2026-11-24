package entities

import "time"

type EntityDefinition struct {
	Name        string
	Description string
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
	Value      any
	Changed    bool
}

func (p *Property) Bool() bool {
	value, _ := p.Value.(bool)
	return value
}

func (p *Property) Int() int {
	value, _ := p.Value.(int)
	return value
}

func (p *Property) Duration() time.Duration {
	value, _ := p.Value.(time.Duration)
	return value
}

type Entity interface {
	GetProperties() []*Property
	Update(dt time.Duration)
}

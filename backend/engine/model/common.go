package model

import (
	"time"

	"plantroom-controller/engine/expr"
)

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
	return expr.Truthy(p.Value)
}

func (p *Property) Int() int {
	value, _ := p.Value.(int)
	return value
}

func (p *Property) Duration() time.Duration {
	value, _ := p.Value.(time.Duration)
	return value
}

func (p *Property) Set(value any) {
	if p.Value == value {
		return
	}

	p.Value = value
	p.Changed = true
}

type Entity interface {
	GetProperties() []*Property
	Update(dt time.Duration)
}

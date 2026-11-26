package model

import (
	"plantroom-controller/engine/expr"
	"time"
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
	value      any
	Changed    bool
}

func (p *Property) Value() any {
	return p.value
}

func (p *Property) Bool() bool {
	return expr.Truthy(p.value)
}

func (p *Property) Int() int {
	value, _ := p.value.(int)
	return value
}

func (p *Property) Duration() time.Duration {
	value, _ := p.value.(time.Duration)
	return value
}

func (p *Property) Set(value any) {
	if p.value == value {
		return
	}

	p.value = value
	p.Changed = true
}

type Entity interface {
	GetProperties() []*Property
	Update(dt time.Duration)
}

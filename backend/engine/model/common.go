package model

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

func (p *Property) Set(value any) {
	if p.value == value {
		return
	}

	p.value = value
	p.Changed = true
}

type Entity interface {
	Definition() *EntityDefinition
	GetProperties() []*Property
	Update(dt int)
}

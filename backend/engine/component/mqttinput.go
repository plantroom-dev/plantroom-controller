package component

import (
	"fmt"
	"math"
)

// --------------------------------------------------------------------------------------------------------------------
// Schema
// --------------------------------------------------------------------------------------------------------------------

const (
	mqttInputConnectionName = "Connection"
	mqttInputTopicName      = "Topic"
	mqttInputFieldsName     = "Fields"
)

var (
	MqttInputType = &Type{
		Name:        "MqttInput",
		Description: "Subscribes to an MQTT topic and exposes the configured fields.",
		New:         func() Instance { return NewMqttInput() },
	}

	MqttInputConnection = &PropertySchema{
		Name:        mqttInputConnectionName,
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeString,
		Description: "The MqttConnection to use.",
	}

	MqttInputTopic = &PropertySchema{
		Name:        mqttInputTopicName,
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeString,
		Description: "The MQTT topic to subscribe to.",
	}

	MqttInputFields = &PropertySchema{
		Name:        mqttInputFieldsName,
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeList,
		Description: "The JSON fields of the incoming messages to read.",
		Converter:   convertMqttInputFields,
	}
)

// --------------------------------------------------------------------------------------------------------------------
// MqttInputField
// --------------------------------------------------------------------------------------------------------------------

type MqttInputField struct {
	Name string
	Path string
	Type PropertyType
}

// TODO: This should propbably return some kind of runtime error, but that's in the engine package right now and not
// usable and I'm not sure if we want to move that here.
func convertMqttInputFields(value any) (any, error) {
	if fields, ok := value.([]MqttInputField); ok {
		return fields, nil
	}

	items, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("Invalid type: %T", value)
	}

	names := map[string]struct{}{
		mqttInputConnectionName: {},
		mqttInputTopicName:      {},
		mqttInputFieldsName:     {},
	}

	fields := []MqttInputField{}
	for i, item := range items {
		itemMap, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("entry %d: Invalid type: %T", i+1, value)
		}

		name, ok := itemMap["Name"].(string)
		if !ok {
			return nil, fmt.Errorf("entry %d: Name is missing", i+1)
		}

		if !IsIdentifier(name) {
			return nil, fmt.Errorf("entry %d: Invalid name: %s", i+1, name)
		}

		if _, ok := names[name]; ok {
			return nil, fmt.Errorf("entry %d: Name is duplicate or reserved: %s", i+1, name)
		}

		names[name] = struct{}{}

		path, ok := itemMap["Path"].(string)
		if !ok {
			return nil, fmt.Errorf("entry %s: Path is missing", name)
		}

		typeName, ok := itemMap["Type"].(string)
		if !ok {
			return nil, fmt.Errorf("entry %s: Type is missing", name)
		}

		var propertyType PropertyType
		switch typeName {
		case "bool":
			propertyType = PropertyTypeBool
		case "int":
			propertyType = PropertyTypeInt
		case "real":
			propertyType = PropertyTypeReal
		case "string":
			propertyType = PropertyTypeString
		default:
			return nil, fmt.Errorf("entry %s: unsupported type: %q", name, typeName)
		}

		fields = append(fields, MqttInputField{
			Name: name,
			Path: path,
			Type: propertyType,
		})
	}

	return fields, nil
}

// --------------------------------------------------------------------------------------------------------------------
// MqttInput
// --------------------------------------------------------------------------------------------------------------------

type MqttInput struct {
	connection Property
	topic      Property
	fields     Property
	dynamic    []*Property
}

func NewMqttInput() *MqttInput {
	return &MqttInput{
		connection: Property{Schema: MqttInputConnection},
		topic:      Property{Schema: MqttInputTopic},
		fields:     Property{Schema: MqttInputFields},
	}
}

func (l *MqttInput) Type() *Type {
	return MqttInputType
}

func (l *MqttInput) Initialize() {
	fields := l.fields.Value().([]MqttInputField)
	for _, field := range fields {
		l.dynamic = append(l.dynamic, &Property{Schema: &PropertySchema{
			Name:        field.Name,
			Kind:        PropertyKindOutput,
			Type:        field.Type,
			Description: "MQTT payload value at `" + field.Path + "`.",
		}})
	}
}

func (l *MqttInput) Properties() []*Property {
	properties := []*Property{&l.connection, &l.topic, &l.fields}
	properties = append(properties, l.dynamic...)
	return properties
}

func (l *MqttInput) Update(int64) int64 {
	return math.MaxInt64
}

package component

import (
	"fmt"
	"math"
)

// --------------------------------------------------------------------------------------------------------------------
// Schema
// --------------------------------------------------------------------------------------------------------------------

const (
	mqttListenerConnectionName = "Connection"
	mqttListenerTopicName      = "Topic"
	mqttListenerFieldsName     = "Fields"
)

var (
	MqttListenerType = &Type{
		Name:        "MqttListener",
		Description: "Subscribes to an MQTT topic and exposes the configured fields.",
		New:         func() Instance { return NewMqttListener() },
	}

	MqttListenerConnection = &PropertySchema{
		Name:        mqttListenerConnectionName,
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeString,
		Description: "The MqttConnection to use.",
	}

	MqttListenerTopic = &PropertySchema{
		Name:        mqttListenerTopicName,
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeString,
		Description: "The MQTT topic to subscribe to.",
	}

	MqttListenerFields = &PropertySchema{
		Name:        mqttListenerFieldsName,
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeList,
		Description: "The JSON fields of the incoming messages to read.",
		Converter:   convertMqttListenerFields,
	}
)

// --------------------------------------------------------------------------------------------------------------------
// MqttListenerField
// --------------------------------------------------------------------------------------------------------------------

type MqttListenerField struct {
	Name string
	Path string
	Type PropertyType
}

// TODO: This should propbably return some kind of runtime error, but that's in the engine package right now and not
// usable and I'm not sure if we want to move that here.
func convertMqttListenerFields(value any) (any, error) {
	if fields, ok := value.([]MqttListenerField); ok {
		return fields, nil
	}

	items, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("Invalid type: %T", value)
	}

	names := map[string]struct{}{
		mqttListenerConnectionName: {},
		mqttListenerTopicName:      {},
		mqttListenerFieldsName:     {},
	}

	fields := []MqttListenerField{}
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

		fields = append(fields, MqttListenerField{
			Name: name,
			Path: path,
			Type: propertyType,
		})
	}

	return fields, nil
}

// --------------------------------------------------------------------------------------------------------------------
// MqttListener
// --------------------------------------------------------------------------------------------------------------------

type MqttListener struct {
	connection Property
	topic      Property
	fields     Property
	dynamic    []*Property
}

func NewMqttListener() *MqttListener {
	return &MqttListener{
		connection: Property{Schema: MqttListenerConnection},
		topic:      Property{Schema: MqttListenerTopic},
		fields:     Property{Schema: MqttListenerFields},
	}
}

func (l *MqttListener) Type() *Type {
	return MqttListenerType
}

func (l *MqttListener) Initialize() {
	fields := l.fields.Value().([]MqttListenerField)
	for _, field := range fields {
		l.dynamic = append(l.dynamic, &Property{Schema: &PropertySchema{
			Name:        field.Name,
			Kind:        PropertyKindOutput,
			Type:        field.Type,
			Description: "MQTT payload value at `" + field.Path + "`.",
		}})
	}
}

func (l *MqttListener) GetProperties() []*Property {
	properties := []*Property{&l.connection, &l.topic, &l.fields}
	properties = append(properties, l.dynamic...)
	return properties
}

func (l *MqttListener) Update(int64) int64 {
	return math.MaxInt64
}

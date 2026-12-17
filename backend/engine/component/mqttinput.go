package component

import "math"

var (
	MqttInputType = &Type{
		Name:        "MqttInput",
		Description: "Subscribes to an MQTT topic and exposes the configured fields.",
		New:         func() Instance { return NewMqttInput() },
	}

	MqttInputConnection = &PropertySchema{
		Name:        mqttConnectionName,
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeString,
		Description: "The MqttConnection to use.",
	}

	MqttInputTopic = &PropertySchema{
		Name:        mqttTopicName,
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeString,
		Description: "The MQTT topic to subscribe to.",
	}

	MqttInputFields = &PropertySchema{
		Name:        mqttFieldsName,
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeList,
		Description: "The JSON fields of the incoming messages to read.",
		Converter:   convertMqttFields,
	}
)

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
	fields := l.fields.Value().([]MqttField)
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

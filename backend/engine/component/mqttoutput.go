package component

import "math"

var (
	MqttOutputType = &Type{
		Name:        "MqttOutput",
		Description: "Publishes the fields as a JSON object to an MQTT topic.",
		New:         func() Instance { return NewMqttOutput() },
	}

	MqttOutputConnection = &PropertySchema{
		Name:        mqttConnectionName,
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeString,
		Description: "The MqttConnection to use.",
	}

	MqttOutputTopic = &PropertySchema{
		Name:        mqttTopicName,
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeString,
		Description: "The MQTT topic to publish to.",
	}

	MqttOutputFields = &PropertySchema{
		Name:        mqttFieldsName,
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeList,
		Description: "The JSON fields to publish. Each field becomes an input property.",
		Converter:   convertMqttFields,
	}

	MqttOutputQos = &PropertySchema{
		Name:        mqttQosName,
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeInt,
		Description: "The MQTT quality of service level to publish with. Values outside 0..2 are clamped.",
	}

	MqttOutputRetain = &PropertySchema{
		Name:        mqttRetainName,
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeBool,
		Description: "Whether the broker retains the last message on the topic.",
	}
)

type MqttOutput struct {
	connection Property
	topic      Property
	fields     Property
	qos        Property
	retain     Property
	dynamic    []*Property
}

func NewMqttOutput() *MqttOutput {
	return &MqttOutput{
		connection: Property{Schema: MqttOutputConnection},
		topic:      Property{Schema: MqttOutputTopic},
		fields:     Property{Schema: MqttOutputFields},
		qos:        Property{Schema: MqttOutputQos, value: 0},
		retain:     Property{Schema: MqttOutputRetain, value: false},
	}
}

func (l *MqttOutput) Type() *Type {
	return MqttOutputType
}

func (l *MqttOutput) Initialize() {
	fields, _ := l.fields.Value().([]MqttField)
	for _, field := range fields {
		l.dynamic = append(l.dynamic, &Property{Schema: &PropertySchema{
			Name:        field.Name,
			Kind:        PropertyKindInput,
			Type:        field.Type,
			Description: "MQTT payload value at `" + field.Path + "`.",
		}})
	}
}

func (l *MqttOutput) Properties() []*Property {
	properties := []*Property{&l.connection, &l.topic, &l.fields, &l.qos, &l.retain}
	properties = append(properties, l.dynamic...)
	return properties
}

func (l *MqttOutput) Update(int64) int64 {
	return math.MaxInt64
}

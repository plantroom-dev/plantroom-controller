package component

import "math"

var (
	MqttConnectionType = &Type{
		Name:        "MqttConnection",
		Description: "A connection to an MQTT broker over TCP.",
		Primary:     MqttStatus,
		New:         func() Instance { return NewMqttConnection() },
	}

	MqttAddress = &PropertySchema{
		Name:        "Address",
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeString,
		Description: "Hostname or IP address.",
	}

	MqttPort = &PropertySchema{
		Name:        "Port",
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeInt,
		Description: "TCP port.",
	}

	MqttUsername = &PropertySchema{
		Name:        "Username",
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeString,
		Description: "Username. Optional.",
	}

	MqttPassword = &PropertySchema{
		Name:        "Password",
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeString,
		Description: "Password. Optional.",
	}

	MqttReconnectInterval = &PropertySchema{
		Name:        "ReconnectInterval",
		Kind:        PropertyKindConfig,
		Type:        PropertyTypeInt,
		Description: "The delay in milliseconds before retrying the connection to the broker after a failed attempt. Minimum 1000 ms.",
	}

	MqttStatus = &PropertySchema{
		Name:        "Status",
		Kind:        PropertyKindOutput,
		Type:        PropertyTypeString,
		Description: "The status of the connection. Can be one of: Disconnected, Connecting, Connected.",
	}

	MqttError = &PropertySchema{
		Name:        "Error",
		Kind:        PropertyKindOutput,
		Type:        PropertyTypeString,
		Description: "An error code that describes the reason when the connection failed. Cleared when the connection recovers. Can be one of: Network, Authentication, Authorization, Unknown.",
	}
)

const (
	MqttStatusDisconnected = "Disconnected"
	MqttStatusConnecting   = "Connecting"
	MqttStatusConnected    = "Connected"

	MqttErrorNetwork        = "Network"
	MqttErrorAuthentication = "Authentication"
	MqttErrorAuthorization  = "Authorization"
	MqttErrorUnknown        = "Unknown"
)

func NewMqttConnection() *mqttConnection {
	return &mqttConnection{properties: []*Property{
		{Schema: MqttAddress, value: "localhost"},
		{Schema: MqttPort, value: 1883},
		{Schema: MqttUsername},
		{Schema: MqttPassword},
		{Schema: MqttReconnectInterval, value: 5000},
		{Schema: MqttStatus, value: MqttStatusDisconnected},
		{Schema: MqttError},
	}}
}

var _ Instance = (*mqttConnection)(nil)

type mqttConnection struct {
	properties []*Property
}

func (*mqttConnection) Type() *Type {
	return MqttConnectionType
}

func (c *mqttConnection) GetProperties() []*Property {
	return c.properties
}

func (c *mqttConnection) Initialize() {}

func (*mqttConnection) Update(int64) int64 {
	return math.MaxInt64
}

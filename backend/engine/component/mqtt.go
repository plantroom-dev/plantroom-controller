package component

import "fmt"

const (
	mqttConnectionName = "Connection"
	mqttTopicName      = "Topic"
	mqttFieldsName     = "Fields"
	mqttQosName        = "Qos"
	mqttRetainName     = "Retain"
)

type MqttField struct {
	Name string
	Path string
	Type PropertyType
}

// TODO: This should propbably return some kind of runtime error, but that's in the engine package right now and not
// usable and I'm not sure if we want to move that here.
func convertMqttFields(value any) (any, error) {
	if fields, ok := value.([]MqttField); ok {
		return fields, nil
	}

	items, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("Invalid type: %T", value)
	}

	names := map[string]struct{}{
		mqttConnectionName: {},
		mqttTopicName:      {},
		mqttFieldsName:     {},
		mqttQosName:        {},
		mqttRetainName:     {},
	}

	fields := []MqttField{}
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

		fields = append(fields, MqttField{
			Name: name,
			Path: path,
			Type: propertyType,
		})
	}

	return fields, nil
}

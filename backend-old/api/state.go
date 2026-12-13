package api

import (
	"net/http"
	"plantroom-controller/engine"
	"plantroom-controller/engine/component"
)

type stateResponse struct {
	Components []componentInfo `json:"components"`
}

type componentInfo struct {
	Name        string         `json:"name"`
	Type        string         `json:"type"`
	Description string         `json:"description"`
	Properties  []propertyInfo `json:"properties"`
}

type propertyInfo struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Type  string `json:"type"`
	Value any    `json:"value"`
}

func (s *Server) handleState(w http.ResponseWriter, _ *http.Request) {
	components := s.runner.Snapshot()
	writeJSON(w, http.StatusOK, stateResponse{Components: componentSnapshotToInfo(components)})
}

func componentSnapshotToInfo(components []engine.ComponentSnapshot) []componentInfo {
	componentInfos := make([]componentInfo, 0, len(components))
	for _, component := range components {
		propertyInfos := make([]propertyInfo, 0, len(component.Properties))
		for _, property := range component.Properties {
			propertyInfos = append(
				propertyInfos,
				propertyInfo{
					Path:  property.Path,
					Name:  property.Schema.Name,
					Kind:  propertyKindToString(property.Schema.Kind),
					Type:  propertyTypeToString(property.Schema.Type),
					Value: property.Value,
				},
			)
		}

		componentInfos = append(
			componentInfos,
			componentInfo{
				Name:        component.Id,
				Type:        component.Type.Name,
				Description: component.Type.Description,
				Properties:  propertyInfos,
			},
		)
	}

	return componentInfos
}

func propertyKindToString(k component.PropertyKind) string {
	switch k {
	case component.PropertyKindOutput:
		return "output"
	case component.PropertyKindConfig:
		return "config"
	default:
		return "input"
	}
}

func propertyTypeToString(t component.PropertyType) string {
	switch t {
	case component.PropertyTypeBool:
		return "bool"
	case component.PropertyTypeInt:
		return "int"
	case component.PropertyTypeReal:
		return "real"
	case component.PropertyTypeString:
		return "string"
	case component.PropertyTypeList:
		return "list"
	default:
		return "any"
	}
}

package api

import (
	"net/http"
	"plantroom-controller/engine"
	"plantroom-controller/engine/model"
)

type stateResponse struct {
	Entities []entityInfo `json:"entities"`
}

type entityInfo struct {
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
	entities := s.runner.Snapshot()
	writeJSON(w, http.StatusOK, stateResponse{Entities: entitySnapshotToInfo(entities)})
}

func entitySnapshotToInfo(entities []engine.EntitySnapshot) []entityInfo {
	entityInfos := make([]entityInfo, 0, len(entities))
	for _, entity := range entities {
		propertyInfos := make([]propertyInfo, 0, len(entity.Properties))
		for _, property := range entity.Properties {
			propertyInfos = append(
				propertyInfos,
				propertyInfo{
					Path:  property.Path,
					Name:  property.Definition.Name,
					Kind:  propertyKindToString(property.Definition.Kind),
					Type:  propertyTypeToString(property.Definition.Type),
					Value: property.Value,
				},
			)
		}

		entityInfos = append(
			entityInfos,
			entityInfo{
				Name:        entity.Id,
				Type:        entity.Definition.Name,
				Description: entity.Definition.Description,
				Properties:  propertyInfos,
			},
		)
	}

	return entityInfos
}

func propertyKindToString(k model.PropertyKind) string {
	switch k {
	case model.PropertyKindOutput:
		return "output"
	case model.PropertyKindConfig:
		return "config"
	default:
		return "input"
	}
}

func propertyTypeToString(t model.PropertyType) string {
	switch t {
	case model.PropertyTypeBool:
		return "bool"
	case model.PropertyTypeInt:
		return "int"
	case model.PropertyTypeReal:
		return "real"
	case model.PropertyTypeString:
		return "string"
	default:
		return "any"
	}
}

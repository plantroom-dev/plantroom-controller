package api

import (
	"net/http"

	"plantroom-controller/engine"
)

type dashboard struct {
	Buttons []button `json:"buttons"`
}

type button struct {
	Id    string `json:"id"`
	Label string `json:"label"`
}

func (s *Server) handleDashboard(w http.ResponseWriter, _ *http.Request) {
	buttons := []button{}
	for _, entity := range s.runner.Snapshot() {
		if entity.Definition.Name != "Button" {
			continue
		}

		buttons = append(buttons, button{Id: entity.Id, Label: label(entity)})
	}

	writeJSON(w, http.StatusOK, dashboard{Buttons: buttons})
}

func (s *Server) handlePressButton(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	entity, ok := s.runner.Entity(id)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown entity")
		return
	}

	if entity.Definition.Name != "Button" {
		writeError(w, http.StatusBadRequest, "entity is not a button")
		return
	}

	ok = s.runner.Submit(entity.Id+".Pressed", true)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown property")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func label(entity engine.EntitySnapshot) string {
	for _, property := range entity.Properties {
		if property.Definition.Name != "Label" {
			continue
		}

		if value, ok := property.Value.(string); ok && value != "" {
			return value
		}
	}

	return entity.Id
}

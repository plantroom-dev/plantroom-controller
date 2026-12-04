package api

import (
	"net/http"

	"plantroom-controller/engine"
)

type dashboard struct {
	Buttons []button `json:"buttons"`
	Toggles []toggle `json:"toggles"`
}

type button struct {
	Id    string `json:"id"`
	Label string `json:"label"`
}

type toggle struct {
	Id    string `json:"id"`
	Label string `json:"label"`
	State bool   `json:"state"`
}

func (s *Server) handleDashboard(w http.ResponseWriter, _ *http.Request) {
	buttons := []button{}
	toggles := []toggle{}
	for _, entity := range s.runner.Snapshot() {
		switch entity.Definition.Name {
		case "Button":
			buttons = append(buttons, button{Id: entity.Id, Label: label(entity)})
		case "Toggle":
			toggles = append(toggles, toggle{Id: entity.Id, Label: label(entity), State: toggleState(entity)})
		}
	}

	writeJSON(w, http.StatusOK, dashboard{Buttons: buttons, Toggles: toggles})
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

func (s *Server) handleUpdateToggle(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	state := r.URL.Query().Get("state")

	entity, ok := s.runner.Entity(id)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown entity")
		return
	}

	if entity.Definition.Name != "Toggle" {
		writeError(w, http.StatusBadRequest, "entity is not a toggle")
		return
	}

	ok = s.runner.Submit(entity.Id+".Output", state == "true")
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

func toggleState(entity engine.EntitySnapshot) bool {
	for _, property := range entity.Properties {
		if property.Definition.Name == "Output" {
			if value, ok := property.Value.(bool); ok {
				return value
			}
		}
	}
	return false
}

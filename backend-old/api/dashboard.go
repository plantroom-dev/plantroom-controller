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
	for _, component := range s.runner.Snapshot() {
		switch component.Type.Name {
		case "Button":
			buttons = append(buttons, button{Id: component.Id, Label: label(component)})
		case "Toggle":
			toggles = append(toggles, toggle{Id: component.Id, Label: label(component), State: toggleState(component)})
		}
	}

	writeJSON(w, http.StatusOK, dashboard{Buttons: buttons, Toggles: toggles})
}

func (s *Server) handlePressButton(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	component, ok := s.runner.Component(id)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown component")
		return
	}

	if component.Type.Name != "Button" {
		writeError(w, http.StatusBadRequest, "component is not a button")
		return
	}

	ok = s.runner.Submit(map[string]any{component.Id + ".Pressed": true})
	if !ok {
		writeError(w, http.StatusNotFound, "unknown property")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleUpdateToggle(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	state := r.URL.Query().Get("state")

	component, ok := s.runner.Component(id)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown component")
		return
	}

	if component.Type.Name != "Toggle" {
		writeError(w, http.StatusBadRequest, "component is not a toggle")
		return
	}

	ok = s.runner.Submit(map[string]any{component.Id + ".Output": state == "true"})
	if !ok {
		writeError(w, http.StatusNotFound, "unknown property")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func label(component engine.ComponentSnapshot) string {
	for _, property := range component.Properties {
		if property.Schema.Name != "Label" {
			continue
		}

		if value, ok := property.Value.(string); ok && value != "" {
			return value
		}
	}

	return component.Id
}

func toggleState(component engine.ComponentSnapshot) bool {
	for _, property := range component.Properties {
		if property.Schema.Name == "Output" {
			if value, ok := property.Value.(bool); ok {
				return value
			}
		}
	}
	return false
}

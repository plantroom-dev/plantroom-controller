package api

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"plantroom-controller/engine"
)

type Server struct {
	runner *engine.Runner
	uiDir  string
	mux    *http.ServeMux
}

func NewHandler(runner *engine.Runner, uiDir string) http.Handler {
	s := &Server{runner: runner, uiDir: uiDir, mux: http.NewServeMux()}

	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("GET /api/events", s.handleEvents)

	s.mux.HandleFunc("GET /api/dashboard", s.handleDashboard)
	s.mux.HandleFunc("POST /api/dashboard/buttons/{id}/press", s.handlePressButton)
	s.mux.HandleFunc("POST /api/dashboard/toggles/{id}/update", s.handleUpdateToggle)

	s.mux.Handle("/", s.uiHandler())

	return s.mux
}

func (s *Server) uiHandler() http.Handler {
	files := http.FileServer(http.Dir(s.uiDir))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		if info, err := os.Stat(filepath.Join(s.uiDir, filepath.Clean("/"+r.URL.Path))); err == nil && !info.IsDir() {
			files.ServeHTTP(w, r)
			return
		}

		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusNotFound, "not found")
			return
		}

		http.ServeFile(w, r, filepath.Join(s.uiDir, "index.html"))
	})
}

package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"plantroom-controller/engine/program"
)

func main() {
	pwd, _ := os.Getwd()
	log.Printf("Current directory: %s", pwd)
	log.Printf("Args: %v", os.Args)

	addr := flag.String("addr", "127.0.0.1:5000", "HTTP listen address")
	uiDir := flag.String("ui", "www", "directory containing the built frontend")
	programDir := flag.String("program", "program", "directory containing program YAML files")
	flag.Parse()

	files, err := program.LoadDir(*programDir)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Loaded %d program files from %s", len(files), filepath.Join(pwd, *programDir))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.Handle("/", http.FileServer(http.Dir(*uiDir)))
	server := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Serving on http://%s", *addr)
	log.Fatal(server.ListenAndServe())
}

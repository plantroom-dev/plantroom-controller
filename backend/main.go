package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"plantroom-controller/engine/program"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:5000", "HTTP listen address")
	ui := flag.String("ui-dir", "www", "directory containing the built frontend")
	configDir := flag.String("config-dir", "../concept", "directory containing controller YAML files")
	flag.Parse()

	files, err := program.LoadDir(*configDir)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Loaded %d program files from %s", len(files), *configDir)

	pwd, _ := os.Getwd()
	log.Printf("Current directory: %s", pwd)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.Handle("/", http.FileServer(http.Dir(*ui)))
	server := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Serving on http://%s", *addr)
	log.Fatal(server.ListenAndServe())
}

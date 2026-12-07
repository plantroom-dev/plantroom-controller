package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"plantroom-controller/api"
	"plantroom-controller/driver/mqtt"
	"plantroom-controller/engine"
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

	*programDir = filepath.Join(pwd, *programDir)
	files, err := program.LoadDir(*programDir)
	if err != nil {
		log.Fatal(err)
	}

	runtime, err := engine.Build(files)
	if err != nil {
		log.Fatalf("Failed to load program: %v", err)
	}

	log.Printf("Loaded %d program files from %s", len(files), *programDir)

	runner := engine.NewRunner(runtime)
	go func() {
		if err := runner.Run(context.Background()); err != nil {
			log.Fatalf("Runtime runner stopped: %v", err)
		}
	}()

	mqtt.Start(context.Background(), runner)
	server := &http.Server{
		Addr:              *addr,
		Handler:           api.NewHandler(runner, *uiDir),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Serving on http://%s", *addr)
	log.Fatal(server.ListenAndServe())
}

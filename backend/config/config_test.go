package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConcept(t *testing.T) {
	docs, err := LoadDir("../../concept")
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]Document{}
	for _, doc := range docs {
		byName[filepath.Base(doc.Path)] = doc
	}
	mb := byName["modbus.yaml"].Entities[0].Children[0]
	expr := mb.Fields["R1"]
	if mb.ID != "CWT" || expr.Tag != "!expr" || expr.Value != "DI2 && Clock" || len(mb.Fields["Registers"].Content) != 2 {
		t.Fatalf("unexpected Modbus device: %+v", mb)
	}
	zones := byName["zones.yaml"]
	if zones.Templates[0].Name != "Zone" || len(zones.Templates[0].Children) == 0 || zones.Entities[0].Fields["Humidity"].Tag != "!!null" {
		t.Fatal("missing zone definitions")
	}
}

func TestInvalidFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "broken.yml")
	if err := os.WriteFile(path, []byte("Entities: ["), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDir(dir); err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("expected error naming %s, got %v", path, err)
	}
}

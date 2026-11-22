// Package config reads controller definitions without interpreting them.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

type Document struct {
	Path      string     `yaml:"-"`
	Notes     string     `yaml:"Notes"`
	Templates []Template `yaml:"Templates"`
	Entities  []Entity   `yaml:"Entities"`
}

type Template struct {
	Name     string   `yaml:"Name"`
	Children []Entity `yaml:"Children"`
}

type Entity struct {
	ID       string   `yaml:"Id"`
	Type     string   `yaml:"Type"`
	Children []Entity `yaml:"Children"`
	// Fields contains all non-structural keys, including device-specific ones.
	// Nodes preserve nested values, explicit nulls, !expr tags and source lines.
	Fields map[string]yaml.Node `yaml:",inline"`
}

// LoadDir loads one document per .yaml or .yml file in filename order.
func LoadDir(dir string) ([]Document, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var docs []Document
	for _, entry := range entries {
		ext := filepath.Ext(entry.Name())
		if entry.IsDir() || (ext != ".yaml" && ext != ".yml") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		doc := Document{Path: path}
		if err := yaml.Unmarshal(data, &doc); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

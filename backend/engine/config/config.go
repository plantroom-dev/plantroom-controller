package config

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"go.yaml.in/yaml/v3"
)

type Document struct {
	Path      string
	Notes     string
	Templates []Template
	Entities  []Entity
}

type Template struct {
	Name     string
	Children []Entity
}

type Entity struct {
	Id       string
	Type     string
	Children []Entity
	Fields   map[string]Value
}

type Value struct {
	Expression bool
	Data       any
	Line       int
}

func Parse(source, path string) (*Document, error) {
	var raw documentDoc
	if err := yaml.Unmarshal([]byte(source), &raw); err != nil {
		return nil, err
	}

	doc, err := raw.export(path)
	if err != nil {
		return nil, err
	}

	return &doc, nil
}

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

		doc, err := Parse(string(data), path)
		if err != nil {
			return nil, err
		}

		docs = append(docs, *doc)
	}

	return docs, nil
}

type documentDoc struct {
	Notes     string        `yaml:"Notes"`
	Templates []templateDoc `yaml:"Templates"`
	Entities  []entityDoc   `yaml:"Entities"`
}

type templateDoc struct {
	Name     string      `yaml:"Name"`
	Children []entityDoc `yaml:"Children"`
}

type entityDoc struct {
	ID       string               `yaml:"Id"`
	Type     string               `yaml:"Type"`
	Children []entityDoc          `yaml:"Children"`
	Fields   map[string]yaml.Node `yaml:",inline"`
}

func (d documentDoc) export(path string) (Document, error) {
	doc := Document{Path: path, Notes: d.Notes}
	for i, t := range d.Templates {
		children, err := exportEntities(t.Children, fmt.Sprintf("Templates[%d].Children", i))
		if err != nil {
			return Document{}, err
		}
		doc.Templates = append(doc.Templates, Template{Name: t.Name, Children: children})
	}
	entities, err := exportEntities(d.Entities, "Entities")
	if err != nil {
		return Document{}, err
	}
	doc.Entities = entities
	return doc, nil
}

func exportEntities(raws []entityDoc, where string) ([]Entity, error) {
	if len(raws) == 0 {
		// We're intentionally using nil instead of an empty slice to allow us to use reflect.DeepEqual in unit tests.
		return nil, nil
	}

	entities := make([]Entity, 0, len(raws))
	for i, raw := range raws {
		e, err := exportEntity(raw, fmt.Sprintf("%s[%d]", where, i))
		if err != nil {
			return nil, err
		}
		entities = append(entities, e)
	}
	return entities, nil
}

func exportEntity(raw entityDoc, path string) (Entity, error) {
	e := Entity{Id: raw.ID, Type: raw.Type}
	children, err := exportEntities(raw.Children, path+".Children")
	if err != nil {
		return Entity{}, err
	}
	e.Children = children

	// We're intentionally keeping the fields nil if empty to allow us to use reflect.DeepEqual in unit tests.
	if len(raw.Fields) > 0 {
		e.Fields = make(map[string]Value, len(raw.Fields))
		for _, name := range slices.Sorted(maps.Keys(raw.Fields)) {
			v, err := exportValue(raw.Fields[name])
			if err != nil {
				return Entity{}, fmt.Errorf("%s.%s: %w", path, name, err)
			}
			e.Fields[name] = v
		}
	}

	return e, nil
}

func exportValue(n yaml.Node) (Value, error) {
	if n.Tag == "!expr" {
		if n.Kind != yaml.ScalarNode {
			return Value{}, fmt.Errorf("!expr expects a scalar")
		}
		return Value{Expression: true, Data: n.Value, Line: n.Line}, nil
	}
	var data any
	if err := n.Decode(&data); err != nil {
		return Value{}, err
	}
	return Value{Data: data, Line: n.Line}, nil
}

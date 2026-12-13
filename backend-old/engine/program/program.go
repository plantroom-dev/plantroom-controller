package program

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"go.yaml.in/yaml/v3"
)

type File struct {
	Path       string
	Notes      string
	Templates  []Template
	Components []Component
}

type Template struct {
	Name     string
	Children []Component
}

type Component struct {
	Id       string
	Type     string
	Notes    string
	Children []Component
	Fields   map[string]Value
}

type Value struct {
	Expression bool
	Data       any
	Line       int
}

func Parse(source, path string) (*File, error) {
	var raw rawFile
	if err := yaml.Unmarshal([]byte(source), &raw); err != nil {
		return nil, err
	}

	file, err := raw.export(path)
	if err != nil {
		return nil, err
	}

	return &file, nil
}

func LoadDir(dir string) ([]*File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}

		return nil, err
	}

	var files []*File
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

		file, err := Parse(string(data), path)
		if err != nil {
			return nil, err
		}

		files = append(files, file)
	}

	return files, nil
}

type rawFile struct {
	Notes      string         `yaml:"Notes"`
	Templates  []rawTemplate  `yaml:"Templates"`
	Components []rawComponent `yaml:"Components"`
}

type rawTemplate struct {
	Name     string         `yaml:"Name"`
	Children []rawComponent `yaml:"Children"`
}

type rawComponent struct {
	Id       string               `yaml:"Id"`
	Type     string               `yaml:"Type"`
	Notes    string               `yaml:"Notes"`
	Children []rawComponent       `yaml:"Children"`
	Fields   map[string]yaml.Node `yaml:",inline"`
}

func (d rawFile) export(path string) (File, error) {
	file := File{Path: path, Notes: d.Notes}
	for i, t := range d.Templates {
		children, err := exportComponents(t.Children, fmt.Sprintf("Templates[%d].Children", i))
		if err != nil {
			return File{}, err
		}
		file.Templates = append(file.Templates, Template{Name: t.Name, Children: children})
	}
	components, err := exportComponents(d.Components, "Components")
	if err != nil {
		return File{}, err
	}
	file.Components = components
	return file, nil
}

func exportComponents(raws []rawComponent, where string) ([]Component, error) {
	if len(raws) == 0 {
		// We're intentionally using nil instead of an empty slice to allow us to use reflect.DeepEqual in unit tests.
		return nil, nil
	}

	components := make([]Component, 0, len(raws))
	for i, raw := range raws {
		e, err := exportComponent(raw, fmt.Sprintf("%s[%d]", where, i))
		if err != nil {
			return nil, err
		}
		components = append(components, e)
	}
	return components, nil
}

func exportComponent(raw rawComponent, path string) (Component, error) {
	e := Component{Id: raw.Id, Type: raw.Type, Notes: raw.Notes}
	children, err := exportComponents(raw.Children, path+".Children")
	if err != nil {
		return Component{}, err
	}
	e.Children = children

	// We're intentionally keeping the fields nil if empty to allow us to use reflect.DeepEqual in unit tests.
	if len(raw.Fields) > 0 {
		e.Fields = make(map[string]Value, len(raw.Fields))
		for _, name := range slices.Sorted(maps.Keys(raw.Fields)) {
			v, err := exportValue(raw.Fields[name])
			if err != nil {
				return Component{}, fmt.Errorf("%s.%s: %w", path, name, err)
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

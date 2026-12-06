package engine

import (
	"fmt"
	"regexp"

	"plantroom-controller/engine/expr"
	"plantroom-controller/engine/model"
	"plantroom-controller/engine/program"
)

var identifier = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func Build(files []*program.File) (*Runtime, error) {
	components := map[string]model.Component{}
	for _, file := range files {
		if len(file.Templates) > 0 {
			return nil, fmt.Errorf("%s: templates not supported", file.Path)
		}

		for i, component := range file.Components {
			if component.Id == "" {
				return nil, fmt.Errorf("%s: Components[%d]: missing Id", file.Path, i)
			}

			if !identifier.MatchString(component.Id) {
				return nil, fmt.Errorf("%s: Components[%d]: invalid Id %q", file.Path, i, component.Id)
			}

			if _, ok := components[component.Id]; ok {
				return nil, fmt.Errorf("%s: duplicate Id %q", file.Path, component.Id)
			}

			if len(component.Children) > 0 {
				return nil, fmt.Errorf("%s: %s: children not supported", file.Path, component.Id)
			}

			definition, ok := model.ComponentTypes[component.Type]
			if !ok {
				return nil, fmt.Errorf("%s: %s: unknown Type %q", file.Path, component.Id, component.Type)
			}

			components[component.Id] = definition.New()
		}
	}

	r := NewRuntime(components)
	for _, file := range files {
		for _, component := range file.Components {
			for key, value := range component.Fields {
				if key == "Notes" {
					continue
				}

				path := component.Id + "." + key
				if err := r.configure(path, value); err != nil {
					return nil, fmt.Errorf("%s:%d: %s: %w", file.Path, value.Line, path, err)
				}
			}
		}
	}

	return r, nil
}

func (r *Runtime) configure(path string, value program.Value) error {
	prop, ok := r.Lookup(path)
	if !ok {
		return fmt.Errorf("unknown property")
	}

	if prop.Schema.Kind == model.PropertyKindOutput {
		return fmt.Errorf("cannot configure an output")
	}

	if value.Expression {
		src, _ := value.Data.(string)
		expression, err := expr.Parse(src)
		if err != nil {
			return err
		}

		for _, dependency := range expression.Dependencies() {
			if _, ok := r.Lookup(dependency); !ok {
				return fmt.Errorf("unknown reference %q", dependency)
			}
		}

		r.Bind(prop, expression)
		return nil
	}

	ok = prop.Set(value.Data)
	if !ok {
		return fmt.Errorf("invalid value")
	}

	return nil
}

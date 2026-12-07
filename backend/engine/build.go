package engine

import (
	"fmt"
	"regexp"

	"plantroom-controller/engine/component"
	"plantroom-controller/engine/expr"
	"plantroom-controller/engine/program"
)

var identifier = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func Build(files []*program.File) (*Runtime, error) {
	components := map[string]component.Instance{}
	for _, file := range files {
		if len(file.Templates) > 0 {
			return nil, fmt.Errorf("%s: templates not supported", file.Path)
		}

		for i, c := range file.Components {
			if c.Id == "" {
				return nil, fmt.Errorf("%s: Components[%d]: missing Id", file.Path, i)
			}

			if !identifier.MatchString(c.Id) {
				return nil, fmt.Errorf("%s: Components[%d]: invalid Id %q", file.Path, i, c.Id)
			}

			if _, ok := components[c.Id]; ok {
				return nil, fmt.Errorf("%s: duplicate Id %q", file.Path, c.Id)
			}

			if len(c.Children) > 0 {
				return nil, fmt.Errorf("%s: %s: children not supported", file.Path, c.Id)
			}

			componentType, ok := component.Types[c.Type]
			if !ok {
				return nil, fmt.Errorf("%s: %s: unknown Type %q", file.Path, c.Id, c.Type)
			}

			components[c.Id] = componentType.New()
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

	if prop.Schema.Kind == component.PropertyKindOutput {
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

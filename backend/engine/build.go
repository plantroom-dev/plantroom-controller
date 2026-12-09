package engine

import (
	"fmt"

	"plantroom-controller/engine/component"
	"plantroom-controller/engine/expr"
	"plantroom-controller/engine/program"
)

func Build(files []*program.File) (*Runtime, error) {
	components := map[string]component.Instance{}
	for _, file := range files {
		if len(file.Templates) > 0 {
			return nil, fmt.Errorf("%s: templates not supported", file.Path)
		}

		for i, spec := range file.Components {
			if spec.Id == "" {
				return nil, fmt.Errorf("%s: Components[%d]: missing Id", file.Path, i)
			}

			if !component.IsIdentifier(spec.Id) {
				return nil, fmt.Errorf("%s: Components[%d]: invalid Id %q", file.Path, i, spec.Id)
			}

			if _, ok := components[spec.Id]; ok {
				return nil, fmt.Errorf("%s: duplicate Id %q", file.Path, spec.Id)
			}

			if len(spec.Children) > 0 {
				return nil, fmt.Errorf("%s: %s: children not supported", file.Path, spec.Id)
			}

			componentType, ok := component.Types[spec.Type]
			if !ok {
				return nil, fmt.Errorf("%s: %s: unknown Type %q", file.Path, spec.Id, spec.Type)
			}

			// Create and initialize component
			comp := componentType.New()
			for _, prop := range comp.GetProperties() {
				if prop.Schema.Kind != component.PropertyKindConfig {
					continue
				}

				value, ok := spec.Fields[prop.Schema.Name]
				if !ok {
					continue
				}

				ok = prop.Set(value.Data)
				if !ok {
					return nil, fmt.Errorf("%s:%d: %s.%s: Invalid configuration value", file.Path, value.Line, spec.Id, prop.Schema.Name)
				}
			}

			comp.Initialize()
			components[spec.Id] = comp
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
				if err := r.setProperty(path, value); err != nil {
					return nil, fmt.Errorf("%s:%d: %s: %w", file.Path, value.Line, path, err)
				}
			}
		}
	}

	return r, nil
}

func (r *Runtime) setProperty(path string, value program.Value) error {
	prop, ok := r.Lookup(path)
	if !ok {
		return fmt.Errorf("unknown property")
	}

	if prop.Schema.Kind == component.PropertyKindConfig {
		// We already initialized the component before, we can ignore configuration properties.
		return nil
	}

	if prop.Schema.Kind == component.PropertyKindOutput {
		return fmt.Errorf("cannot set the value of an output")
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

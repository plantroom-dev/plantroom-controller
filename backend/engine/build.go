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
	entities := map[string]model.Entity{}
	for _, file := range files {
		if len(file.Templates) > 0 {
			return nil, fmt.Errorf("%s: templates not supported", file.Path)
		}

		for i, entity := range file.Entities {
			if entity.Id == "" {
				return nil, fmt.Errorf("%s: Entities[%d]: missing Id", file.Path, i)
			}

			if !identifier.MatchString(entity.Id) {
				return nil, fmt.Errorf("%s: Entities[%d]: invalid Id %q", file.Path, i, entity.Id)
			}

			if _, ok := entities[entity.Id]; ok {
				return nil, fmt.Errorf("%s: duplicate Id %q", file.Path, entity.Id)
			}

			if len(entity.Children) > 0 {
				return nil, fmt.Errorf("%s: %s: children not supported", file.Path, entity.Id)
			}

			definition, ok := model.EntityDefinitions[entity.Type]
			if !ok {
				return nil, fmt.Errorf("%s: %s: unknown Type %q", file.Path, entity.Id, entity.Type)
			}

			entities[entity.Id] = definition.New()
		}
	}

	r := NewRuntime(entities)
	for _, file := range files {
		for _, entity := range file.Entities {
			for key, value := range entity.Fields {
				if key == "Notes" {
					continue
				}

				path := entity.Id + "." + key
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

	if prop.Definition.Kind == model.PropertyKindOutput {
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

	ok = setProperty(prop, value.Data)
	if !ok {
		return fmt.Errorf("invalid value")
	}

	return nil
}

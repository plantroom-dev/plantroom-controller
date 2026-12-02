package engine

import (
	"plantroom-controller/engine/expr"
	"plantroom-controller/engine/model"
)

type EntitySnapshot struct {
	Id         string
	Definition *model.EntityDefinition
	Properties []PropertySnapshot
}

type PropertySnapshot struct {
	Path       string
	Definition *model.PropertyDefinition
	Value      any
}

type Write struct {
	Path  string
	Value any
}

type binding struct {
	target     *model.Property
	expression *expr.Expression
	pending    any
}

type Runtime struct {
	entities   map[string]model.Entity
	properties map[string]*model.Property
	paths      map[*model.Property]string
	bindings   []binding
}

func NewRuntime(entities map[string]model.Entity) *Runtime {
	r := &Runtime{
		entities:   entities,
		properties: map[string]*model.Property{},
		paths:      map[*model.Property]string{},
	}

	for name, entity := range entities {
		definition := entity.Definition()
		for _, property := range entity.GetProperties() {
			path := name + "." + property.Definition.Name
			r.properties[path] = property
			r.paths[property] = path

			if property.Definition == definition.Primary {
				r.properties[name] = property
			}
		}
	}

	return r
}

func (r *Runtime) Lookup(path string) (*model.Property, bool) {
	p, ok := r.properties[path]
	return p, ok
}

func (r *Runtime) Snapshot() []EntitySnapshot {
	entitySnapshots := make([]EntitySnapshot, 0, len(r.entities))
	for id, entity := range r.entities {
		entitySnapshots = append(entitySnapshots, entityToSanpshot(id, entity))
	}

	return entitySnapshots
}

func (r *Runtime) Entity(id string) (EntitySnapshot, bool) {
	entity, ok := r.entities[id]
	if !ok {
		return EntitySnapshot{}, false
	}

	return entityToSanpshot(id, entity), true
}

func (r *Runtime) Bind(target *model.Property, expression *expr.Expression) {
	r.bindings = append(r.bindings, binding{target: target, expression: expression})
}

func (r *Runtime) Tick(dt int, changes map[string]any, writes ...Write) {
	// Clear changed flags
	for _, p := range r.properties {
		p.Changed = false
	}

	// Evaluate expressions
	for i := range r.bindings {
		b := &r.bindings[i]
		b.pending = b.expression.Eval(r.resolve)
	}
	for _, b := range r.bindings {
		b.target.Set(b.pending)
		if b.target.Changed {
			changes[r.paths[b.target]] = b.target.Value()
		}
	}

	// Update entities
	for _, e := range r.entities {
		e.Update(dt)
		for _, p := range e.GetProperties() {
			if p.Changed {
				changes[r.paths[p]] = p.Value()
			}
		}
	}

	// Apply external inputs
	for _, w := range writes {
		prop, ok := r.properties[w.Path]
		if ok {
			prop.Set(w.Value)
			if prop.Changed {
				changes[w.Path] = prop.Value()
			}
		}
	}
}

func (r *Runtime) resolve(name string) any {
	return r.properties[name].Value()
}

func entityToSanpshot(id string, entity model.Entity) EntitySnapshot {
	properties := entity.GetProperties()
	propertySnapshots := make([]PropertySnapshot, 0, len(properties))

	for _, property := range properties {
		propertySnapshots = append(
			propertySnapshots,
			PropertySnapshot{
				Path:       id + "." + property.Definition.Name,
				Definition: property.Definition,
				Value:      property.Value()},
		)
	}

	return EntitySnapshot{
		Id:         id,
		Definition: entity.Definition(),
		Properties: propertySnapshots,
	}
}

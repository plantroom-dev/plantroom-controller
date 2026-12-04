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

	bindings        map[*model.Property]*binding
	dependents      map[*model.Property][]*model.Property
	dirtyProperties map[*model.Property]struct{}
}

func NewRuntime(entities map[string]model.Entity) *Runtime {
	r := &Runtime{
		entities:   entities,
		properties: map[string]*model.Property{},
		paths:      map[*model.Property]string{},

		bindings:        map[*model.Property]*binding{},
		dependents:      map[*model.Property][]*model.Property{},
		dirtyProperties: map[*model.Property]struct{}{},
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
	binding := &binding{target: target, expression: expression}
	for _, path := range expression.Dependencies() {
		prop := r.properties[path]
		r.dependents[prop] = append(r.dependents[prop], target)
	}

	r.bindings[target] = binding
	r.dirtyProperties[target] = struct{}{}
}

func (r *Runtime) Tick(now int64, changes map[string]any, writes ...Write) {
	// Clear changed flags and collect dirty expressions
	dirtyBindings := map[*binding]struct{}{}
	for p := range r.dirtyProperties {
		p.Changed = false
		for _, d := range r.dependents[p] {
			b := r.bindings[d]
			dirtyBindings[b] = struct{}{}
		}
	}

	// Evaluate expressions
	for b := range dirtyBindings {
		b.pending = b.expression.Eval(r.resolve)
	}

	// Apply pending expression updates
	clear(r.dirtyProperties)
	for b := range dirtyBindings {
		b.target.Set(b.pending)
		if b.target.Changed {
			changes[r.paths[b.target]] = b.target.Value()
			r.dirtyProperties[b.target] = struct{}{}
		}
	}

	// Update entities
	for _, e := range r.entities {
		e.Update(now)
		for _, p := range e.GetProperties() {
			if p.Changed {
				changes[r.paths[p]] = p.Value()
				r.dirtyProperties[p] = struct{}{}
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
				r.dirtyProperties[prop] = struct{}{}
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

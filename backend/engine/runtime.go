package engine

import (
	"math"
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

// Represents errors that occurs during runtime execution caused by the user-defined program.
type RuntimeError struct {
	Message string
}

// TODO: do we actually need this type?
type binding struct {
	target     *model.Property
	expression *expr.Expression
}

type Runtime struct {
	entities   map[string]model.Entity
	properties map[string]*model.Property
	paths      map[*model.Property]string

	bindings      map[*model.Property]*binding
	dependents    map[*model.Property][]*binding
	dirtyBindings map[*binding]struct{}

	// A temporary storage for expression evaluation. When we reevaluate the dirty expressions, we first store the
	// results in this temporary storage and then we update all the properties at once. This way the evaluation is
	// independent from order. We have this map here to avoid allocation in each step.
	pending map[*model.Property]any

	parents     map[*model.Property]model.Entity
	nextUpdates map[model.Entity]int64
}

func NewRuntime(entities map[string]model.Entity) *Runtime {
	r := &Runtime{
		entities:   entities,
		properties: map[string]*model.Property{},
		paths:      map[*model.Property]string{},

		bindings:      map[*model.Property]*binding{},
		dependents:    map[*model.Property][]*binding{},
		dirtyBindings: map[*binding]struct{}{},
		pending:       map[*model.Property]any{},

		parents:     map[*model.Property]model.Entity{},
		nextUpdates: map[model.Entity]int64{},
	}

	for name, entity := range entities {
		definition := entity.Definition()
		for _, property := range entity.GetProperties() {
			path := name + "." + property.Definition.Name
			r.properties[path] = property
			r.paths[property] = path
			r.parents[property] = entity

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
		r.dependents[prop] = append(r.dependents[prop], binding)
	}

	r.bindings[target] = binding
	r.dirtyBindings[binding] = struct{}{}
}

func (r *Runtime) Apply(now int64, changes map[string]any, input map[string]any) []RuntimeError {
	var errors []RuntimeError

	// Apply external inputs
	for path, value := range input {
		prop, ok := r.properties[path]
		if !ok {
			errors = append(errors, RuntimeError{Message: "Invalid path: " + path})
			continue
		}

		if prop.Definition.Kind != model.PropertyKindOutput {
			errors = append(errors, RuntimeError{Message: "Cannot update input or config property: " + path})
			continue
		}

		ok = prop.Set(value)
		if !ok {
			errors = append(errors, RuntimeError{Message: "Failed to update property: " + path})
		}

		if prop.Changed() {
			// We reset the Changed flag. Entities don't need it for output properties and this way the Changed flag
			// will clearly identify if an output property was changed by the entity Update call.
			prop.Commit()
			r.nextUpdates[r.parents[prop]] = now
			changes[r.paths[prop]] = prop.Value()
			for _, d := range r.dependents[prop] {
				r.dirtyBindings[d] = struct{}{}
			}
		}
	}

	return errors
}

func (r *Runtime) Step(now int64, changes map[string]any) (int64, []RuntimeError) {
	var errors []RuntimeError

	// We evaluate expressions repeatedly until they converge to a stable state.
	// We want to make sure that longer paths (e.g. through Values) are not delayed compared to shorter paths,
	// otherwise the user would need to fight race conditions and they might need to introduce unneded Values just to
	// fix timing issues.
	for i := 0; len(r.dirtyBindings) > 0; i++ {
		if i >= 100 {
			clear(r.dirtyBindings)
			errors = append(errors, RuntimeError{Message: "Expressions did not converge."})
			break
		}

		// Evaluate expressions
		clear(r.pending)
		for b := range r.dirtyBindings {
			r.pending[b.target] = b.expression.Eval(r.resolve)
		}

		// Apply pending expression updates
		clear(r.dirtyBindings)
		for prop, value := range r.pending {
			oldValue := prop.Value()
			ok := prop.Set(value)
			if !ok {
				errors = append(errors, RuntimeError{Message: "Failed to update property: " + r.paths[prop]})
			}

			// We're not relying on prop.Changed for change detection, because a recursive expression flips the Changed
			// flag to true and then it has to reevaluate itself again. We have to check if the value changes after
			// additional iterations, otherwise we would keep iterating over the same expression again and again even
			// if the value no longer changes.
			if prop.Value() != oldValue {
				r.nextUpdates[r.parents[prop]] = now
				for _, d := range r.dependents[prop] {
					r.dirtyBindings[d] = struct{}{}
				}
			}
		}
	}

	// Find due entities
	var dueEntities []model.Entity
	for entity, due := range r.nextUpdates {
		if due <= now {
			dueEntities = append(dueEntities, entity)
		}
	}

	// Update entities.
	for _, e := range dueEntities {
		due := e.Update(now)
		if due != math.MaxInt64 {
			r.nextUpdates[e] = due
		} else {
			delete(r.nextUpdates, e)
		}

		for _, prop := range e.GetProperties() {
			if prop.Changed() {
				// Expressions update inputs, entities update outputs. We collect all of them to publish the changed
				// values, but we only need to mark dependent expressions of output properties. Input properties were
				// completely handled in the expression update phase.
				prop.Commit()
				changes[r.paths[prop]] = prop.Value()
				if prop.Definition.Kind == model.PropertyKindOutput {
					for _, d := range r.dependents[prop] {
						r.dirtyBindings[d] = struct{}{}
					}
				}
			}
		}
	}

	// Calculate next update. If there are dirty bindings, we return `now` to continue the update loop, otherwise we
	// return the minimum timestamp of scheduled entities.
	minDue := now
	if len(r.dirtyBindings) == 0 {
		minDue = math.MaxInt64
		for _, due := range r.nextUpdates {
			if due < minDue {
				minDue = due
			}
		}
	}

	return minDue, errors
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

package engine

import (
	"math"
	"plantroom-controller/engine/component"
	"plantroom-controller/engine/expr"
)

type ComponentSnapshot struct {
	Id         string
	Type       *component.Type
	Properties []PropertySnapshot
}

type PropertySnapshot struct {
	Path   string
	Schema *component.PropertySchema
	Value  any
}

// Represents errors that occurs during runtime execution caused by the user-defined program.
type RuntimeError struct {
	Message string
}

// TODO: do we actually need this type?
type binding struct {
	target     *component.Property
	expression *expr.Expression
}

type Runtime struct {
	components map[string]component.Instance
	properties map[string]*component.Property
	paths      map[*component.Property]string

	bindings      map[*component.Property]*binding
	dependents    map[*component.Property][]*binding
	dirtyBindings map[*binding]struct{}

	// A temporary storage for expression evaluation. When we reevaluate the dirty expressions, we first store the
	// results in this temporary storage and then we update all the properties at once. This way the evaluation is
	// independent from order. We have this map here to avoid allocation in each step.
	pending map[*component.Property]any

	parents     map[*component.Property]component.Instance
	nextUpdates map[component.Instance]int64
}

func NewRuntime(components map[string]component.Instance) *Runtime {
	r := &Runtime{
		components: components,
		properties: map[string]*component.Property{},
		paths:      map[*component.Property]string{},

		bindings:      map[*component.Property]*binding{},
		dependents:    map[*component.Property][]*binding{},
		dirtyBindings: map[*binding]struct{}{},
		pending:       map[*component.Property]any{},

		parents:     map[*component.Property]component.Instance{},
		nextUpdates: map[component.Instance]int64{},
	}

	for name, component := range components {
		definition := component.Type()

		// We mark all components so they will be updated immediately, even if they don't have a binding.
		r.nextUpdates[component] = 0
		for _, property := range component.Properties() {
			path := name + "." + property.Schema.Name
			r.properties[path] = property
			r.paths[property] = path
			r.parents[property] = component

			if property.Schema == definition.Primary {
				r.properties[name] = property
			}
		}
	}

	return r
}

func (r *Runtime) Lookup(path string) (*component.Property, bool) {
	p, ok := r.properties[path]
	return p, ok
}

func (r *Runtime) Snapshot() []ComponentSnapshot {
	componentSnapshots := make([]ComponentSnapshot, 0, len(r.components))
	for id, component := range r.components {
		componentSnapshots = append(componentSnapshots, componentToSanpshot(id, component))
	}

	return componentSnapshots
}

func (r *Runtime) Component(id string) (ComponentSnapshot, bool) {
	component, ok := r.components[id]
	if !ok {
		return ComponentSnapshot{}, false
	}

	return componentToSanpshot(id, component), true
}

func (r *Runtime) Bind(target *component.Property, expression *expr.Expression) {
	binding := &binding{target: target, expression: expression}
	for _, path := range expression.Dependencies() {
		prop := r.properties[path]
		r.dependents[prop] = append(r.dependents[prop], binding)
	}

	r.bindings[target] = binding
	r.dirtyBindings[binding] = struct{}{}
}

func (r *Runtime) Apply(now int64, changes map[string]any, input map[string]any) (bool, []RuntimeError) {
	var errors []RuntimeError
	changed := false

	// Apply external inputs
	for path, value := range input {
		prop, ok := r.properties[path]
		if !ok {
			errors = append(errors, RuntimeError{Message: "Invalid path: " + path})
			continue
		}

		if prop.Schema.Kind != component.PropertyKindOutput {
			errors = append(errors, RuntimeError{Message: "Cannot update input or config property: " + path})
			continue
		}

		ok = prop.Set(value)
		if !ok {
			errors = append(errors, RuntimeError{Message: "Failed to update property: " + path})
		}

		if prop.Changed() {
			// We reset the Changed flag. Components don't need it for output properties and this way the Changed flag
			// will clearly identify if an output property was changed by the component Update call.
			prop.Commit()
			changed = true
			r.nextUpdates[r.parents[prop]] = now
			changes[r.paths[prop]] = prop.Value()
			for _, d := range r.dependents[prop] {
				r.dirtyBindings[d] = struct{}{}
			}
		}
	}

	return changed, errors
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

	// Find due components
	var dueComponents []component.Instance
	for component, due := range r.nextUpdates {
		if due <= now {
			dueComponents = append(dueComponents, component)
		}
	}

	// Update components.
	for _, c := range dueComponents {
		due := c.Update(now)
		if due != math.MaxInt64 {
			r.nextUpdates[c] = due
		} else {
			delete(r.nextUpdates, c)
		}

		for _, prop := range c.Properties() {
			if prop.Changed() {
				// Expressions update inputs, components update outputs. We collect all of them to publish the changed
				// values, but we only need to mark dependent expressions of output properties. Input properties were
				// completely handled in the expression update phase.
				prop.Commit()
				changes[r.paths[prop]] = prop.Value()
				if prop.Schema.Kind == component.PropertyKindOutput {
					for _, d := range r.dependents[prop] {
						r.dirtyBindings[d] = struct{}{}
					}
				}
			}
		}
	}

	// Calculate next update. If there are dirty bindings, we return `now` to continue the update loop, otherwise we
	// return the minimum timestamp of scheduled components.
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

func componentToSanpshot(id string, component component.Instance) ComponentSnapshot {
	properties := component.Properties()
	propertySnapshots := make([]PropertySnapshot, 0, len(properties))

	for _, property := range properties {
		propertySnapshots = append(
			propertySnapshots,
			PropertySnapshot{
				Path:   id + "." + property.Schema.Name,
				Schema: property.Schema,
				Value:  property.Value()},
		)
	}

	return ComponentSnapshot{
		Id:         id,
		Type:       component.Type(),
		Properties: propertySnapshots,
	}
}

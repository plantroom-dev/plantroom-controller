package engine

import (
	"math"

	"plantroom-controller/engine/expr"
	"plantroom-controller/engine/model"
)

type Write struct {
	Property *model.Property
	Value    any
}

type binding struct {
	target     *model.Property
	expression *expr.Expression
	pending    any
}

type Runtime struct {
	entities   []model.Entity
	properties []*model.Property
	byName     map[string]*model.Property
	bindings   []binding
}

func NewRuntime(entities map[string]model.Entity) *Runtime {
	r := &Runtime{
		byName: map[string]*model.Property{},
	}

	for name, entity := range entities {
		r.entities = append(r.entities, entity)
		definition := entity.Definition()
		for _, property := range entity.GetProperties() {
			path := name + "." + property.Definition.Name
			r.properties = append(r.properties, property)
			r.byName[path] = property

			if property.Definition == definition.Primary {
				r.byName[name] = property
			}
		}
	}

	return r
}

func (r *Runtime) Bind(target *model.Property, expression *expr.Expression) {
	r.bindings = append(r.bindings, binding{target: target, expression: expression})
}

func (r *Runtime) Tick(dt int, writes ...Write) {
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
		setProperty(b.target, b.pending)
	}

	// Update entities
	for _, e := range r.entities {
		e.Update(dt)
	}

	// Apply external inputs
	for _, w := range writes {
		setProperty(w.Property, w.Value)
	}
}

func setProperty(prop *model.Property, value any) {
	switch prop.Definition.Type {
	case model.PropertyTypeBool:
		value = expr.Truthy(value)
	case model.PropertyTypeInt:
		if _, ok := value.(int); !ok {
			value = nil
		} else if f, ok := value.(float64); ok {
			f = math.Trunc(f)
			if f >= float64(math.MinInt) && f < -float64(math.MinInt) {
				value = int(f)
			} else {
				value = nil
			}
		} else {
			value = nil
		}
	}

	prop.Set(value)
}

func (r *Runtime) resolve(name string) any {
	return r.byName[name].Value()
}

package engine

import (
	"math"

	"plantroom-controller/engine/expr"
	"plantroom-controller/engine/model"
)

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

func (r *Runtime) Lookup(path string) (*model.Property, bool) {
	p, ok := r.byName[path]
	return p, ok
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
		prop, ok := r.byName[w.Path]
		if ok {
			setProperty(prop, w.Value)
		}
	}
}

func setProperty(prop *model.Property, value any) bool {
	if value == nil {
		prop.Set(nil)
		return true
	}

	switch prop.Definition.Type {
	case model.PropertyTypeBool:
		value = expr.Truthy(value)
	case model.PropertyTypeInt:
		switch v := value.(type) {
		case int:
		case float64:
			v = math.Trunc(v)
			if v >= float64(math.MinInt) && v < -float64(math.MinInt) {
				value = int(v)
			} else {
				value = nil
			}
		default:
			value = nil
		}
	case model.PropertyTypeString:
		if _, ok := value.(string); !ok {
			value = nil
		}
	case model.PropertyTypeReal:
		switch v := value.(type) {
		case int:
			value = float64(v)
		case float64:
		default:
			value = nil
		}
	}

	prop.Set(value)
	return value != nil
}

func (r *Runtime) resolve(name string) any {
	return r.byName[name].Value()
}

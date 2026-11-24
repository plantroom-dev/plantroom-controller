package engine

import (
	"plantroom-controller/engine/model"
	"time"
)

type Write struct {
	Property *model.Property
	Value    any
}

type binding struct {
	target *model.Property
	eval   func() any

	// Temporary storage for the evaluation result until all the expressions are caculated
	pending any
}

type Runtime struct {
	entities   []model.Entity
	properties []*model.Property
	bindings   []binding
}

func NewRuntime(entities ...model.Entity) *Runtime {
	var all []*model.Property
	for _, e := range entities {
		all = append(all, e.GetProperties()...)
	}

	return &Runtime{entities: entities, properties: all}
}

func (r *Runtime) Bind(target *model.Property, eval func() any) {
	r.bindings = append(r.bindings, binding{target: target, eval: eval})
}

func (r *Runtime) Tick(dt time.Duration, writes ...Write) {
	// Clear changed flags
	for _, p := range r.properties {
		p.Changed = false
	}

	// Apply external inputs
	for _, w := range writes {
		w.Property.Value = w.Value
	}

	// Evaluate expressions
	for i := range r.bindings {
		b := &r.bindings[i]
		b.pending = b.eval()
	}
	for _, b := range r.bindings {
		if b.target.Value != b.pending {
			b.target.Value = b.pending
			b.target.Changed = true
		}
	}

	// Update entities
	for _, e := range r.entities {
		e.Update(dt)
	}
}

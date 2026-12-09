package engine

import (
	"context"
	"errors"
	"log"
	"math"
	"sync"
	"time"
)

type Runner struct {
	runtime       *Runtime
	mu            sync.Mutex
	running       bool
	subscriptions map[*func(map[string]any)]struct{}
	inputs        chan map[string]any
}

func NewRunner(r *Runtime) *Runner {
	return &Runner{
		runtime:       r,
		subscriptions: map[*func(map[string]any)]struct{}{},
		inputs:        make(chan map[string]any),
	}
}

func (r *Runner) Submit(values map[string]any) bool {
	for path := range values {
		if r.runtime.properties[path] == nil {
			return false
		}
	}

	r.inputs <- values
	return true
}

func (r *Runner) Snapshot() []ComponentSnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.runtime.Snapshot()
}

func (r *Runner) Component(id string) (ComponentSnapshot, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.runtime.Component(id)
}

func (r *Runner) Subscribe(callback func(map[string]any)) ([]ComponentSnapshot, func()) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.subscriptions[&callback] = struct{}{}
	return r.runtime.Snapshot(), func() {
		r.mu.Lock()
		defer r.mu.Unlock()

		delete(r.subscriptions, &callback)
	}
}

func (r *Runner) Run(ctx context.Context) error {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return errors.New("runner already started")
	}

	now := time.Now().UnixMilli()
	due := r.update(now, now, nil)
	r.running = true
	r.mu.Unlock()

	for {
		var input map[string]any
		select {
		case <-ctx.Done():
			r.mu.Lock()
			r.running = false
			r.mu.Unlock()

			return ctx.Err()
		case <-time.After(time.Until(time.UnixMilli(due))):
		case input = <-r.inputs:
		}

		r.mu.Lock()
		now := time.Now().UnixMilli()
		if now > due {
			// This means we're late. It's completely normal to be late by 1 ms here and there, but it might indicate
			// that we're overloaded and we can't keep up with the updates. Either way we want to work with the due
			// timestamp to keep the simulation deterministic. We were supposed to be here at the due timestamp and we
			// act like that's the case. The next delays will hopefully compansate.
			// TODO: If we lag more than a certain threshold, jump to the current time and persist the time jump so it
			// can be replayed. This is the only way to handle lagging and keep the simulation deterministic.
			now = due
		}

		due = r.update(due, now, input)
		r.mu.Unlock()
	}
}

func (r *Runner) update(due, now int64, input map[string]any) int64 {
	changes := map[string]any{}
	if now >= due {
		log.Printf("Scheduled update at %d:", now)
		due = r.settle(now, changes)
	}

	if input != nil {
		log.Printf("Input at %d:", now)
		for key, value := range input {
			log.Printf("  %s = %v", key, value)
		}

		changed, errors := r.runtime.Apply(now, changes, input)
		for _, e := range errors {
			log.Printf("Runtime error: %v\n", e)
		}

		if changed {
			due = r.settle(now, changes)
		}
	}

	if len(changes) > 0 {
		for callback := range r.subscriptions {
			(*callback)(changes)
		}
	}

	if due != math.MaxInt64 {
		log.Printf("  Next update due in %d ms", due-now)
	}

	return due
}

func (r *Runner) settle(now int64, changes map[string]any) int64 {
	tmp := map[string]any{}
	for {
		clear(tmp)
		due, errors := r.runtime.Step(now, tmp)
		if len(errors) > 0 || len(tmp) > 0 {
			log.Print("  Step:")
			for _, e := range errors {
				log.Printf("Error: %v\n", e)
			}

			for key, value := range tmp {
				log.Printf("    %s = %v", key, value)
				changes[key] = value
			}
		}

		if due > now {
			return due
		}
	}
}

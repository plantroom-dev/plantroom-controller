package engine

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"
)

type Runner struct {
	runtime       *Runtime
	interval      int
	mu            sync.Mutex
	running       bool
	pending       []Write
	subscriptions map[*func(map[string]any)]struct{}
}

func NewRunner(r *Runtime, interval int) *Runner {
	return &Runner{runtime: r, interval: interval, subscriptions: map[*func(map[string]any)]struct{}{}}
}

func (s *Runner) Submit(path string, value any) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.runtime.properties[path] == nil {
		return false
	}

	s.pending = append(s.pending, Write{path, value})
	return true
}

func (s *Runner) Snapshot() []EntitySnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.runtime.Snapshot()
}

func (s *Runner) Entity(id string) (EntitySnapshot, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.runtime.Entity(id)
}

func (s *Runner) Subscribe(callback func(map[string]any)) ([]EntitySnapshot, func()) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.subscriptions[&callback] = struct{}{}
	return s.runtime.Snapshot(), func() {
		s.mu.Lock()
		defer s.mu.Unlock()

		delete(s.subscriptions, &callback)
	}
}

func (s *Runner) Run(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return errors.New("runner already started")
	}
	s.running = true
	s.mu.Unlock()

	now := time.Now().UnixMilli()
	now = now - now%int64(s.interval)
	for {
		now += int64(s.interval)
		due := now - time.Now().UnixMilli()
		if due < 0 {
			due = 0
		}

		select {
		case <-ctx.Done():
			s.mu.Lock()
			s.running = false
			s.pending = nil
			s.mu.Unlock()

			return ctx.Err()
		case <-time.After(time.Duration(due) * time.Millisecond):
			s.mu.Lock()

			changes := map[string]any{}
			if len(s.pending) > 0 {
				s.runtime.Apply(changes, s.pending...)
				s.pending = s.pending[:0]
			}

			for {
				nextUpdateAt, errors := s.runtime.Step(now, changes)
				for _, e := range errors {
					log.Printf("Runtime error: %v\n", e)
				}

				if nextUpdateAt != 0 {
					break
				}
			}

			if len(changes) > 0 {
				for callback := range s.subscriptions {
					(*callback)(changes)
				}
			}

			s.mu.Unlock()
		}
	}
}

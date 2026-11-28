package engine

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Runner struct {
	runtime  *Runtime
	interval int
	mu       sync.Mutex
	running  bool
	pending  []Write
}

func NewRunner(r *Runtime, interval int) *Runner {
	return &Runner{runtime: r, interval: interval}
}

func (s *Runner) Submit(path string, value any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending = append(s.pending, Write{path, value})
	return nil
}

func (s *Runner) Snapshot() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	values := make(map[string]any, len(s.runtime.properties))
	for name, p := range s.runtime.byName {
		values[name] = p.Value()
	}
	return values
}

func (s *Runner) Run(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return errors.New("runner already started")
	}
	s.running = true
	s.mu.Unlock()

	for {
		select {
		case <-ctx.Done():
			s.mu.Lock()
			s.running = false
			s.pending = nil
			s.mu.Unlock()

			return ctx.Err()
		case <-time.After(time.Duration(s.interval) * time.Millisecond):
			s.mu.Lock()
			s.runtime.Tick(s.interval, s.pending...)
			s.pending = s.pending[:0]
			s.mu.Unlock()
		}
	}
}

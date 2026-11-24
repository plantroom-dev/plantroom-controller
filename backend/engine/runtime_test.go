package engine

import (
	"plantroom-controller/engine/model"
	"testing"
	"time"
)

func TestPumpTrace(t *testing.T) {
	button := model.NewButton()
	timer := model.NewTimer()
	timer.Duration.Set(120 * time.Second)
	relay := model.NewVariable()

	r := NewRuntime(button, timer, relay)
	r.Bind(&timer.Start, func() any { return button.Pressed.Value })
	r.Bind(&relay.Value, func() any { return timer.Active.Value })

	type values struct {
		pressed bool
		active  bool
		relay   bool
	}
	steps := []struct {
		dt     time.Duration
		writes []Write
		want   values
	}{
		{0, nil, values{false, false, false}},
		{0, []Write{{&button.Pressed, true}}, values{true, false, false}},
		{0, nil, values{false, true, false}},
		{0, nil, values{false, true, true}},
		{120 * time.Second, nil, values{false, false, true}},
		{0, nil, values{false, false, false}},
	}
	for i, s := range steps {
		r.Tick(s.dt, s.writes...)
		got := values{button.Pressed.Bool(), timer.Active.Bool(), relay.Value.Bool()}
		if got != s.want {
			t.Fatalf("tick %d: got %v, want %v", i, got, s.want)
		}
	}
}

func TestBindingsSampleTogether(t *testing.T) {
	source := model.NewVariable()
	mirror := model.NewVariable()
	detector := model.NewChangeDetector()

	r := NewRuntime(detector)
	r.Bind(&mirror.Value, func() any { return source.Value.Value })
	r.Bind(&detector.Input, func() any { return mirror.Value.Value })

	type values struct {
		source         bool
		mirror         bool
		detectorInput  bool
		detectorOutput bool
	}
	steps := []struct {
		writes []Write
		want   values
	}{
		{nil, values{false, false, false, false}},
		{[]Write{{&source.Value, true}}, values{true, false, false, false}},
		{nil, values{true, true, false, false}},
		{nil, values{true, true, true, true}},
		{nil, values{true, true, true, false}},
		{[]Write{{&source.Value, false}}, values{false, true, true, false}},
		{nil, values{false, false, true, false}},
		{nil, values{false, false, false, true}},
		{nil, values{false, false, false, false}},
	}
	for i, s := range steps {
		r.Tick(0, s.writes...)
		got := values{source.Value.Bool(), mirror.Value.Bool(), detector.Input.Bool(), detector.Output.Bool()}
		if got != s.want {
			t.Fatalf("tick %d: got %v, want %v", i, got, s.want)
		}
	}
}

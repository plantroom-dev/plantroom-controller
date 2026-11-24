package main

import (
	"plantroom-controller/entities"
	"testing"
	"time"
)

func TestPumpTrace(t *testing.T) {
	button := entities.NewButton()
	relay := entities.NewVariable()
	pump := entities.NewTimer()
	pump.Duration.Value = 120 * time.Second

	r := NewRuntime(relay, pump)
	r.Bind(&pump.Start, func() any { return button.Pressed.Value })
	r.Bind(&relay.Value, func() any { return pump.Active.Value })

	steps := []struct {
		dt         time.Duration
		writes     []Write
		active, on bool
	}{
		{0, nil, false, false},
		{time.Second, []Write{{&button.Pressed, true}}, true, false},
		{time.Second, []Write{{&button.Pressed, nil}}, true, true},
		{118 * time.Second, nil, true, true},
		{time.Second, nil, false, true},
		{time.Second, nil, false, false},
	}
	for i, step := range steps {
		r.Tick(step.dt, step.writes...)
		if pump.Active.Bool() != step.active || relay.Value.Bool() != step.on {
			t.Fatalf("step %d: active=%v relay=%v; want %v %v", i, pump.Active.Bool(), relay.Value.Bool(), step.active, step.on)
		}
	}
}

func TestBindingsSampleTogether(t *testing.T) {
	source := entities.NewVariable()
	mirror := entities.NewVariable()
	detector := entities.NewChangeDetector()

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
		{[]Write{{&source.Value, true}}, values{true, true, false, false}},
		{nil, values{true, true, true, true}},
		{nil, values{true, true, true, false}},
		{[]Write{{&source.Value, false}}, values{false, false, true, false}},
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

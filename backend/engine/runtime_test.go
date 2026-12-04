package engine

import (
	"testing"

	"plantroom-controller/engine/expr"
	"plantroom-controller/engine/model"
)

func parse(t *testing.T, source string) *expr.Expression {
	t.Helper()
	e, err := expr.Parse(source)
	if err != nil {
		t.Fatal(err)
	}

	return e
}

func TestPumpTrace(t *testing.T) {
	button := model.NewButton()
	timer := model.NewTimer()
	timer.Duration.Set(120_000)
	relay := model.NewVariable()

	r := NewRuntime(map[string]model.Entity{
		"Button": button,
		"Timer":  timer,
		"Relay":  relay,
	})

	r.Bind(&timer.Start, parse(t, "Button"))
	r.Bind(&relay.Value, parse(t, "Timer"))

	type values struct {
		pressed bool
		active  bool
		relay   bool
	}
	steps := []struct {
		now    int64
		writes []Write
		want   values
	}{
		{0, nil, values{false, false, false}},
		{0, []Write{{"Button", true}}, values{true, false, false}},
		{0, nil, values{false, true, false}},
		{0, nil, values{false, true, true}},
		{120_000, nil, values{false, false, true}},
		{120_000, nil, values{false, false, false}},
	}
	for i, s := range steps {
		r.Tick(s.now, map[string]any{}, s.writes...)
		got := values{button.Pressed.Bool(), timer.Active.Bool(), relay.Value.Bool()}
		if got != s.want {
			t.Fatalf("tick %d: got %v, want %v", i, got, s.want)
		}
	}
}

func TestExpressionsSampleTogether(t *testing.T) {
	source := model.NewVariable()
	mirror := model.NewVariable()
	detector := model.NewChangeDetector()

	r := NewRuntime(map[string]model.Entity{
		"Source":   source,
		"Mirror":   mirror,
		"Detector": detector,
	})

	r.Bind(&mirror.Value, parse(t, "Source"))
	r.Bind(&detector.Input, parse(t, "Mirror"))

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
		{[]Write{{"Source", true}}, values{true, false, false, false}},
		{nil, values{true, true, false, false}},
		{nil, values{true, true, true, true}},
		{nil, values{true, true, true, false}},
		{[]Write{{"Source", false}}, values{false, true, true, false}},
		{nil, values{false, false, true, false}},
		{nil, values{false, false, false, true}},
		{nil, values{false, false, false, false}},
	}
	for i, s := range steps {
		r.Tick(0, map[string]any{}, s.writes...)
		got := values{source.Value.Bool(), mirror.Value.Bool(), detector.Input.Bool(), detector.Output.Bool()}
		if got != s.want {
			t.Fatalf("tick %d: got %v, want %v", i, got, s.want)
		}
	}
}

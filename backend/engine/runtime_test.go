package engine

import (
	"testing"

	"plantroom-controller/engine/component"
	"plantroom-controller/engine/expr"

	"github.com/stretchr/testify/assert"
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
	button := component.NewButton()
	timer := component.NewTimer()
	timer.Duration.Set(120_000)
	relay := component.NewValue()

	r := NewRuntime(map[string]component.Instance{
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
		now   int64
		input map[string]any
		want  values
	}{
		{0, nil, values{false, false, false}},
		{0, map[string]any{"Button": true}, values{false, true, false}},
		{0, nil, values{false, true, true}},
		{120_000, nil, values{false, false, true}},
		{120_000, nil, values{false, false, false}},
	}
	for i, s := range steps {
		if s.input != nil {
			r.Apply(s.now, map[string]any{}, s.input)
		}

		r.Step(s.now, map[string]any{})
		got := values{button.Pressed.Bool(), timer.Active.Bool(), relay.Value.Bool()}
		if got != s.want {
			t.Fatalf("step %d: got %v, want %v", i, got, s.want)
		}
	}
}

func TestExpressionsSampleTogether(t *testing.T) {
	source := component.NewToggle()
	mirror := component.NewValue()
	detector := component.NewChangeDetector()

	r := NewRuntime(map[string]component.Instance{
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
		input map[string]any
		want  values
	}{
		// First step registers a change because the change detector input goes from `null` to `false`.
		// TODO: Maybe we need an initial stabilization to avoid this? Or maybe this is preferable? How can we
		// intentionally allow/disallow first-step detections?
		{nil, values{false, false, false, true}},
		{nil, values{false, false, false, false}},
		{map[string]any{"Source": true}, values{true, true, true, true}},
		{nil, values{true, true, true, false}},
		{map[string]any{"Source": false}, values{false, false, false, true}},
		{nil, values{false, false, false, false}},
	}
	for i, s := range steps {
		if s.input != nil {
			r.Apply(0, map[string]any{}, s.input)
		}

		r.Step(0, map[string]any{})
		got := values{source.Output.Bool(), mirror.Value.Bool(), detector.Input.Bool(), detector.Output.Bool()}
		if got != s.want {
			t.Fatalf("step %d: got %v, want %v", i, got, s.want)
		}
	}
}

func TestExpressionChain(t *testing.T) {
	a := component.NewValue()
	b := component.NewValue()
	c := component.NewValue()

	r := NewRuntime(map[string]component.Instance{
		"A": a,
		"B": b,
		"C": c,
	})

	r.Bind(&a.Value, parse(t, "1"))
	r.Bind(&b.Value, parse(t, "A"))
	r.Bind(&c.Value, parse(t, "B"))

	// Chains of expressions are evaluated in a single step.
	r.Step(0, map[string]any{})
	assert.Equal(t, 1, c.Value.Int())
}

func TestRecursiveExpression(t *testing.T) {
	a := component.NewValue()
	r := NewRuntime(map[string]component.Instance{"A": a})
	r.Bind(&a.Value, parse(t, "A == null ? 1 : A"))

	// Converging recursive expressions are evaluated without infinite loops.
	_, errors := r.Step(0, map[string]any{})
	assert.Empty(t, errors)
	assert.Equal(t, 1, a.Value.Int())
}

func TestDivergingExpressionIsDisabled(t *testing.T) {
	a := component.NewValue()
	r := NewRuntime(map[string]component.Instance{"A": a})
	r.Bind(&a.Value, parse(t, "A == null ? 1 : A + 1"))

	// The first step stops after 100 iterations and return a runtime error.
	_, errors := r.Step(0, map[string]any{})
	assert.Equal(t, []RuntimeError{{Message: "Expressions did not converge."}}, errors)
	assert.Equal(t, 100, a.Value.Int())

	// Following steps should not reevaluate the diverging expression.
	_, errors = r.Step(0, map[string]any{})
	assert.Empty(t, errors, 0)
	assert.Equal(t, 100, a.Value.Int())
}

func TestTransientChangesShouldNotSetChanged(t *testing.T) {
	toggle := component.NewToggle()
	value := component.NewValue()
	changeDetector := component.NewChangeDetector()

	r := NewRuntime(map[string]component.Instance{
		"Toggle":         toggle,
		"Value":          value,
		"ChangeDetector": changeDetector,
	})

	r.Bind(&value.Value, parse(t, "Toggle"))
	r.Bind(&changeDetector.Input, parse(t, "Toggle == Value"))
	r.Step(0, map[string]any{}) // We make sure everything is initialized and settled

	// Transient changes during expression evaluation should not set the Changed flag, they should be invisible to
	// components. This setup needs to evaluate the expressions in two iterations. At the end of the first iteration,
	// Toggle is not equal to Value, so the ChangeDetector Input becomes false, then at the end of the second iteration
	// it becomes true again. The change detector should not be aware of this transient state and it shouldn't be
	// triggered.
	r.Apply(0, map[string]any{}, map[string]any{"Toggle.Output": true})
	r.Step(0, map[string]any{})
	assert.Equal(t, false, changeDetector.Output.Bool())
}

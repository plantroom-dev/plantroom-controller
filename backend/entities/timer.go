package model

var _ Entity = (*timer)(nil)

type timer struct {
	duration    Property
	start       Property
	restartable Property
	active      Property

	remaining int
}

func (t *timer) getProperties() []*Property {
	return []*Property{&t.duration, &t.start, &t.restartable, &t.active}
}

func (t *timer) update(dt int) {
	if t.start.Bool() && (!t.active.Bool() || t.restartable.Bool()) {
		t.active.Value = true
		t.remaining = t.duration.Int()
	} else if t.active.Bool() {
		t.remaining -= dt
		if t.remaining <= 0 {
			t.remaining = 0
			t.active.Value = false
		}
	}
}

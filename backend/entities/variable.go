package model

var _ Entity = (*variable)(nil)

type variable struct {
	value Property
}

func (v *variable) getProperties() []*Property {
	return []*Property{&v.value}
}

func (v *variable) update(dt int) {
}

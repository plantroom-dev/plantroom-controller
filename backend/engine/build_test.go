package engine

import (
	"testing"

	"plantroom-controller/engine/program"
)

func TestRejectBadConfig(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{
			"TemplatesNotSupported",
			"Templates: [{Name: x}]",
			": templates not supported",
		},
		{
			"ChildrenNotSupported",
			"Entities: [{Id: x, Children: [{Id: y}]}]",
			": x: children not supported",
		},
		{
			"MissingId",
			"Entities: [{Type: Timer}]",
			": Entities[0]: missing Id",
		},
		{
			"DuplicateId",
			"Entities: [{Id: x, Type: Variable}, {Id: x, Type: Timer}]",
			": duplicate Id \"x\"",
		},
		{
			"UnknownType",
			"Entities: [{Id: x, Type: Missing}]",
			": x: unknown Type \"Missing\"",
		},
		{
			"UnknownProperty",
			"Entities: [{Id: x, Type: Timer, Typo: 1}]",
			":1: x.Typo: unknown property",
		},
		{
			"CantConfigureOutput",
			"Entities: [{Id: x, Type: Timer, Active: true}]",
			":1: x.Active: cannot configure an output",
		},
		{
			"InvalidValue",
			"Entities: [{Id: x, Type: Timer, Duration: 120s}]",
			":1: x.Duration: invalid value",
		},
		{
			"InvalidExpression",
			"Entities: [{Id: x, Type: Variable, Value: !expr 'x.'}]",
			":1: x.Value: byte 2: expected name after '.'",
		},
		{
			"InvalidReference",
			"Entities: [{Id: x, Type: Variable, Value: !expr 'false && missing.Value'}]",
			":1: x.Value: unknown reference \"missing.Value\"",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := program.Parse(tc.src, "")
			if err != nil {
				t.Fatal(err)
			}

			r, err := Build([]*program.File{p})
			if r != nil || err == nil || err.Error() != tc.want {
				t.Fatalf("got=%v want=%v", err, tc.want)
			}
		})
	}
}

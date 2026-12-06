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
			"Components: [{Id: x, Children: [{Id: y}]}]",
			": x: children not supported",
		},
		{
			"MissingId",
			"Components: [{Type: Timer}]",
			": Components[0]: missing Id",
		},
		{
			"DuplicateId",
			"Components: [{Id: x, Type: Value}, {Id: x, Type: Timer}]",
			": duplicate Id \"x\"",
		},
		{
			"UnknownType",
			"Components: [{Id: x, Type: Missing}]",
			": x: unknown Type \"Missing\"",
		},
		{
			"UnknownProperty",
			"Components: [{Id: x, Type: Timer, Typo: 1}]",
			":1: x.Typo: unknown property",
		},
		{
			"CantConfigureOutput",
			"Components: [{Id: x, Type: Timer, Active: true}]",
			":1: x.Active: cannot configure an output",
		},
		{
			"InvalidValue",
			"Components: [{Id: x, Type: Timer, Duration: 120s}]",
			":1: x.Duration: invalid value",
		},
		{
			"InvalidExpression",
			"Components: [{Id: x, Type: Value, Value: !expr 'x.'}]",
			":1: x.Value: byte 2: expected name after '.'",
		},
		{
			"InvalidReference",
			"Components: [{Id: x, Type: Value, Value: !expr 'false && missing.Value'}]",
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

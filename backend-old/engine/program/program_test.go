package program

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
		want   File
	}{
		{
			"Empty",
			``,
			File{}},
		{
			"Notes",
			`Notes: "Lorem ipsum"`,
			File{Notes: "Lorem ipsum"},
		},
		{
			"BasicComponent",
			`Components:
- Id: TestId
  Type: TestType`,
			File{Components: []Component{{
				Id:   "TestId",
				Type: "TestType"},
			}},
		},
		{
			"ComplexComponent",
			`Components:
- Id: TestId
  Type: TestType
  Expr: !expr Test
  Int: 1
  Float: 1.2
  String: "2"
  Boolean: true
  "Null": null
  Array: [1, 2]
  Map: { A: 1 }
  Children:
  - Id: ChildId
    Type: ChildType`,
			File{Components: []Component{{
				Id:   "TestId",
				Type: "TestType",
				Fields: map[string]Value{
					"Expr":    {Data: "Test", Expression: true, Line: 4},
					"Int":     {Data: 1, Line: 5},
					"Float":   {Data: 1.2, Line: 6},
					"String":  {Data: "2", Line: 7},
					"Boolean": {Data: true, Line: 8},
					"Null":    {Data: nil, Line: 9},
					"Array":   {Data: []any{1, 2}, Line: 10},
					"Map":     {Data: map[string]any{"A": 1}, Line: 11},
				},
				Children: []Component{{Id: "ChildId", Type: "ChildType"}},
			}}},
		},
		{
			"Template",
			`Templates:
- Name: TestTemplate
  Children:
  - Id: TestId
    Type: TestType`,
			File{Templates: []Template{{
				Name:     "TestTemplate",
				Children: []Component{{Id: "TestId", Type: "TestType"}}},
			}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(tc.source, "")
			if got == nil || err != nil || !reflect.DeepEqual(*got, tc.want) {
				t.Fatalf("got=%#v want=%#v", *got, tc.want)
			}
		})
	}
}

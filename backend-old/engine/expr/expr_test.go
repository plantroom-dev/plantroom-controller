package expr

import "testing"

func parse(t *testing.T, s string) *Expression {
	t.Helper()
	e, err := Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestConstantExpressions(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   any
	}{
		{"null", nil},
		{"true", true},
		{"false", false},
		{"42", 42},
		{"42.0", 42.0},
		{`""`, ""},
		{`"café: \"on\"\n"`, "café: \"on\"\n"},
		{"\ttrue\n ?  1\r\n : 2 ", 1},
		{`"pressed" ? 1 : 2`, 1},
		{`"" ? 1 : 2`, 2},
		{"null ? 1 : 2", 2},
		{"0 ? 1 : 2", 2},
		{"0.0 ? 1 : 2", 2},
		{"0.5 ? 1 : 2", 1},
		{"true ? 0 : true ? 1 : 2", 0},
	} {
		t.Run(tc.source, func(t *testing.T) {
			e := parse(t, tc.source)
			if got := e.Eval(nil); got != tc.want {
				t.Errorf("got %#v (%T), want %#v (%T)", got, got, tc.want, tc.want)
			}
		})
	}
}

func TestOperators(t *testing.T) {
	for _, tc := range []struct {
		s    string
		want any
	}{
		{"2+3*4", 14},
		{"(2+3)*4", 20},
		{"10-3-2", 5},
		{"10/4", 2.5},
		{"12/2/3", 2.0},
		{"3+0.5", 3.5},
		{"1--2", 3},
		{"-(1+2)*+2", -6},
		{"-2.5", -2.5},
		{"1<2", true},
		{"2<=2", true},
		{"2>3", false},
		{"2>=2", true},
		{"3==3.0", true},
		{"null!=null", false},
		{`"a" < "b"`, true},
		{`"pressed" == "pressed"`, true},
		{"false==true", false},
		{`"pressed" && true`, true},
		{`false || ""`, false},
		{"!!null", false},
		{"!0", true},
		{"true || false && false ? 1 : 2", 1},
		{"(false ? 2 : 3) + 1", 4},
		{"1+2*3>=7 == true", true},
		{"null+1", nil},
		{"1/0", nil},
		{"1/0.0", nil},
		{`"1" == 1`, false},
		{"false!=null", true},
		{"null<=2", false},
	} {
		t.Run(tc.s, func(t *testing.T) {
			e := parse(t, tc.s)
			if got := e.Eval(nil); got != tc.want {
				t.Fatalf("got %#v (%T), want %#v (%T)", got, got, tc.want, tc.want)
			}
		})
	}
}

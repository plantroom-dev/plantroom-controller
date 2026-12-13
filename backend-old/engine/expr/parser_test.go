package expr

import (
	"testing"
)

func TestMalformedExpressions(t *testing.T) {
	for _, tc := range []struct {
		source string
		offset int
		detail string
	}{
		{"Device..Action", 7, "expected name after '.'"},
		{"1.", 2, "expected fractional digits"},
		{"999999999999999999999999", 0, "number out of range"},
		{`"bad\q"`, 4, "invalid string character or escape"},
		{`"é`, 3, "expected closing quote"},
		{"true ? 1 :", 10, "expected expression"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			_, err := Parse(tc.source)
			if err == nil || err.Offset != tc.offset || err.Message != tc.detail {
				t.Errorf("got %v, want diagnostic about %q at byte %d", err, tc.detail, tc.offset)
			}
		})
	}
}

package ui

import "testing"

func TestTruncateDisplayWidth(t *testing.T) {
	for _, tc := range []struct {
		input string
		width int
		want  string
	}{
		{"ü", 1, "ü"}, {"abcüXYZ", 5, "abcü…"}, {"家具", 3, "家…"}, {"abc", 0, ""},
	} {
		if got := Truncate(tc.input, tc.width); got != tc.want {
			t.Errorf("Truncate(%q,%d) = %q, want %q", tc.input, tc.width, got, tc.want)
		}
	}
}

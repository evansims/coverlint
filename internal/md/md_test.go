package md

import "testing"

func TestCodeSpan(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"a|b", "`a\\|b`"},
		{"a`b", "``a`b``"},
		{"`x", "`` `x ``"},
		{"x`", "`` x` ``"},
		{"a``b`", "``` a``b` ```"},
		{"src/main.ts", "`src/main.ts`"},
		{"a\nb\rc", "`a b c`"},
		{"", "` `"},
	}
	for _, tt := range tests {
		if got := Code(tt.in); got != tt.want {
			t.Errorf("Code(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

package md

import "testing"

func TestHandCheck(t *testing.T) {
	cases := map[int]string{-1: "negative", 0: "zero", 5: "small"}
	for n, want := range cases {
		if got := HandCheck(n); got != want {
			t.Errorf("HandCheck(%d) = %q, want %q", n, got, want)
		}
	}
}

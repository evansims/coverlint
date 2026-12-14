package publish

import (
	"strings"
	"testing"
)

func TestEncodeBranch(t *testing.T) {
	tests := map[string]string{
		"main":        "main",
		"feature/x":   "feature~2Fx",
		"release-1.2": "release-1.2",
		".hidden":     "~2Ehidden",
		"a..b":        "a.~2Eb",
		"x.":          "x~2E",
		"x~y":         "x~7Ey",
		"ü":           "~C3~BC",
		".":           "~2E",
		"..":          "~2E~2E",
		"a...b":       "a.~2E~2Eb",
		"a\\b":        "a~5Cb",
		"snake_Case9": "snake_Case9",
	}
	for name, want := range tests {
		got, err := EncodeBranch(name)
		if err != nil {
			t.Errorf("EncodeBranch(%q) error %v", name, err)
			continue
		}
		if got != want {
			t.Errorf("EncodeBranch(%q) = %q, want %q", name, got, want)
		}
		if strings.ContainsAny(got, "/\\") || got == "." || got == ".." || strings.HasPrefix(got, ".") || strings.Contains(got, "..") {
			t.Errorf("EncodeBranch(%q) = %q is not a safe path segment", name, got)
		}
		back, err := DecodeBranch(got)
		if err != nil || back != name {
			t.Errorf("DecodeBranch(%q) = %q, %v, want %q", got, back, err, name)
		}
	}
}

func TestEncodeBranchRejects(t *testing.T) {
	for _, name := range []string{"", strings.Repeat("a", 201), strings.Repeat("ü", 40), strings.Repeat("/", 67)} {
		if got, err := EncodeBranch(name); err == nil {
			t.Errorf("EncodeBranch(%q) = %q, want an error", name, got)
		}
	}
	if _, err := EncodeBranch(strings.Repeat("a", 200)); err != nil {
		t.Errorf("a 200-byte name: %v", err)
	}
}

func TestDecodeBranchRejects(t *testing.T) {
	for _, dir := range []string{"", ".", "..", ".hidden", "a..b", "x.", "feature/x", "feature~2fx", "a~", "a~2", "a~ZZ", "a~+F", "~61", "x~y", strings.Repeat("a", 201)} {
		if got, err := DecodeBranch(dir); err == nil {
			t.Errorf("DecodeBranch(%q) = %q, want an error", dir, got)
		}
	}
}

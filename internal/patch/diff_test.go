package patch

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func parseFixture(t *testing.T, name string) []FileDiff {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "diff", name))
	if err != nil {
		t.Fatal(err)
	}
	files, err := ParseDiff(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("ParseDiff(%s) error: %v", name, err)
	}
	return files
}

func assertFiles(t *testing.T, got, want []FileDiff) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseDiffBasic(t *testing.T) {
	assertFiles(t, parseFixture(t, "basic.diff"), []FileDiff{{Path: "internal/a.go", Added: []int{2, 4, 22}}})
}

func TestParseDiffNewFile(t *testing.T) {
	want := []FileDiff{{Path: "src/main.ts", New: true, Added: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}}}
	assertFiles(t, parseFixture(t, "main-ts.diff"), want)
}

func TestParseDiffEdgeEntries(t *testing.T) {
	want := []FileDiff{
		{Path: "café x.go", Added: []int{2}},
		{Path: "tail.go", Added: []int{2, 3}},
		{Path: "notes.txt", Added: []int{2}},
	}
	assertFiles(t, parseFixture(t, "edge.diff"), want)
}

func TestParseDiffPathWithTrailingTab(t *testing.T) {
	input := "diff --git a/a b.go b/a b.go\n" +
		"--- a/a b.go\t\n" +
		"+++ b/a b.go\t\n" +
		"@@ -1 +1,2 @@\n" +
		" package x\n" +
		"+var X = 1\n" +
		"diff --git \"a/caf\\303\\251 x.go\" \"b/caf\\303\\251 x.go\"\n" +
		"--- \"a/caf\\303\\251 x.go\"\t\n" +
		"+++ \"b/caf\\303\\251 x.go\"\t\n" +
		"@@ -1 +1,2 @@\n" +
		" package x\n" +
		"+var X = 1\n"
	files, err := ParseDiff(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertFiles(t, files, []FileDiff{{Path: "a b.go", Added: []int{2}}, {Path: "café x.go", Added: []int{2}}})
}

func TestParseDiffEmptyContextLine(t *testing.T) {
	input := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -1,2 +1,3 @@\n\n+x\n y\n"
	files, err := ParseDiff(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertFiles(t, files, []FileDiff{{Path: "a.go", Added: []int{2}}})
}

func TestParseDiffDropsDeletedFile(t *testing.T) {
	input := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ /dev/null\n@@ -1 +1 @@\n-a\n+b\n"
	files, err := ParseDiff(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	assertFiles(t, files, nil)
}

func TestParseDiffMalformedHunk(t *testing.T) {
	input := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -x +y @@\n"
	_, err := ParseDiff(strings.NewReader(input))
	if err == nil || !strings.Contains(err.Error(), "hunk header") {
		t.Fatalf("error = %v, want one about the hunk header", err)
	}
}

func TestParseDiffRejectsInconsistentInput(t *testing.T) {
	const header = "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n"
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"no closing @@", header + "@@ -1 +1\n", "hunk header"},
		{"signed count", header + "@@ -1 +1,+2 @@\n", "hunk header"},
		{"new side starts at zero", header + "@@ -1 +0,1 @@\n+a\n", "hunk header"},
		{"new side past the last line number", header + "@@ -1 +2147483647,1 @@\n+a\n", "hunk header"},
		{"hunk before the +++ line", "diff --git a/a.go b/a.go\n@@ -1 +1 @@\n a\n", "hunk header"},
		{"unknown line inside a hunk", header + "@@ -1,2 +1,2 @@\n a\nx\n", "does not fit"},
		{"more removed lines than counted", header + "@@ -1 +1,2 @@\n-a\n-b\n", "does not fit"},
		{"more added lines than counted", header + "@@ -1,2 +1 @@\n+a\n+b\n", "does not fit"},
		{"context beyond the counts", header + "@@ -1,2 +1 @@\n+a\n b\n", "does not fit"},
		{"diff ends inside a hunk", header + "@@ -1,3 +1,3 @@\n a\n", "ends inside"},
		{"overlapping hunks", header + "@@ -1 +1,2 @@\n a\n+b\n@@ -1 +1,2 @@\n a\n+b\n", "overlaps"},
		{"empty path", "diff --git a/a.go b/a.go\n+++ b/\n", "path"},
		{"unterminated quoted path", "diff --git a/a.go b/a.go\n+++ \"b/a.go\n", "path"},
		{"bad escape in quoted path", "diff --git a/a.go b/a.go\n+++ \"b/\\q.go\"\n", "path"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files, err := ParseDiff(strings.NewReader(tt.input))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want one containing %q", err, tt.want)
			}
			if files != nil {
				t.Fatalf("returned %+v alongside the error", files)
			}
		})
	}
}

func TestParseDiffTooLarge(t *testing.T) {
	if _, err := ParseDiff(bytes.NewReader(make([]byte, MaxDiffBytes))); err != nil {
		t.Fatalf("a diff of exactly MaxDiffBytes: %v", err)
	}
	_, err := ParseDiff(bytes.NewReader(make([]byte, MaxDiffBytes+1)))
	if err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("error = %v, want one saying the diff is too large", err)
	}
}

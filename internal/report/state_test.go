package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	shaA = "0123456789abcdef0123456789abcdef01234567"
	shaB = "89abcdef0123456789abcdef0123456789abcdef"
)

func strp(s string) *string { return &s }

func pair(covered, total int64) *[2]int64 { return &[2]int64{covered, total} }

func num(v float64) *float64 { return &v }

func matched(path string, line *[2]int64) SnapshotFile {
	return SnapshotFile{Path: strp(path), ReportPath: "example.com/m/" + path, Kind: "go", Line: line}
}

func unmatched(reportPath string, line *[2]int64) SnapshotFile {
	return SnapshotFile{ReportPath: reportPath, Line: line}
}

func TestSnapshotRoundTrip(t *testing.T) {
	s := &Snapshot{Schema: 1, SHA: shaA, At: "2026-12-14T22:55:01Z", Files: []SnapshotFile{
		matched("z.go", pair(1, 2)),
		unmatched("gen/out.go", nil),
		{Path: strp("a.go"), ReportPath: "example.com/m/a.go", Kind: "go", Line: pair(9, 10), Page: &PageState{SHA: shaB, Inputs: "sha256:x"}},
		{Path: strp("b.txt"), ReportPath: "b.txt", Kind: "lines", Line: pair(0, 0)},
	}}
	order := []string{"z.go", "\x00gen/out.go", "a.go", "b.txt"}
	data := s.Encode()
	got := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	want := []string{
		`{"schema":1,"sha":"` + shaA + `","at":"2026-12-14T22:55:01Z","files":[`,
		`{"path":null,"report_path":"gen/out.go","line":null},`,
		`{"path":"a.go","report_path":"example.com/m/a.go","kind":"go","line":[9,10],"page":{"sha":"` + shaB + `","inputs":"sha256:x"}},`,
		`{"path":"b.txt","report_path":"b.txt","kind":"lines","line":[0,0]},`,
		`{"path":"z.go","report_path":"example.com/m/z.go","kind":"go","line":[1,2]}`,
		"]}",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Encode =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !bytes.HasSuffix(data, []byte("\n")) {
		t.Errorf("Encode does not end with a newline")
	}
	for i, f := range s.Files {
		if f.ID() != order[i] {
			t.Fatalf("Encode reordered the receiver: files[%d] is %s, want %s", i, f.ID(), order[i])
		}
	}
	decoded, err := DecodeSnapshot(data)
	if err != nil {
		t.Fatalf("DecodeSnapshot: %v", err)
	}
	if !bytes.Equal(decoded.Encode(), data) {
		t.Errorf("DecodeSnapshot(Encode) re-encodes as\n%s", decoded.Encode())
	}
	if len(decoded.Files) != 4 || decoded.Files[0].Path != nil || decoded.Files[0].Line != nil || *decoded.Files[1].Path != "a.go" {
		t.Errorf("DecodeSnapshot = %+v", decoded.Files)
	}

	empty := (&Snapshot{Schema: 1, SHA: shaA, At: "2026-12-14T22:55:01Z"}).Encode()
	if want := `{"schema":1,"sha":"` + shaA + `","at":"2026-12-14T22:55:01Z","files":[` + "\n]}\n"; string(empty) != want {
		t.Errorf("Encode of no files = %q, want %q", empty, want)
	}
	if got, err := DecodeSnapshot(empty); err != nil || len(got.Files) != 0 {
		t.Errorf("DecodeSnapshot of no files = %+v, %v", got, err)
	}
}

func TestDecodeSnapshotRejects(t *testing.T) {
	head := `{"schema":1,"sha":"` + shaA + `","at":"2026-12-14T22:55:01Z","files":[`
	secret := "s3cr3t-value"
	for _, tc := range []struct {
		name string
		data string
		want string
	}{
		{"not JSON", "not json", "not valid JSON"},
		{"schema 2", `{"schema":2,"sha":"` + shaA + `","at":"2026-12-14T22:55:01Z","files":[]}`, "schema is not 1"},
		{"unknown field", `{"schema":1,"sha":"` + shaA + `","at":"2026-12-14T22:55:01Z","files":[],"s3cr3t-value":1}`, "unknown field"},
		{"short sha", `{"schema":1,"sha":"abc","at":"2026-12-14T22:55:01Z","files":[]}`, "sha is not a commit id"},
		{"upper sha", `{"schema":1,"sha":"` + strings.ToUpper(shaA) + `","at":"2026-12-14T22:55:01Z","files":[]}`, "sha is not a commit id"},
		{"secret sha", `{"schema":1,"sha":"s3cr3t-value","at":"2026-12-14T22:55:01Z","files":[]}`, "sha is not a commit id"},
		{"bad at", `{"schema":1,"sha":"` + shaA + `","at":"s3cr3t-value","files":[]}`, "at is not an RFC 3339 time"},
		{"empty at", `{"schema":1,"sha":"` + shaA + `","at":"","files":[]}`, "at is not an RFC 3339 time"},
		{"no path", head + `{"path":null,"report_path":"","line":null}]}`, "files[0]: has neither a path nor a report path"},
		{"empty path", head + `{"path":"","report_path":"a.go","line":null}]}`, "files[0]: path is empty"},
		{"absolute path", head + `{"path":"/s3cr3t-value","report_path":"a.go","line":null}]}`, "files[0]: path is absolute"},
		{"dot path", head + `{"path":"a/../s3cr3t-value","report_path":"a.go","line":null}]}`, "files[0]: path has an empty, . or .. segment"},
		{"control report path", head + `{"path":"a.go","report_path":"s3cr3t-value\u0007","line":null}]}`, "files[0]: report_path contains a control character"},
		{"bad kind", head + `{"path":"a.go","report_path":"a.go","kind":"s3cr3t-value","line":null}]}`, "files[0]: kind is not go or lines"},
		{"negative", head + `{"path":"a.go","report_path":"a.go","line":[-1,2]}]}`, "files[0]: line has a negative count or covers more than its total"},
		{"over total", head + `{"path":"a.go","report_path":"a.go","line":[3,2]}]}`, "files[0]: line has a negative count or covers more than its total"},
		{"short pair", head + `{"path":"a.go","report_path":"a.go","line":[0]}]}`, "files[0]: line is not a pair of counts"},
		{"long pair", head + `{"path":"a.go","report_path":"a.go","line":[1,2,3]}]}`, "files[0]: line is not a pair of counts"},
		{"page sha", head + `{"path":"a.go","report_path":"a.go","line":null,"page":{"sha":"s3cr3t-value","inputs":""}}]}`, "files[0]: page sha is not a commit id"},
		{"duplicate path", head + `{"path":"a.go","report_path":"x/a.go","line":null},
{"path":"a.go","report_path":"y/a.go","line":null}]}`, "files[1]: is the same file as an earlier entry"},
		{"duplicate report path", head + `{"path":null,"report_path":"a.go","line":null},
{"path":null,"report_path":"a.go","line":null}]}`, "files[1]: is the same file as an earlier entry"},
		{"trailing data", `{"schema":1,"sha":"` + shaA + `","at":"2026-12-14T22:55:01Z","files":[]} {}`, "trailing data after the object"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecodeSnapshot([]byte(tc.data))
			if err == nil {
				t.Fatalf("DecodeSnapshot = %+v, want an error", got)
			}
			if want := "report: " + tc.want; err.Error() != want || strings.Contains(err.Error(), secret) {
				t.Errorf("DecodeSnapshot error %q, want %q", err, want)
			}
		})
	}
	if _, err := DecodeSnapshot(bytes.Repeat([]byte(" "), MaxSnapshotBytes+1)); err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Errorf("DecodeSnapshot of an oversized file = %v", err)
	}
	if _, err := DecodeSnapshot([]byte(`{"schema":1,"sha":"` + strings.Repeat("a", 64) + `","at":"2026-12-14T22:55:01Z","files":[]}`)); err != nil {
		t.Errorf("DecodeSnapshot of a SHA-256 commit: %v", err)
	}
}

func TestNewChangeFirst(t *testing.T) {
	at := time.Date(2026, 12, 14, 17, 55, 1, 0, time.FixedZone("x", -5*3600))
	current := []SnapshotFile{matched("a.go", pair(9, 10))}
	c := NewChange(ChangeInput{SHA: shaA, At: at, After: 98, Current: current})
	if c.SHA != shaA || c.At != "2026-12-14T22:55:01Z" || c.Score[0] != nil || c.Score[1] == nil || *c.Score[1] != 98 || len(c.Files) != 0 {
		t.Fatalf("NewChange = %+v", c)
	}
	line, err := json.Marshal(c)
	if err != nil || string(line) != `{"sha":"`+shaA+`","at":"2026-12-14T22:55:01Z","score":[null,98],"files":[]}` {
		t.Errorf("first change encodes as %s, %v", line, err)
	}
	c = NewChange(ChangeInput{SHA: shaA, At: at, Before: num(97.5), After: 98, Current: current})
	if c.Score[0] == nil || *c.Score[0] != 97.5 || *c.Score[1] != 98 || len(c.Files) != 0 {
		t.Errorf("NewChange with a score before = %+v", c)
	}
}

func TestNewChangeMoves(t *testing.T) {
	previous := &Snapshot{Schema: 1, SHA: shaB, Files: []SnapshotFile{
		matched("up.go", pair(8, 10)),
		matched("down.go", pair(9, 10)),
		matched("grew.go", pair(10, 10)),
		matched("gone.go", pair(1, 4)),
		matched("same.go", pair(3, 4)),
		matched("empty.go", pair(0, 0)),
	}}
	current := []SnapshotFile{
		matched("same.go", pair(3, 4)),
		matched("up.go", pair(9, 10)),
		matched("down.go", pair(8, 10)),
		matched("grew.go", pair(12, 12)),
		matched("new.go", pair(2, 3)),
		matched("empty.go", pair(1, 1)),
	}
	pr := NewPullRequest(55, "a title")
	c := NewChange(ChangeInput{SHA: shaA, PR: pr, Before: num(90), After: 91, Previous: previous, Current: current})
	want := []FileChange{
		{Path: "gone.go", Was: pair(1, 4)},
		{Path: "down.go", Was: pair(9, 10), Now: pair(8, 10)},
		{Path: "new.go", Now: pair(2, 3)},
		{Path: "up.go", Was: pair(8, 10), Now: pair(9, 10)},
		{Path: "empty.go", Was: pair(0, 0), Now: pair(1, 1)},
		{Path: "grew.go", Was: pair(10, 10), Now: pair(12, 12)},
	}
	if !reflect.DeepEqual(c.Files, want) {
		t.Errorf("Files = %s, want %s", show(c.Files), show(want))
	}
	if c.Up != 1 || c.Down != 1 || c.Added != 1 || c.Removed != 1 || c.More != 0 {
		t.Errorf("tallies up %d down %d added %d removed %d more %d, want 1 1 1 1 0", c.Up, c.Down, c.Added, c.Removed, c.More)
	}
	if c.PR != pr || *c.Score[0] != 90 || *c.Score[1] != 91 {
		t.Errorf("NewChange = %+v", c)
	}
}

func TestNewChangeRoundedTally(t *testing.T) {
	previous := &Snapshot{Files: []SnapshotFile{matched("a.go", pair(1000, 3000)), matched("b.go", pair(1, 3))}}
	current := []SnapshotFile{matched("a.go", pair(1001, 3002)), matched("b.go", pair(2, 6))}
	c := NewChange(ChangeInput{Previous: previous, Current: current})
	if len(c.Files) != 2 || c.Up != 0 || c.Down != 0 {
		t.Errorf("a move that rounds to no change: files %s, up %d, down %d", show(c.Files), c.Up, c.Down)
	}
}

func TestNewChangeIdentity(t *testing.T) {
	previous := &Snapshot{Files: []SnapshotFile{
		{Path: strp("a.go"), ReportPath: "/old/ws/a.go", Line: pair(1, 2)},
		unmatched("gen/x.go", pair(1, 2)),
	}}
	current := []SnapshotFile{
		{Path: strp("a.go"), ReportPath: "/new/ws/a.go", Line: pair(1, 2)},
		unmatched("gen/x.go", pair(2, 2)),
		matched("gen/x.go", pair(1, 2)),
	}
	c := NewChange(ChangeInput{Previous: previous, Current: current})
	want := []FileChange{
		{Path: "gen/x.go", Now: pair(1, 2)},
		{Path: "gen/x.go", Unmatched: true, Was: pair(1, 2), Now: pair(2, 2)},
	}
	if !reflect.DeepEqual(c.Files, want) {
		t.Errorf("Files = %s, want %s", show(c.Files), show(want))
	}
	line, _ := json.Marshal(c.Files[1])
	if string(line) != `{"path":"gen/x.go","unmatched":true,"was":[1,2],"now":[2,2]}` {
		t.Errorf("unmatched file encodes as %s", line)
	}
	if got := previous.Files[1].ID(); got != "\x00gen/x.go" {
		t.Errorf("ID of an unmatched file = %q", got)
	}
}

func TestIDKeepsUnmatchedApart(t *testing.T) {
	repo := SnapshotFile{Path: strp("report:a.go"), ReportPath: "example.com/m/report:a.go", Kind: "go", Line: pair(1, 2)}
	loose := unmatched("a.go", pair(2, 2))
	if repo.ID() == loose.ID() {
		t.Fatalf("a repository path and an unmatched report path share the ID %q", repo.ID())
	}
	s := &Snapshot{Schema: 1, SHA: shaA, At: "2026-12-14T22:55:01Z", Files: []SnapshotFile{repo, loose}}
	decoded, err := DecodeSnapshot(s.Encode())
	if err != nil {
		t.Fatalf("DecodeSnapshot: %v", err)
	}
	want := []SnapshotFile{loose, repo}
	if !reflect.DeepEqual(decoded.Files, want) || decoded.SHA != s.SHA || decoded.At != s.At || decoded.Schema != 1 {
		t.Errorf("DecodeSnapshot = %+v, want files %+v", decoded, want)
	}
	c := NewChange(ChangeInput{Previous: &Snapshot{Files: []SnapshotFile{repo}}, Current: []SnapshotFile{repo, loose}})
	if wantFiles := []FileChange{{Path: "a.go", Unmatched: true, Now: pair(2, 2)}}; !reflect.DeepEqual(c.Files, wantFiles) {
		t.Errorf("Files = %s, want %s", show(c.Files), show(wantFiles))
	}
}

func TestNewChangeOrderAndCap(t *testing.T) {
	previous := &Snapshot{}
	var current []SnapshotFile
	for i := range 2500 {
		path := fmt.Sprintf("f%04d.go", i)
		n := int64(i + 1)
		switch i % 4 {
		case 0:
			previous.Files = append(previous.Files, matched(path, pair(0, n)))
			current = append(current, matched(path, pair(n, n)))
		case 1:
			previous.Files = append(previous.Files, matched(path, pair(n, n)))
			current = append(current, matched(path, pair(0, n)))
		case 2:
			current = append(current, matched(path, pair(0, n)))
		case 3:
			previous.Files = append(previous.Files, matched(path, pair(0, n)))
		}
	}
	c := NewChange(ChangeInput{Previous: previous, Current: current})
	if len(c.Files) != MaxChangeFiles || c.More != 500 {
		t.Fatalf("listed %d, more %d, want %d, 500", len(c.Files), c.More, MaxChangeFiles)
	}
	if c.Up != 625 || c.Down != 625 || c.Added != 625 || c.Removed != 625 {
		t.Errorf("tallies up %d down %d added %d removed %d, want 625 each", c.Up, c.Down, c.Added, c.Removed)
	}
	if c.Files[0].Path != "f2499.go" || c.Files[MaxChangeFiles-1].Path != "f0500.go" {
		t.Errorf("first %s, last %s", c.Files[0].Path, c.Files[MaxChangeFiles-1].Path)
	}

	tie := NewChange(ChangeInput{
		Previous: &Snapshot{Files: []SnapshotFile{matched("b.go", pair(1, 2)), matched("c.go", pair(0, 1))}},
		Current:  []SnapshotFile{matched("b.go", pair(2, 2)), matched("a.go", pair(0, 1)), unmatched("a.go", pair(1, 1))},
	})
	var paths []string
	for _, f := range tie.Files {
		paths = append(paths, fmt.Sprintf("%s/%v", f.Path, f.Unmatched))
	}
	if got := strings.Join(paths, " "); got != "a.go/false b.go/false c.go/false a.go/true" {
		t.Errorf("order = %s", got)
	}
}

func TestNewChangeRerun(t *testing.T) {
	previous := &Snapshot{Files: []SnapshotFile{matched("a.go", pair(6, 10)), matched("b.go", pair(1, 2)), matched("c.go", pair(1, 1)), unmatched("gen/y.go", pair(1, 2))}}
	current := []SnapshotFile{matched("a.go", pair(7, 10)), matched("b.go", pair(2, 2)), matched("c.go", pair(1, 1)), matched("d.go", pair(3, 3)), unmatched("gen/y.go", pair(2, 2))}
	rerun := &Change{SHA: shaA, Score: [2]*float64{num(90), num(91)}, Files: []FileChange{
		{Path: "a.go", Was: pair(5, 10), Now: pair(6, 10)},
		{Path: "d.go", Was: pair(3, 3), Now: pair(2, 3)},
		{Path: "e.go", Was: pair(1, 1)},
		{Path: "gen/y.go", Unmatched: true, Was: pair(0, 2), Now: pair(1, 2)},
	}}
	rerunBefore := show(rerun.Files)
	c := NewChange(ChangeInput{SHA: shaA, Before: num(50), After: 92, Previous: previous, Current: current, Rerun: rerun})
	want := []FileChange{
		{Path: "a.go", Was: pair(5, 10), Now: pair(7, 10)},
		{Path: "gen/y.go", Unmatched: true, Was: pair(0, 2), Now: pair(2, 2)},
		{Path: "b.go", Was: pair(1, 2), Now: pair(2, 2)},
		{Path: "e.go", Was: pair(1, 1)},
	}
	if !reflect.DeepEqual(c.Files, want) {
		t.Errorf("Files = %s, want %s", show(c.Files), show(want))
	}
	if *c.Score[0] != 90 || *c.Score[1] != 92 {
		t.Errorf("Score = %v, %v, want 90, 92", *c.Score[0], *c.Score[1])
	}
	if c.Up != 3 || c.Removed != 1 || c.Down != 0 || c.Added != 0 {
		t.Errorf("tallies up %d down %d added %d removed %d", c.Up, c.Down, c.Added, c.Removed)
	}
	if show(rerun.Files) != rerunBefore || *previous.Files[0].Line != [2]int64{6, 10} {
		t.Errorf("NewChange modified its input")
	}
	*c.Files[0].Was = [2]int64{0, 0}
	*c.Files[0].Now = [2]int64{0, 0}
	*c.Score[0] = 0
	if *current[0].Line != [2]int64{7, 10} || *rerun.Files[0].Was != [2]int64{5, 10} || *rerun.Score[0] != 90 {
		t.Errorf("NewChange returned pointers into its input")
	}

	none := NewChange(ChangeInput{Rerun: &Change{}, After: 1, Current: current})
	if none.Score[0] != nil || len(none.Files) != 0 {
		t.Errorf("rerun with no score before = %+v", none)
	}
}

func TestAppendChange(t *testing.T) {
	first := Change{SHA: shaA, At: "2026-12-14T22:55:01Z", Score: [2]*float64{nil, num(98)}, Files: []FileChange{}}
	out, err := AppendChange(nil, first)
	firstLine := `{"sha":"` + shaA + `","at":"2026-12-14T22:55:01Z","score":[null,98],"files":[]}`
	if err != nil || string(out) != firstLine+"\n" {
		t.Fatalf("AppendChange(nil) = %q, %v, want %q", out, err, firstLine+"\n")
	}

	junk := "not json {\r"
	other := `{"sha":"` + shaB + `" , "files":[]}`
	stored := other + "\n" + junk + "\n" + firstLine + "\n{}\n"
	second := first
	second.Score = [2]*float64{num(97), num(99)}
	out, err = AppendChange([]byte(stored), second)
	secondLine, _ := json.Marshal(second)
	if err != nil || string(out) != other+"\n"+junk+"\n"+string(secondLine)+"\n{}\n" {
		t.Fatalf("AppendChange replacing = %q, %v", out, err)
	}

	third := Change{SHA: shaB, Score: [2]*float64{nil, num(1)}}
	out, err = AppendChange([]byte("{}\nlast"), third)
	thirdLine, _ := json.Marshal(third)
	if err != nil || string(out) != "{}\nlast\n"+string(thirdLine)+"\n" {
		t.Errorf("AppendChange after a missing newline = %q, %v", out, err)
	}

	if _, err := AppendChange(nil, Change{Score: [2]*float64{nil, num(math.NaN())}}); err == nil {
		t.Errorf("AppendChange of a NaN score did not fail")
	}

	twice := firstLine + "\n" + other + "\n" + firstLine + "\n"
	out, err = AppendChange([]byte(twice), second)
	if err != nil || string(out) != firstLine+"\n"+other+"\n"+string(secondLine)+"\n" {
		t.Errorf("AppendChange with two lines for the sha = %q, %v", out, err)
	}

	changes := DecodeChanges([]byte(stored))
	if len(changes) != 2 || changes[0].SHA != shaB || changes[1].SHA != shaA || *changes[1].Score[1] != 98 {
		t.Errorf("DecodeChanges = %+v", changes)
	}
	if got := DecodeChanges(nil); len(got) != 0 {
		t.Errorf("DecodeChanges(nil) = %+v", got)
	}
}

func TestDecodeChangesDropsImpossibleValues(t *testing.T) {
	stored := `{"sha":"` + shaA + `","score":[1,2],"files":[{"path":"a.go","was":[9,1],"now":[1,2]},{"path":"b.go","was":[-1,3],"now":[2,-3]},{"path":"c.go","was":[0,0],"now":[3,3]}],"more":-5,"up":-1,"down":-2,"added":-3,"removed":-4}` + "\n" +
		`{"sha":"` + shaB + `","files":[],"more":7,"up":1,"down":2,"added":3,"removed":4}` + "\n"
	changes := DecodeChanges([]byte(stored))
	if len(changes) != 2 {
		t.Fatalf("DecodeChanges = %+v", changes)
	}
	want := []FileChange{
		{Path: "a.go", Now: pair(1, 2)},
		{Path: "b.go"},
		{Path: "c.go", Was: pair(0, 0), Now: pair(3, 3)},
	}
	if got := changes[0].Files; !reflect.DeepEqual(got, want) {
		t.Errorf("Files = %s, want %s", show(got), show(want))
	}
	c := changes[0]
	if c.More != 0 || c.Up != 0 || c.Down != 0 || c.Added != 0 || c.Removed != 0 {
		t.Errorf("negative tallies kept: more %d up %d down %d added %d removed %d", c.More, c.Up, c.Down, c.Added, c.Removed)
	}
	c = changes[1]
	if c.More != 7 || c.Up != 1 || c.Down != 2 || c.Added != 3 || c.Removed != 4 {
		t.Errorf("valid tallies changed: more %d up %d down %d added %d removed %d", c.More, c.Up, c.Down, c.Added, c.Removed)
	}
}

func TestNewPullRequest(t *testing.T) {
	for _, n := range []int{0, -3} {
		if got := NewPullRequest(n, "x"); got != nil {
			t.Errorf("NewPullRequest(%d) = %+v", n, got)
		}
	}
	if got := NewPullRequest(7, "fix:\tthe\nthing\u0085"); got.Number != 7 || got.Title != "fix: the thing " {
		t.Errorf("NewPullRequest = %+v", got)
	}
	if got := NewPullRequest(1, strings.Repeat("é", 250)); got.Title != strings.Repeat("é", 200)+"…" {
		t.Errorf("long title = %q", got.Title)
	}
	exact := strings.Repeat("é", 200)
	if got := NewPullRequest(1, exact); got.Title != exact {
		t.Errorf("200-character title = %q", got.Title)
	}
}

func show(files []FileChange) string {
	var b strings.Builder
	for _, f := range files {
		line, _ := json.Marshal(f)
		b.Write(line)
		b.WriteString(" ")
	}
	return b.String()
}

func TestNewChangeRerunKeepsTime(t *testing.T) {
	rerun := &Change{SHA: shaA, At: "2026-12-14T10:00:00Z", Score: [2]*float64{num(1), num(2)}, Files: []FileChange{}}
	c := NewChange(ChangeInput{SHA: shaA, At: time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), After: 2, Rerun: rerun})
	if c.At != rerun.At {
		t.Errorf("re-run at = %s, want the stored %s", c.At, rerun.At)
	}
	for _, at := range []string{"", "yesterday", "2026-12-14 10:00:00"} {
		rerun.At = at
		c = NewChange(ChangeInput{SHA: shaA, At: time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), After: 2, Rerun: rerun})
		if c.At != "2026-12-15T09:00:00Z" {
			t.Errorf("re-run of a line stored at %q = %s, want this run's time", at, c.At)
		}
	}
}

func TestNewChangeRerunCapped(t *testing.T) {
	stored := &Change{
		SHA:   shaA,
		At:    "2026-12-14T22:55:01Z",
		PR:    &PullRequest{Number: 5, Title: "first"},
		Score: [2]*float64{num(90), num(91)},
		Files: []FileChange{
			{Path: "a.go", Was: pair(0, 10), Now: pair(10, 10)},
			{Path: "gen/x.go", Unmatched: true, Was: pair(1, 1)},
		},
		More: 500, Up: 1, Down: 2, Added: 3, Removed: 4,
	}
	storedFiles := show(stored.Files)
	previous := &Snapshot{Files: []SnapshotFile{matched("a.go", pair(10, 10)), matched("b.go", pair(1, 2))}}
	current := []SnapshotFile{matched("a.go", pair(9, 10)), matched("b.go", pair(2, 2))}
	in := ChangeInput{SHA: shaA, PR: NewPullRequest(6, "second"), Before: num(50), After: 92, Previous: previous, Current: current, Rerun: stored}
	c := NewChange(in)
	if show(c.Files) != storedFiles || c.More != 500 || c.Up != 1 || c.Down != 2 || c.Added != 3 || c.Removed != 4 {
		t.Errorf("capped rerun = files %s, more %d, up %d, down %d, added %d, removed %d", show(c.Files), c.More, c.Up, c.Down, c.Added, c.Removed)
	}
	if *c.Score[0] != 90 || *c.Score[1] != 92 || c.PR == nil || c.PR.Number != 6 {
		t.Errorf("capped rerun score %v, %v, pr %+v", *c.Score[0], *c.Score[1], c.PR)
	}
	*c.Files[0].Was = [2]int64{}
	c.Files[1].Path = "changed"
	if show(stored.Files) != storedFiles {
		t.Errorf("NewChange returned the stored line's files")
	}
	in.PR = nil
	if c := NewChange(in); c.PR == nil || *c.PR != (PullRequest{Number: 5, Title: "first"}) {
		t.Errorf("capped rerun with no pull request = %+v", c.PR)
	}
}

func TestNewChangeRerunKeepsPullRequest(t *testing.T) {
	stored := &Change{SHA: shaA, PR: &PullRequest{Number: 5, Title: "first"}, Score: [2]*float64{num(90), num(91)}}
	in := ChangeInput{SHA: shaA, After: 92, Previous: &Snapshot{}, Rerun: stored}
	c := NewChange(in)
	if c.PR == nil || *c.PR != *stored.PR {
		t.Fatalf("rerun with no pull request = %+v, want the stored one", c.PR)
	}
	c.PR.Title = "changed"
	if stored.PR.Title != "first" {
		t.Errorf("NewChange returned the stored pull request")
	}
	in.PR = NewPullRequest(6, "second")
	if c := NewChange(in); c.PR != in.PR {
		t.Errorf("rerun with a pull request = %+v, want %+v", c.PR, in.PR)
	}
}

func TestSnapshotEncodeSchema(t *testing.T) {
	data := (&Snapshot{SHA: shaA, At: "2026-12-14T22:55:01Z"}).Encode()
	if !bytes.HasPrefix(data, []byte(`{"schema":1,`)) {
		t.Fatalf("Encode with a zero schema = %s", data)
	}
	if _, err := DecodeSnapshot(data); err != nil {
		t.Errorf("DecodeSnapshot: %v", err)
	}
}

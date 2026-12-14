package patch

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

const MaxDiffBytes = 32 << 20

type FileDiff struct {
	Path  string
	New   bool
	Added []int
}

type diffParser struct {
	files     []FileDiff
	current   FileDiff
	inFile    bool
	hasTarget bool
	deleted   bool
	oldLeft   int
	newLeft   int
	newLine   int
	hunkStart int
	lineNo    int
}

func ParseDiff(r io.Reader) ([]FileDiff, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxDiffBytes+1))
	if err != nil {
		return nil, fmt.Errorf("reading diff: %w", err)
	}
	if len(data) > MaxDiffBytes {
		return nil, fmt.Errorf("diff is too large: more than %d bytes", MaxDiffBytes)
	}
	var p diffParser
	for rest := string(data); rest != ""; {
		var line string
		line, rest, _ = strings.Cut(rest, "\n")
		p.lineNo++
		if err := p.parseLine(strings.TrimSuffix(line, "\r")); err != nil {
			return nil, err
		}
	}
	if p.inHunk() {
		return nil, fmt.Errorf("diff ends inside the hunk at line %d", p.hunkStart)
	}
	p.finishFile()
	return p.files, nil
}

func (p *diffParser) inHunk() bool {
	return p.oldLeft > 0 || p.newLeft > 0
}

func (p *diffParser) parseLine(line string) error {
	if p.inHunk() {
		return p.hunkLine(line)
	}
	switch {
	case strings.HasPrefix(line, "diff --git "):
		p.finishFile()
		p.inFile = true
	case !p.inFile:
	case line == "--- /dev/null":
		p.current.New = true
	case strings.HasPrefix(line, "+++ "):
		return p.targetLine(line[len("+++ "):])
	case strings.HasPrefix(line, "@@"):
		return p.hunkHeader(line)
	}
	return nil
}

func (p *diffParser) finishFile() {
	if p.inFile && len(p.current.Added) > 0 {
		p.files = append(p.files, p.current)
	}
	p.current = FileDiff{}
	p.inFile, p.hasTarget, p.deleted = false, false, false
}

func (p *diffParser) targetLine(value string) error {
	p.hasTarget = true
	if value == "/dev/null" {
		p.deleted = true
		return nil
	}
	path, err := targetPath(value)
	if err != nil {
		return fmt.Errorf("diff line %d: %w", p.lineNo, err)
	}
	p.current.Path = path
	p.deleted = false
	return nil
}

func targetPath(value string) (string, error) {
	path, _, _ := strings.Cut(value, "\t")
	if strings.HasPrefix(value, `"`) {
		quoted, err := strconv.QuotedPrefix(value)
		if err == nil {
			path, err = strconv.Unquote(quoted)
		}
		if err != nil {
			return "", errors.New("malformed quoted path")
		}
	}
	path = strings.TrimPrefix(path, "b/")
	if path == "" {
		return "", errors.New("empty path")
	}
	return path, nil
}

func (p *diffParser) hunkHeader(line string) error {
	if !p.hasTarget {
		return fmt.Errorf("diff line %d: hunk header comes before the file's +++ line", p.lineNo)
	}
	oldCount, newStart, newCount, ok := parseHunkHeader(line)
	if !ok {
		return fmt.Errorf("diff line %d: malformed hunk header", p.lineNo)
	}
	p.oldLeft, p.newLeft, p.newLine, p.hunkStart = oldCount, newCount, newStart, p.lineNo
	return nil
}

func parseHunkHeader(line string) (oldCount, newStart, newCount int, ok bool) {
	ranges, found := strings.CutPrefix(line, "@@ -")
	if found {
		ranges, _, found = strings.Cut(ranges, " @@")
	}
	oldRange, newRange, split := strings.Cut(ranges, " +")
	if !found || !split {
		return 0, 0, 0, false
	}
	_, oldCount, oldOK := parseRange(oldRange)
	newStart, newCount, newOK := parseRange(newRange)
	if !oldOK || !newOK || (newCount > 0 && newStart == 0) || newCount > math.MaxInt32-newStart {
		return 0, 0, 0, false
	}
	return oldCount, newStart, newCount, true
}

func parseRange(text string) (start, count int, ok bool) {
	startText, countText, hasCount := strings.Cut(text, ",")
	start, ok = parseLineNumber(startText)
	count = 1
	if ok && hasCount {
		count, ok = parseLineNumber(countText)
	}
	return start, count, ok
}

func parseLineNumber(text string) (int, bool) {
	n, err := strconv.ParseUint(text, 10, 31)
	return int(n), err == nil
}

func (p *diffParser) hunkLine(line string) error {
	kind := byte(' ')
	if line != "" {
		kind = line[0]
	}
	switch {
	case kind == ' ' && p.oldLeft > 0 && p.newLeft > 0:
		p.oldLeft--
		p.newLeft--
		p.newLine++
	case kind == '+' && p.newLeft > 0:
		if err := p.recordAdded(); err != nil {
			return err
		}
		p.newLeft--
		p.newLine++
	case kind == '-' && p.oldLeft > 0:
		p.oldLeft--
	case kind == '\\':
	default:
		return fmt.Errorf("diff line %d: line does not fit the hunk at line %d", p.lineNo, p.hunkStart)
	}
	return nil
}

func (p *diffParser) recordAdded() error {
	if p.deleted {
		return nil
	}
	added := p.current.Added
	if n := len(added); n > 0 && added[n-1] >= p.newLine {
		return fmt.Errorf("diff line %d: hunk at line %d overlaps an earlier hunk", p.lineNo, p.hunkStart)
	}
	p.current.Added = append(added, p.newLine)
	return nil
}

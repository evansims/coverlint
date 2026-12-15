package coverage

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/evansims/coverlint/internal/patch"
	"github.com/evansims/coverlint/internal/record"
)

var (
	errRecordTooLarge   = errors.New("coverage record skipped: the record would be larger than 4 MiB")
	errRecordInvalid    = errors.New("coverage record skipped: the report has values a record cannot hold")
	errRecordUnwritable = errors.New("coverage record skipped: the record file could not be written")
)

func buildRecord(inp *Input, cr CheckResult, combined *CoverageResult, p *patch.Result) *record.Record {
	rec := &record.Record{
		Schema:   record.Schema,
		Tool:     inp.ToolVersion,
		Passed:   cr.Passed,
		Score:    cr.Score,
		Line:     recordMetric(combined.Line),
		Branch:   recordMetric(combined.Branch),
		Function: recordMetric(combined.Function),
		Thresholds: record.Thresholds{
			MinCoverage: inp.Threshold.MinCoverage,
			MinLine:     inp.Threshold.Line,
			MinBranch:   inp.Threshold.Branch,
			MinFunction: inp.Threshold.Function,
			MinPatch:    inp.MinPatch,
			MinDelta:    inp.MinDelta,
		},
		Violations: make([]string, 0, len(cr.Violations)),
		Files:      recordFiles(combined.Files),
		Patch:      recordPatch(p),
	}
	for _, v := range cr.Violations {
		rec.Violations = append(rec.Violations, FormatViolation(v))
	}
	return rec
}

func recordFiles(files []FileCoverage) []record.File {
	byPath := make(map[string]*record.Metric, len(files))
	for _, f := range files {
		line, seen := byPath[f.Path]
		switch {
		case !seen || line == nil:
			byPath[f.Path] = recordMetric(f.Line)
		case f.Line != nil:
			line.Hit += f.Line.Hit
			line.Total += f.Line.Total
		}
	}
	out := make([]record.File, 0, len(byPath))
	for _, path := range slices.Sorted(maps.Keys(byPath)) {
		out = append(out, record.File{Path: path, Line: byPath[path]})
	}
	return out
}

func recordMetric(m *Metric) *record.Metric {
	if m == nil {
		return nil
	}
	return &record.Metric{Hit: m.Hit, Total: m.Total}
}

func recordPatch(p *patch.Result) *record.Patch {
	if p == nil {
		return nil
	}
	out := &record.Patch{Covered: p.Covered, Total: p.Total, Files: make([]record.PatchFile, 0, len(p.Files))}
	for _, f := range p.Files {
		out.Files = append(out.Files, record.PatchFile{
			Path:       f.Path,
			ReportPath: f.ReportPath,
			Covered:    f.Covered,
			Total:      f.Total,
			Uncovered:  f.Uncovered,
		})
	}
	return out
}

func saveRecord(dir string, rec *record.Record) (string, error) {
	var buf bytes.Buffer
	if err := rec.Encode(&buf); errors.Is(err, record.ErrTooLarge) {
		return "", errRecordTooLarge
	} else if err != nil {
		return "", errRecordInvalid
	}
	path, err := writeRecordFile(dir, buf.Bytes())
	if err != nil {
		return "", errRecordUnwritable
	}
	id := make([]byte, 6)
	_, _ = rand.Read(id)
	if WriteOutput("record-id", hex.EncodeToString(id)) != nil || WriteOutput("record", path) != nil {
		return "", errRecordUnwritable
	}
	return path, nil
}

func writeRecordFile(dir string, data []byte) (string, error) {
	if dir == "" {
		var err error
		if dir, err = os.MkdirTemp(os.Getenv("RUNNER_TEMP"), "coverlint-record-"); err != nil {
			return "", err
		}
	}
	path := filepath.Join(dir, record.FileName)
	return path, os.WriteFile(path, data, 0o644)
}

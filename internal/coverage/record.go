package coverage

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/evansims/coverlint/internal/patch"
	"github.com/evansims/coverlint/internal/record"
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
		Files:      make([]record.File, 0, len(combined.Files)),
		Patch:      recordPatch(p),
	}
	for _, v := range cr.Violations {
		rec.Violations = append(rec.Violations, FormatViolation(v))
	}
	for _, f := range combined.Files {
		rec.Files = append(rec.Files, record.File{Path: f.Path, Line: recordMetric(f.Line)})
	}
	slices.SortFunc(rec.Files, func(a, b record.File) int { return strings.Compare(a.Path, b.Path) })
	return rec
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

func saveRecord(dir string, rec *record.Record) error {
	var buf bytes.Buffer
	if err := rec.Encode(&buf); err != nil {
		return err
	}
	if dir == "" {
		var err error
		if dir, err = os.MkdirTemp("", "coverlint-record-"); err != nil {
			return err
		}
	}
	path := filepath.Join(dir, record.FileName)
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		return err
	}
	id := make([]byte, 6)
	_, _ = rand.Read(id)
	if err := WriteOutput("record-id", hex.EncodeToString(id)); err != nil {
		return err
	}
	return WriteOutput("record", path)
}

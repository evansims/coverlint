package publish

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/evansims/coverlint/internal/record"
	"github.com/evansims/coverlint/internal/report"
)

func (s *store) encodeLines() []byte {
	var data bytes.Buffer
	if err := s.in.Lines.Encode(&data); err != nil {
		s.warnings = append(s.warnings, "The line data could not be stored and was ignored: "+err.Error())
		s.in.Lines = nil
		return nil
	}
	return data.Bytes()
}

func (s *store) recordLines(data []byte) error {
	name := filepath.Join(s.branchDir, linesFile)
	if data == nil {
		return s.remove(name)
	}
	return s.write(name, data)
}

func (s *store) recordReport(stored *Latest, h history) error {
	if s.in.Source == nil {
		s.warnings = append(s.warnings, notUpdatedText)
		return nil
	}
	previous, err := s.readSnapshot()
	if err != nil {
		return err
	}
	changes, err := s.root.ReadFile(filepath.Join(s.branchDir, changesFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	in := report.Input{
		Site:     report.Site{Repo: s.in.Repo, ServerURL: s.in.ServerURL, Branch: s.in.Branch},
		SHA:      s.in.SHA,
		At:       s.in.At,
		Record:   s.in.Record,
		Lines:    s.in.Lines,
		Status:   reportStatus(s.in.Record),
		Points:   historyPoints(h.lines()),
		PR:       s.in.MergedPR,
		Previous: previous,
		Changes:  changes,
		Source:   s.in.Source,
	}
	if stored != nil && stored.SHA != s.in.SHA {
		score := stored.Record.Score
		in.Before = &score
	}
	in.Comparable = previous != nil && stored != nil && previous.SHA == stored.SHA
	result, err := report.Build(in, reportSink{s})
	if errors.Is(err, report.ErrSource) {
		s.warnings = append(s.warnings, notUpdatedText)
		return s.remove(filepath.Join(s.branchDir, reportFile))
	}
	if err != nil {
		return err
	}
	s.warnings = append(s.warnings, result.Warnings...)
	if err := s.write(filepath.Join(s.branchDir, reportFile), result.Snapshot); err != nil {
		return err
	}
	if err := s.write(filepath.Join(s.branchDir, changesFile), result.Changes); err != nil {
		return err
	}
	return s.removeStale(result.Paths)
}

func reportStatus(rec *record.Record) []string {
	var status []string
	if !rec.Passed {
		status = append(status, failingAlert(rec))
	}
	if sentence := minimumSentence(rec); sentence != "" {
		status = append(status, sentence)
	}
	return status
}

func (s *store) readSnapshot() (*report.Snapshot, error) {
	f, err := s.root.Open(filepath.Join(s.branchDir, reportFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, report.MaxSnapshotBytes+1))
	if err != nil {
		return nil, err
	}
	snapshot, err := report.DecodeSnapshot(data)
	if err != nil {
		s.warnings = append(s.warnings, rebuiltText)
		return nil, nil
	}
	return snapshot, nil
}

func (s *store) removeStale(keep []string) error {
	kept := make(map[string]bool, len(keep))
	for _, p := range keep {
		kept[p] = true
	}
	for _, top := range reportDirs {
		info, err := s.root.Lstat(top)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			if err := s.remove(top); err != nil {
				return err
			}
			continue
		}
		if err := s.removeStaleIn(top, kept); err != nil {
			return err
		}
	}
	return nil
}

func (s *store) removeStaleIn(dir string, kept map[string]bool) error {
	f, err := s.root.Open(filepath.FromSlash(dir))
	if err != nil {
		return err
	}
	entries, err := f.ReadDir(-1)
	_ = f.Close()
	if err != nil {
		return err
	}
	for _, e := range entries {
		name := dir + "/" + e.Name()
		switch {
		case e.IsDir():
			if err := s.removeStaleIn(name, kept); err != nil {
				return err
			}
		case !kept[name]:
			if err := s.remove(filepath.FromSlash(name)); err != nil {
				return err
			}
		}
	}
	if s.root.Remove(filepath.FromSlash(dir)) == nil {
		s.changed = true
	}
	return nil
}

func (s *store) remove(name string) error {
	err := s.root.Remove(name)
	switch {
	case err == nil:
		s.changed = true
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	return nil
}

type reportSink struct {
	s *store
}

var errNotReportPage = errors.New("the report tried to write outside its own pages")

func reportPage(name string) bool {
	switch name {
	case report.HomePage, report.FilesPage, report.ChangesPage:
		return true
	}
	parts := strings.Split(name, "/")
	if len(parts) < 2 || !slices.Contains(reportDirs, parts[0]) {
		return false
	}
	for _, part := range parts[1:] {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

func (k reportSink) Exists(name string) bool {
	if !reportPage(name) {
		return false
	}
	parts := strings.Split(name, "/")
	for i := range parts {
		info, err := k.s.root.Lstat(filepath.Join(parts[:i+1]...))
		if err != nil {
			return false
		}
		if i < len(parts)-1 && !info.IsDir() {
			return false
		}
		if i == len(parts)-1 {
			return info.Mode().IsRegular()
		}
	}
	return false
}

func (k reportSink) Write(name string, data []byte) error {
	if !reportPage(name) {
		return errNotReportPage
	}
	if err := k.clearWay(name); err != nil {
		return err
	}
	path := filepath.FromSlash(name)
	if dir := filepath.Dir(path); dir != "." {
		if err := k.s.root.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return k.s.write(path, data)
}

func (k reportSink) clearWay(name string) error {
	parts := strings.Split(name, "/")
	if !slices.Contains(reportDirs, parts[0]) {
		return nil
	}
	for i := range parts {
		path := filepath.Join(parts[:i+1]...)
		info, err := k.s.root.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		last := i == len(parts)-1
		if (!last && info.IsDir()) || (last && info.Mode().IsRegular()) {
			continue
		}
		if err := k.s.root.RemoveAll(path); err != nil {
			return err
		}
		k.s.changed = true
		return nil
	}
	return nil
}

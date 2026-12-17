package coverage

import (
	"cmp"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/evansims/coverlint/internal/record"
	"github.com/evansims/coverlint/internal/repopath"
)

func sarifRepoPaths(inp *Input, combined *CoverageResult) (func(string) (string, bool), bool) {
	tree, ok := readTree(inp.TreePath)
	if !ok {
		return nil, false
	}
	reportPaths := slices.Concat(slices.Collect(maps.Keys(combined.FileDetails)), slices.Collect(maps.Keys(combined.BlockDetails)))
	slices.Sort(reportPaths)
	reportPaths = slices.Compact(reportPaths)
	kinds := map[string]string{}
	if data := buildLines(inp, combined); data != nil {
		for _, f := range data.Files {
			kinds[f.Path] = f.Kind
		}
	}
	entries := make([]repopath.Entry, len(reportPaths))
	for i, p := range reportPaths {
		entries[i] = repopath.Entry{ReportPath: p, Kind: kinds[p]}
	}
	mapped := repopath.MapPathsShared(entries, lineDataDir(inp.WorkDir), tree, treeModules(tree))
	byReport := make(map[string]string, len(reportPaths))
	for i, p := range reportPaths {
		if mapped[i] != "" {
			byReport[p] = mapped[i]
		}
	}
	return func(reportPath string) (string, bool) {
		p, ok := byReport[reportPath]
		return p, ok
	}, true
}

func readTree(treePath string) ([]string, bool) {
	if treePath == "" {
		return nil, false
	}
	data, err := os.ReadFile(treePath)
	if err != nil {
		return nil, false
	}
	var tree []string
	for p := range strings.SplitSeq(string(data), "\x00") {
		if record.CheckRepoPath(p) == nil {
			tree = append(tree, p)
		}
	}
	return tree, true
}

func treeModules(tree []string) []repopath.Module {
	var gomods []string
	for _, p := range tree {
		if path.Base(p) == "go.mod" {
			gomods = append(gomods, p)
		}
	}
	slices.SortFunc(gomods, func(a, b string) int {
		return cmp.Or(cmp.Compare(strings.Count(a, "/"), strings.Count(b, "/")), strings.Compare(a, b))
	})
	gomods = slices.Compact(gomods)
	gomods = gomods[:min(len(gomods), repopath.MaxModules)]
	var modules []repopath.Module
	for _, p := range gomods {
		data, ok := readModuleFile(p)
		if !ok {
			continue
		}
		if module, ok := repopath.ParseModule(data); ok {
			dir := path.Dir(p)
			if dir == "." {
				dir = ""
			}
			modules = append(modules, repopath.Module{Dir: dir, Path: module})
		}
	}
	return modules
}

func readModuleFile(name string) ([]byte, bool) {
	name = filepath.FromSlash(name)
	if info, err := os.Lstat(name); err != nil || !info.Mode().IsRegular() || info.Size() > repopath.MaxModuleBytes {
		return nil, false
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, false
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, repopath.MaxModuleBytes+1))
	if err != nil || len(data) > repopath.MaxModuleBytes {
		return nil, false
	}
	return data, true
}

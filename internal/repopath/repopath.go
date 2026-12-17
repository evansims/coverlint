package repopath

import (
	"strconv"
	"strings"

	"github.com/evansims/coverlint/internal/lines"
)

const (
	MaxModules     = 500
	MaxModuleBytes = 1 << 20
)

type Module struct {
	Dir  string
	Path string
}

type Entry struct {
	ReportPath string
	Kind       string
}

type entryClass int

const (
	otherClass entryClass = iota
	goClass
	absoluteClass
)

type normalised struct {
	path   string
	starts []int
	class  entryClass
}

func (n normalised) dropped(j int) string {
	return n.path[n.starts[j]:]
}

func (n normalised) segments() int {
	return len(n.starts)
}

func ParseModule(gomod []byte) (string, bool) {
	text := strings.TrimPrefix(string(gomod), "\ufeff")
	inBlock, inOtherBlock := false, false
	for line := range strings.Lines(text) {
		line, _, _ = strings.Cut(line, "//")
		line = strings.TrimSpace(line)
		switch {
		case line == "":
			continue
		case inBlock:
			return modulePath(line)
		case inOtherBlock:
			inOtherBlock = line != ")"
			continue
		}
		rest, ok := strings.CutPrefix(line, "module")
		if !ok || rest != "" && !strings.ContainsAny(rest[:1], " \t(\"`") {
			inOtherBlock = strings.HasSuffix(line, "(")
			continue
		}
		rest = strings.TrimSpace(rest)
		if rest == "(" {
			inBlock = true
			continue
		}
		return modulePath(rest)
	}
	return "", false
}

func modulePath(s string) (string, bool) {
	if strings.HasPrefix(s, `"`) || strings.HasPrefix(s, "`") {
		unquoted, err := strconv.Unquote(s)
		if err != nil {
			return "", false
		}
		s = unquoted
	}
	if fields := strings.Fields(s); len(fields) != 1 || fields[0] != s || s == ")" {
		return "", false
	}
	return s, true
}

type mapper struct {
	exact    map[string]bool
	byModule map[string][]string
	base     string
	roots    [3][]string
}

func MapPaths(entries []Entry, workDir string, tree []string, modules []Module) []string {
	out := MapPathsShared(entries, workDir, tree, modules)
	claims := make(map[string]int, len(out))
	for _, p := range out {
		if p != "" {
			claims[p]++
		}
	}
	for i, p := range out {
		if claims[p] > 1 {
			out[i] = ""
		}
	}
	return out
}

func MapPathsShared(entries []Entry, workDir string, tree []string, modules []Module) []string {
	m := mapper{exact: make(map[string]bool, len(tree)), byModule: make(map[string][]string)}
	for _, p := range tree {
		if p != "" {
			m.exact[p] = true
		}
	}
	for _, mod := range modules {
		m.byModule[mod.Path] = append(m.byModule[mod.Path], mod.Dir)
	}
	if n, ok := normalise(workDir); ok {
		m.base = n.path
	}

	norms := make([]normalised, len(entries))
	valid := make([]bool, len(entries))
	var seen [3]bool
	for i, e := range entries {
		norms[i], valid[i] = normalise(e.ReportPath)
		if !valid[i] {
			continue
		}
		norms[i].class = classOf(e)
		class := norms[i].class
		dir := strings.Split(norms[i].path, "/")
		dir = dir[:len(dir)-1]
		if !seen[class] {
			m.roots[class], seen[class] = dir, true
		}
		m.roots[class] = m.roots[class][:commonPrefix(m.roots[class], dir)]
	}

	out := make([]string, len(entries))
	pending := make(map[string][]int)
	for i, e := range entries {
		if !valid[i] {
			continue
		}
		var decided bool
		if out[i], decided = m.match(e, norms[i]); !decided {
			pending[norms[i].path] = append(pending[norms[i].path], i)
		}
	}
	for ending, owner := range endingOwners(m.exact, pending) {
		if owner != "" {
			for _, i := range pending[ending] {
				out[i] = owner
			}
		}
	}
	return out
}

func (m mapper) match(e Entry, n normalised) (string, bool) {
	if e.Kind == lines.KindGo {
		if p, owned := m.moduleMatch(n); owned {
			return p, true
		}
	}
	if m.exact[n.path] {
		return n.path, true
	}
	if m.base != "" && !isAbsolute(e.ReportPath) && m.exact[m.base+"/"+n.path] {
		return m.base + "/" + n.path, true
	}
	if e.Kind == "" {
		if p, owned := m.moduleMatch(n); owned {
			return p, true
		}
	}
	p := m.commonRoot(n)
	return p, p != ""
}

func (m mapper) moduleMatch(n normalised) (string, bool) {
	for k := n.segments() - 1; k >= 1; k-- {
		dirs, ok := m.byModule[n.path[:n.starts[k]-1]]
		if !ok {
			continue
		}
		rest, found := n.dropped(k), ""
		for _, dir := range dirs {
			candidate := rest
			if dir != "" {
				candidate = dir + "/" + rest
			}
			if !m.exact[candidate] || candidate == found {
				continue
			}
			if found != "" {
				return "", true
			}
			found = candidate
		}
		return found, true
	}
	return "", false
}

func (m mapper) commonRoot(n normalised) string {
	limit := len(m.roots[n.class])
	if n.class != otherClass && limit == 0 {
		limit = n.segments() - 1
	}
	for j := 1; j <= limit; j++ {
		if p := n.dropped(j); m.exact[p] {
			return p
		}
	}
	return ""
}

func endingOwners(exact map[string]bool, pending map[string][]int) map[string]string {
	owners := make(map[string]string, len(pending))
	if len(pending) == 0 {
		return owners
	}
	for p := range exact {
		for i := strings.IndexByte(p, '/'); i >= 0; {
			ending := p[i+1:]
			if _, wanted := pending[ending]; wanted {
				if _, taken := owners[ending]; taken {
					owners[ending] = ""
				} else {
					owners[ending] = p
				}
			}
			next := strings.IndexByte(ending, '/')
			if next < 0 {
				break
			}
			i += next + 1
		}
	}
	return owners
}

func normalise(p string) (normalised, bool) {
	p = strings.ReplaceAll(p, `\`, "/")
	p = strings.TrimPrefix(p, driveLetter(p))
	for strings.HasPrefix(p, "./") {
		p = p[2:]
	}
	var segs []string
	for _, segment := range strings.Split(p, "/") {
		switch segment {
		case "":
			continue
		case ".", "..":
			return normalised{}, false
		}
		segs = append(segs, segment)
	}
	if len(segs) == 0 {
		return normalised{}, false
	}
	n := normalised{path: strings.Join(segs, "/"), starts: make([]int, len(segs))}
	for j := 1; j < len(segs); j++ {
		n.starts[j] = n.starts[j-1] + len(segs[j-1]) + 1
	}
	return n, true
}

func classOf(e Entry) entryClass {
	switch {
	case e.Kind == lines.KindGo:
		return goClass
	case isAbsolute(e.ReportPath):
		return absoluteClass
	default:
		return otherClass
	}
}

func commonPrefix(a, b []string) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}

func isAbsolute(path string) bool {
	return driveLetter(path) != "" || strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\`)
}

func driveLetter(path string) string {
	if len(path) >= 2 && path[1] == ':' && ('a' <= path[0]|0x20 && path[0]|0x20 <= 'z') {
		return path[:2]
	}
	return ""
}

package coverage

import (
	"fmt"
	"io"
	"strings"
)

// Annotator controls annotation emission based on an AnnotationConfig.
// It tracks how many annotations have been emitted and respects mode/cap settings.
type Annotator struct {
	config AnnotationConfig
	writer io.Writer
	count  int
}

// NewAnnotator creates an Annotator that writes to the given writer
// using the provided configuration.
func NewAnnotator(config AnnotationConfig, w io.Writer) *Annotator {
	return &Annotator{
		config: config,
		writer: w,
	}
}

// Emit writes a GitHub Actions annotation if permitted by the current config.
// It does nothing when annotations are disabled or the cap has been reached.
func (a *Annotator) Emit(level, message string) {
	a.write(fmt.Sprintf("::%s::%s\n", level, sanitizeWorkflowCommand(message)))
}

func (a *Annotator) EmitFile(level, file string, startLine, endLine int, message string) {
	a.write(fmt.Sprintf("::%s file=%s,line=%d,endLine=%d::%s\n",
		level, escapeProperty(file), startLine, endLine, sanitizeWorkflowCommand(message)))
}

func (a *Annotator) write(command string) {
	if a.config.Mode == "none" {
		return
	}
	if a.config.Mode == "limited" && a.count >= a.config.MaxCount {
		return
	}
	_, _ = io.WriteString(a.writer, command)
	a.count++
}

var propertyEscaper = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C")

func escapeProperty(s string) string {
	return propertyEscaper.Replace(s)
}

// Count returns the number of annotations emitted so far.
func (a *Annotator) Count() int {
	return a.count
}

package md

import (
	"strings"
	"unicode"
)

var spanSafe = strings.NewReplacer(
	"\r", " ",
	"\n", " ",
	"\u061c", "\ufffd",
	"\u200e", "\ufffd",
	"\u200f", "\ufffd",
	"\u202a", "\ufffd",
	"\u202b", "\ufffd",
	"\u202c", "\ufffd",
	"\u202d", "\ufffd",
	"\u202e", "\ufffd",
	"\u2066", "\ufffd",
	"\u2067", "\ufffd",
	"\u2068", "\ufffd",
	"\u2069", "\ufffd",
	"\u2028", "\ufffd",
	"\u2029", "\ufffd",
)

func Code(s string) string {
	return Span(strings.ReplaceAll(s, "|", "\\|"))
}

func Span(s string) string {
	if s == "" {
		return "` `"
	}
	s = spanSafe.Replace(s)
	longest, run := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", longest+1)
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		s = " " + s + " "
	}
	return fence + s + fence
}

func Text(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case strings.ContainsRune("\\`*_[]()|~#!", r):
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		case r == '&':
			b.WriteString("&amp;")
		case r == '\r' || r == '\n' || r == '\t' || r == '\u2028' || r == '\u2029':
			b.WriteByte(' ')
		case unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r):
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

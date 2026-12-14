package md

import "strings"

var cellSafe = strings.NewReplacer("|", "\\|", "\r", " ", "\n", " ")

func Code(s string) string {
	if s == "" {
		return "` `"
	}
	s = cellSafe.Replace(s)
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

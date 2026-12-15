package md

import "testing"

func TestCodeSpan(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"a|b", "`a\\|b`"},
		{"a`b", "``a`b``"},
		{"`x", "`` `x ``"},
		{"x`", "`` x` ``"},
		{"a``b`", "``` a``b` ```"},
		{"src/main.ts", "`src/main.ts`"},
		{"a\nb\rc", "`a b c`"},
		{"", "` `"},
	}
	for _, tt := range tests {
		if got := Code(tt.in); got != tt.want {
			t.Errorf("Code(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestText(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"a|b *c* _d_ [x](y) <b>&amp; `e` ~f~ #1 !g \\h\r\nnext\x07", "a\\|b \\*c\\* \\_d\\_ \\[x\\]\\(y\\) &lt;b&gt;&amp;amp; \\`e\\` \\~f\\~ \\#1 \\!g \\\\h  next"},
		{"a\tb", "a b"},
		{"a\u061cb\u200ec\u200fd\u202ae\u202bf\u202cg\u202dh\u202ei\u2066j\u2067k\u2068l\u2069m", "abcdefghijklm"},
		{"a\u2028b\u2029c", "a b c"},
		{"a\x1b\x7f\u0085b", "ab"},
		{"a\xffb", "a\ufffdb"},
		{"plain title", "plain title"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := Text(tt.in); got != tt.want {
			t.Errorf("Text(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

package terminal

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Escape makes control characters and invalid UTF-8 visible in terminal output,
// while preserving newlines and tabs for layout.
func Escape(s string) string {
	var b strings.Builder
	start := 0
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		invalid := r == utf8.RuneError && size == 1
		if invalid {
			r = rune(s[i])
		}
		if invalid || (unicode.IsControl(r) && r != '\n' && r != '\t') {
			b.WriteString(s[start:i])
			fmt.Fprintf(&b, `\x%02x`, r)
			start = i + size
		}
		i += size
	}
	if start == 0 {
		return s
	}
	b.WriteString(s[start:])
	return b.String()
}

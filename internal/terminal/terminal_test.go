package terminal

import "testing"

func TestEscape(t *testing.T) {
	const input = "café\t\n\x00\r\x7f\u0085\x9fé�"
	const want = "café\t\n\\x00\\x0d\\x7f\\x85\\x9fé�"
	if got := Escape(input); got != want {
		t.Errorf("Escape(%q) = %q; want %q", input, got, want)
	}
}

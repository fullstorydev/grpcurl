package main

import (
	"bytes"
	"testing"
)

func TestEscapeWriter(t *testing.T) {
	testCases := map[string]string{
		"héllo, 世界 🎉\n\tok\r\n\x1e": "héllo, 世界 🎉\n\tok\r\n\x1e",
		"\x1b]52;c;aGk=\x07":        `\u001b]52;c;aGk=\u0007`,
		"real\rfake":                `real\u000dfake`,
		"\x00\x7f\u009b":            `\u0000\u007f\u009b`,
		"bad\x9b\xc2":               `bad\x9b\xc2`,
	}
	for in, want := range testCases {
		var buf bytes.Buffer
		n, err := escapeWriter{&buf}.Write([]byte(in))
		if err != nil || n != len(in) {
			t.Errorf("Write(%q) = %d, %v; want %d, nil", in, n, err, len(in))
		}
		if got := buf.String(); got != want {
			t.Errorf("Write(%q) wrote %q; want %q", in, got, want)
		}
	}
}

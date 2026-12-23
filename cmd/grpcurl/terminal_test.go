package main

import (
	"bytes"
	"testing"
)

func TestSanitizingWriter(t *testing.T) {
	testCases := map[string]string{
		"héllo, 世界 🎉\n\tok\r\n\x1e": "héllo, 世界 🎉\n\tok\r\n\x1e",
		"\x1b]52;c;aGk=\x07":        "\ufffd]52;c;aGk=\ufffd",
		"real\rfake":                "real\ufffdfake",
		"\x00\x7f\u009b":            "\ufffd\ufffd\ufffd",
		"bad\x9b\xc2":               "bad\ufffd\ufffd",
	}
	for in, want := range testCases {
		var buf bytes.Buffer
		n, err := sanitizingWriter{&buf}.Write([]byte(in))
		if err != nil || n != len(in) {
			t.Errorf("Write(%q) = %d, %v; want %d, nil", in, n, err, len(in))
		}
		if got := buf.String(); got != want {
			t.Errorf("Write(%q) wrote %q; want %q", in, got, want)
		}
	}
}

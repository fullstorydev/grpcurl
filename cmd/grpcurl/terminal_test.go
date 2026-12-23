package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/golang/protobuf/proto" //lint:ignore SA1019 required by grpcurl.Formatter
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

func TestJSONSanitized(t *testing.T) {
	const value = "a\x7f\u009b世"
	formatter := jsonSanitized(func(proto.Message) (string, error) {
		b, err := json.Marshal(value)
		return string(b), err
	})
	out, err := formatter(nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := `"a\u007f\u009b世"`; out != want {
		t.Errorf("got %q; want %q", out, want)
	}
	var decoded string
	if err := json.Unmarshal([]byte(out), &decoded); err != nil || decoded != value {
		t.Errorf("decoded %q, %v; want %q", decoded, err, value)
	}
}

package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/fullstorydev/grpcurl"
	"github.com/golang/protobuf/proto" //lint:ignore SA1019 required by grpcurl.Formatter
	"google.golang.org/grpc/grpclog"
)

// All output goes through these, so that text from a server (status messages,
// symbol names, comments, headers, etc) cannot drive the user's terminal.
var (
	stdout io.Writer = sanitizingWriter{os.Stdout}
	stderr io.Writer = sanitizingWriter{os.Stderr}
)

// sanitizingWriter replaces control characters and invalid UTF-8 with U+FFFD.
// It expects each call to Write to contain only whole runes.
type sanitizingWriter struct {
	w io.Writer
}

func (s sanitizingWriter) Write(p []byte) (int, error) {
	var buf bytes.Buffer
	for i := 0; i < len(p); {
		r, size := utf8.DecodeRune(p[i:])
		isCRLF := r == '\r' && i+1 < len(p) && p[i+1] == '\n'
		if !isSafeRune(r) && !isCRLF {
			r = utf8.RuneError
		}
		buf.WriteRune(r)
		i += size
	}
	if _, err := s.w.Write(buf.Bytes()); err != nil {
		return 0, err
	}
	return len(p), nil
}

// jsonSanitized wraps a JSON formatter to encode DEL and the C1 control
// characters, which JSON allows to appear unescaped. They can only occur inside
// strings, so the output decodes to the same values.
func jsonSanitized(f grpcurl.Formatter) grpcurl.Formatter {
	return func(m proto.Message) (string, error) {
		out, err := f(m)
		if err != nil || strings.IndexFunc(out, isRawJSONControl) < 0 {
			return out, err
		}
		var buf strings.Builder
		for _, r := range out {
			if isRawJSONControl(r) {
				fmt.Fprintf(&buf, `\u%04x`, r)
			} else {
				buf.WriteRune(r)
			}
		}
		return buf.String(), nil
	}
}

func isRawJSONControl(r rune) bool {
	return r >= 0x7f && r <= 0x9f
}

func isSafeRune(r rune) bool {
	// 0x1E is the record separator between messages in the text format.
	return r == '\n' || r == '\t' || r == '\x1e' || !unicode.IsControl(r)
}

// sanitizeGRPCLogs sends gRPC's own logs through stderr. It otherwise behaves
// like gRPC's default logger, which writes directly to os.Stderr, except that
// GRPC_GO_LOG_FORMATTER=json is not honored: the public API cannot request it,
// and that format leaves DEL and C1 control characters as is.
func sanitizeGRPCLogs() {
	infoW, warningW, errorW := io.Discard, io.Discard, io.Discard
	switch strings.ToLower(os.Getenv("GRPC_GO_LOG_SEVERITY_LEVEL")) {
	case "", "error":
		errorW = stderr
	case "warning":
		warningW = stderr
	case "info":
		infoW = stderr
	}
	verbosity, _ := strconv.Atoi(os.Getenv("GRPC_GO_LOG_VERBOSITY_LEVEL"))
	grpclog.SetLoggerV2(grpclog.NewLoggerV2WithVerbosity(infoW, warningW, errorW, verbosity))
}

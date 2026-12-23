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

	"google.golang.org/grpc/grpclog"
)

// All output goes through these, so that text from a server (status messages,
// symbol names, comments, headers, etc) cannot drive the user's terminal.
var (
	stdout = terminalSafe(os.Stdout)
	stderr = terminalSafe(os.Stderr)
)

// terminalSafe wraps f to escape control characters if f is a terminal. Output
// to pipes and files is left byte-for-byte intact.
func terminalSafe(f *os.File) io.Writer {
	if fi, err := f.Stat(); err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return f
	}
	return escapeWriter{f}
}

// escapeWriter expects each call to Write to contain only whole runes. A rune
// split across calls is escaped as invalid UTF-8.
type escapeWriter struct {
	w io.Writer
}

func (e escapeWriter) Write(p []byte) (int, error) {
	var buf bytes.Buffer
	for i := 0; i < len(p); {
		r, size := utf8.DecodeRune(p[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&buf, `\x%02x`, p[i])
		case isSafeRune(r) || (r == '\r' && i+1 < len(p) && p[i+1] == '\n'):
			buf.Write(p[i : i+size])
		default:
			// this form keeps JSON output valid
			fmt.Fprintf(&buf, `\u%04x`, r)
		}
		i += size
	}
	if _, err := e.w.Write(buf.Bytes()); err != nil {
		return 0, err
	}
	return len(p), nil
}

func isSafeRune(r rune) bool {
	// 0x1E is the record separator between messages in the text format.
	return r == '\n' || r == '\t' || r == '\x1e' || !unicode.IsControl(r)
}

// escapeGRPCLogs sends gRPC's own logs through stderr. It otherwise behaves
// like gRPC's default logger, which writes directly to os.Stderr.
func escapeGRPCLogs() {
	if _, ok := stderr.(escapeWriter); !ok {
		return
	}
	// The public API cannot request JSON logs, so leave the default logger,
	// whose JSON encoding already escapes ASCII control characters.
	if strings.EqualFold(os.Getenv("GRPC_GO_LOG_FORMATTER"), "json") {
		return
	}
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

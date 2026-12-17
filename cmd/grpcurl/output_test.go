package main

import (
	"os"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestFailEscapesReflectionError(t *testing.T) {
	stderr, err := os.CreateTemp(t.TempDir(), "stderr")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stderr.Close() })
	origStderr, origExit := os.Stderr, exit
	t.Cleanup(func() { os.Stderr, exit = origStderr, origExit })
	os.Stderr = stderr
	var exitCode int
	exit = func(code int) { exitCode = code }

	err = status.Errorf(codes.Internal, "failed to query for service descriptor %q: %s", "example.Service", "bad\x00 message")
	fail(err, "Error invoking method %q", "example.Service/Call")

	got, err := os.ReadFile(stderr.Name())
	if err != nil {
		t.Fatal(err)
	}
	want := "Error invoking method \"example.Service/Call\": rpc error: code = Internal desc = " +
		"failed to query for service descriptor \"example.Service\": bad\\x00 message\n"
	if string(got) != want {
		t.Errorf("stderr = %q; want %q", got, want)
	}
	if exitCode != 1 {
		t.Errorf("exit code = %d; want 1", exitCode)
	}
}

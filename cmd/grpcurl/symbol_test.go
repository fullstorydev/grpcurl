package main

import (
	"flag"
	"net"
	"path/filepath"
	"testing"

	"google.golang.org/grpc"
	grpcreflection "google.golang.org/grpc/reflection"

	"github.com/fullstorydev/grpcurl"
	grpcurl_testing "github.com/fullstorydev/grpcurl/internal/testing"
)

// Type names in descriptions have a leading dot, so names in that form are
// accepted by list, describe and invoke.
func TestSymbolWithLeadingDot(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	svr := grpc.NewServer()
	grpcurl_testing.RegisterTestServiceServer(svr, grpcurl_testing.TestServer{})
	grpcreflection.Register(svr)
	go svr.Serve(lis)
	defer svr.Stop()

	oldFlags, oldPlaintext, oldSet, oldDir := flags, *plaintext, *protosetOut, *protoOut
	defer func() {
		flags, *plaintext, *protosetOut, *protoOut = oldFlags, oldPlaintext, oldSet, oldDir
	}()
	*plaintext = true

	t.Run("invoke", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("invoke failed: %v", r)
			}
		}()
		flags = flag.NewFlagSet("grpcurl", flag.ContinueOnError)
		if err := flags.Parse([]string{lis.Addr().String(), ".testing.TestService/EmptyCall"}); err != nil {
			t.Fatal(err)
		}
		if code := run(); code != 0 {
			t.Fatalf("invoke exited with %d", code)
		}
	})

	for _, verb := range []string{"list", "describe"} {
		t.Run(verb, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("%s failed: %v", verb, r)
				}
			}()
			*protosetOut = filepath.Join(t.TempDir(), "out.protoset")
			*protoOut = t.TempDir()
			flags = flag.NewFlagSet("grpcurl", flag.ContinueOnError)
			if err := flags.Parse([]string{lis.Addr().String(), verb, ".testing.TestService"}); err != nil {
				t.Fatal(err)
			}
			if code := run(); code != 0 {
				t.Fatalf("%s exited with %d", verb, code)
			}

			check := func(src grpcurl.DescriptorSource, err error) {
				t.Helper()
				if err != nil {
					t.Error(err)
				} else if _, err := src.FindSymbol("testing.TestService"); err != nil {
					t.Error(err)
				}
			}
			check(grpcurl.DescriptorSourceFromProtoSets(*protosetOut))
			check(grpcurl.DescriptorSourceFromProtoFiles([]string{*protoOut}, "test.proto"))
		})
	}
}

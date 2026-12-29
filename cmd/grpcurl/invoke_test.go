package main

import (
	"flag"
	"net"
	"path/filepath"
	"testing"

	"github.com/fullstorydev/grpcurl"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	grpcreflection "google.golang.org/grpc/reflection"
)

func TestInvokeExportsDescriptors(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	healthpb.RegisterHealthServer(server, health.NewServer())
	grpcreflection.Register(server)
	go server.Serve(lis)
	defer server.Stop()

	oldFlags, oldPlaintext, oldSet, oldDir := flags, *plaintext, *protosetOut, *protoOut
	defer func() {
		flags, *plaintext, *protosetOut, *protoOut = oldFlags, oldPlaintext, oldSet, oldDir
	}()
	*plaintext = true
	for _, method := range []string{"grpc.health.v1.Health/Check", "grpc.health.v1.Health.Check"} {
		t.Run(method, func(t *testing.T) {
			*protosetOut = filepath.Join(t.TempDir(), "health.protoset")
			*protoOut = t.TempDir()
			flags = flag.NewFlagSet("grpcurl", flag.ContinueOnError)
			if err := flags.Parse([]string{lis.Addr().String(), method}); err != nil {
				t.Fatal(err)
			}
			if code := run(); code != 0 {
				t.Fatalf("invocation exited with %d", code)
			}

			check := func(src grpcurl.DescriptorSource, err error) {
				t.Helper()
				if err != nil {
					t.Error(err)
				} else if _, err := src.FindSymbol("grpc.health.v1.Health.Check"); err != nil {
					t.Error(err)
				}
			}
			check(grpcurl.DescriptorSourceFromProtoSets(*protosetOut))
			check(grpcurl.DescriptorSourceFromProtoFiles([]string{*protoOut}, "grpc/health/v1/health.proto"))
		})
	}
}

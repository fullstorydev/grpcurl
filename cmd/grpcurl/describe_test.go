package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDescribeExportsAllProtos(t *testing.T) {
	if len(os.Args) > 2 && os.Args[2] == "--" {
		os.Args = append(os.Args[:1], os.Args[3:]...)
		main()
		return
	}

	outDir, err := os.MkdirTemp(".", ".describe-protos-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(outDir); err != nil {
			t.Error(err)
		}
	})

	importPath := filepath.Join("..", "..", "internal", "testing", "cmd", "bankdemo")
	cmd := exec.Command(os.Args[0], "-test.run=^TestDescribeExportsAllProtos$", "--",
		"-import-path", importPath, "-proto", "bank.proto", "-proto", "support.proto",
		"-proto-out-dir", outDir, "describe")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("describe with -proto-out-dir failed: %v\n%s", err, output)
	}
	for _, name := range []string{"bank.proto", "support.proto"} {
		if _, err := os.Stat(filepath.Join(outDir, name)); err != nil {
			t.Errorf("expected describe to export %s: %v", name, err)
		}
	}
}

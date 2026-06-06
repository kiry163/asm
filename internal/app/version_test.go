package app

import (
	"bytes"
	"testing"
)

func TestRunVersionPrintsVersion(t *testing.T) {
	oldVersion := Version
	Version = "v1.2.3"
	t.Cleanup(func() {
		Version = oldVersion
	})

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := Run([]string{"version"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run(version) exit code = %d, stderr = %q", code, stderr.String())
	}

	if stdout.String() != "asm v1.2.3\n" {
		t.Fatalf("Run(version) stdout = %q, want %q", stdout.String(), "asm v1.2.3\n")
	}
}

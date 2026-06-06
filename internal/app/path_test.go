package app

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestRunPathPrintsConfigPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := Run([]string{"path"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run(path) exit code = %d, stderr = %q", code, stderr.String())
	}

	want := filepath.Join(home, ".config", "asm.json") + "\n"
	if stdout.String() != want {
		t.Fatalf("Run(path) stdout = %q, want %q", stdout.String(), want)
	}
}

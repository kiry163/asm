package app

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunAddListAndRm(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := Run([]string{"add", "g", "git", "git shortcut"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run(add) exit code = %d, stderr = %q", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Run([]string{"list"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run(list) exit code = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "g\tgit\tgit shortcut") {
		t.Fatalf("Run(list) stdout = %q, want added alias", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Run([]string{"rm", "g"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run(rm) exit code = %d, stderr = %q", code, stderr.String())
	}

	stdout.Reset()
	stderr.Reset()
	code = Run([]string{"list"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("Run(list after rm) exit code = %d, stderr = %q", code, stderr.String())
	}
	if strings.Contains(stdout.String(), "g\tgit") {
		t.Fatalf("Run(list after rm) stdout = %q, want alias removed", stdout.String())
	}
}

func TestRunAddRejectsInvalidAliasName(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := Run([]string{"add", "bad name", "git"}, &stdout, &stderr)
	if code == 0 {
		t.Fatalf("Run(add invalid) exit code = 0, want failure")
	}
	if !strings.Contains(stderr.String(), "invalid alias name") {
		t.Fatalf("Run(add invalid) stderr = %q, want invalid alias name", stderr.String())
	}
}

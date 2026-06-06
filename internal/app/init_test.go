package app

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrintInitScriptUsesExecutablePath(t *testing.T) {
	var out bytes.Buffer

	PrintInitScript(&out, "/usr/local/bin/asm")

	got := out.String()
	wantLines := []string{
		"function asm() {",
		"local current_aliases=$('/usr/local/bin/asm' list-names)",
		"'/usr/local/bin/asm' \"$@\"",
		"source <('/usr/local/bin/asm' dump)",
	}
	for _, want := range wantLines {
		if !strings.Contains(got, want) {
			t.Fatalf("PrintInitScript() missing %q in:\n%s", want, got)
		}
	}
}

func TestPrintInitScriptShellQuotesExecutablePath(t *testing.T) {
	var out bytes.Buffer

	PrintInitScript(&out, "/Users/me/bin/my asm's bin/asm")

	got := out.String()
	want := "'/Users/me/bin/my asm'\\''s bin/asm' \"$@\""
	if !strings.Contains(got, want) {
		t.Fatalf("PrintInitScript() missing quoted executable %q in:\n%s", want, got)
	}
}

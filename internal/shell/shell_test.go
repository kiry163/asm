package shell

import (
	"strings"
	"testing"

	"github.com/kiry163/asm/internal/config"
)

func TestGenerateAliasCommandsSkipsInvalidAliasNames(t *testing.T) {
	got := GenerateAliasCommands([]config.Alias{
		{Name: "g", Command: "git"},
		{Name: "bad name", Command: "echo bad"},
		{Name: "x;touch", Command: "echo bad"},
	})

	if !strings.Contains(got, "alias g='git'\n") {
		t.Fatalf("GenerateAliasCommands() missing valid alias in:\n%s", got)
	}
	if strings.Contains(got, "bad name") || strings.Contains(got, "x;touch") {
		t.Fatalf("GenerateAliasCommands() included invalid alias in:\n%s", got)
	}
}

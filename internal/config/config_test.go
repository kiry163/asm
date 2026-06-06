package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetConfigPathUsesXDGConfigDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	path, err := GetConfigPath()
	if err != nil {
		t.Fatalf("GetConfigPath() error = %v", err)
	}

	want := filepath.Join(home, ".config", "asm.json")
	if path != want {
		t.Fatalf("GetConfigPath() = %q, want %q", path, want)
	}
}

func TestSaveAliasesCreatesConfigDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	err := SaveAliases([]Alias{{
		Name:        "g",
		Command:     "git",
		Description: "git shortcut",
	}})
	if err != nil {
		t.Fatalf("SaveAliases() error = %v", err)
	}

	if _, err := os.Stat(filepath.Join(home, ".config", "asm.json")); err != nil {
		t.Fatalf("saved config file not found: %v", err)
	}
}

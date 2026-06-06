package ui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/kiry163/asm/internal/config"
)

func TestSaveAliasRejectsInvalidName(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := testModel([]config.Alias{})
	m.inputs[0].SetValue("bad name")
	m.inputs[1].SetValue("git status")

	cmd := m.saveAlias()

	if cmd != nil {
		t.Fatalf("saveAlias() returned command for invalid alias")
	}
	if len(m.aliases) != 0 {
		t.Fatalf("aliases = %#v, want empty", m.aliases)
	}
	if !strings.Contains(m.err.Error(), "invalid alias name") {
		t.Fatalf("err = %v, want invalid alias name", m.err)
	}
	if !strings.Contains(m.err.Error(), "letters, numbers, and underscores") {
		t.Fatalf("err = %v, want alias name rule hint", m.err)
	}
	if m.focusIndex != 0 {
		t.Fatalf("focusIndex = %d, want name field focus", m.focusIndex)
	}
}

func TestSaveAliasRejectsDuplicateNameOnCreate(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := testModel([]config.Alias{{Name: "g", Command: "git"}})
	m.editName = ""
	m.inputs[0].SetValue("g")
	m.inputs[1].SetValue("git status")

	cmd := m.saveAlias()

	if cmd != nil {
		t.Fatalf("saveAlias() returned command for duplicate alias")
	}
	if len(m.aliases) != 1 || m.aliases[0].Command != "git" {
		t.Fatalf("aliases = %#v, want original alias only", m.aliases)
	}
	if !strings.Contains(m.err.Error(), "already exists") {
		t.Fatalf("err = %v, want duplicate alias error", m.err)
	}
	if m.focusIndex != 0 {
		t.Fatalf("focusIndex = %d, want name field focus", m.focusIndex)
	}
}

func TestSaveAliasFocusesMissingCommand(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := testModel([]config.Alias{})
	m.inputs[0].SetValue("g")
	m.inputs[1].SetValue("")

	m.saveAlias()

	if !strings.Contains(m.err.Error(), "command is required") {
		t.Fatalf("err = %v, want command required error", m.err)
	}
	if m.focusIndex != 1 {
		t.Fatalf("focusIndex = %d, want command field focus", m.focusIndex)
	}
}

func TestFormViewShowsErrorMessage(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := testModel([]config.Alias{})
	m.state = stateForm
	m.err = errInvalidAliasName("bad name")

	got := m.View()

	if !strings.Contains(got, "Error") {
		t.Fatalf("View() = %q, want Error label", got)
	}
	if !strings.Contains(got, "bad name") {
		t.Fatalf("View() = %q, want alias name in error", got)
	}
}

func TestSaveAliasAllowsEditingSameName(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	m := testModel([]config.Alias{{Name: "g", Command: "git"}})
	m.editName = "g"
	m.inputs[0].SetValue("g")
	m.inputs[1].SetValue("git status")

	m.saveAlias()

	if len(m.aliases) != 1 || m.aliases[0].Command != "git status" {
		t.Fatalf("aliases = %#v, want edited alias", m.aliases)
	}
	if m.err != nil {
		t.Fatalf("err = %v, want nil", m.err)
	}
	if _, err := config.LoadAliases(); err != nil {
		t.Fatalf("LoadAliases() error after save = %v", err)
	}
	if got := configPathForHome(home); got == "" {
		t.Fatalf("config path helper returned empty")
	}
}

func TestDeleteAliasByNameDoesNotDependOnListIndex(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	m := testModel([]config.Alias{
		{Name: "a", Command: "alpha"},
		{Name: "b", Command: "beta"},
	})

	m.deleteAliasByName("b")

	if len(m.aliases) != 1 || m.aliases[0].Name != "a" {
		t.Fatalf("aliases = %#v, want only alias a", m.aliases)
	}
}

func testModel(aliases []config.Alias) Model {
	items := make([]list.Item, len(aliases))
	for i, a := range aliases {
		items[i] = item{alias: a}
	}

	return Model{
		state:    stateList,
		list:     list.New(items, list.NewDefaultDelegate(), 0, 0),
		inputs:   []textinput.Model{textinput.New(), textinput.New(), textinput.New()},
		aliases:  aliases,
		editName: "",
	}
}

func configPathForHome(home string) string {
	return filepath.Join(home, ".config", "asm.json")
}

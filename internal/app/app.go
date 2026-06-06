package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/kiry163/asm/internal/config"
	"github.com/kiry163/asm/internal/shell"
	"github.com/kiry163/asm/internal/ui"
)

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "add":
			if err := RunAdd(args[1:]); err != nil {
				fmt.Fprintf(stderr, "%v\n", err)
				return 1
			}
			return 0
		case "list":
			if err := RunList(stdout); err != nil {
				fmt.Fprintf(stderr, "%v\n", err)
				return 1
			}
			return 0
		case "rm", "remove", "delete":
			if err := RunRemove(args[1:]); err != nil {
				fmt.Fprintf(stderr, "%v\n", err)
				return 1
			}
			return 0
		case "dump", "source":
			RunDump(stdout)
			return 0
		case "list-names":
			RunListNames(stdout)
			return 0
		case "init":
			exe, err := os.Executable()
			if err != nil {
				exe = "asm"
			}
			PrintInitScript(stdout, exe)
			return 0
		case "path":
			if err := PrintConfigPath(stdout); err != nil {
				fmt.Fprintf(stderr, "%v\n", err)
				return 1
			}
			return 0
		case "version", "--version", "-v":
			PrintVersion(stdout)
			return 0
		case "help", "--help", "-h":
			PrintHelp(stdout)
			return 0
		}
	}

	if err := RunTUI(); err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	return 0
}

func RunAdd(args []string) error {
	if len(args) < 2 {
		return errors.New("usage: asm add <name> <command> [description]")
	}

	alias := config.Alias{
		Name:    strings.TrimSpace(args[0]),
		Command: strings.TrimSpace(args[1]),
	}
	if len(args) > 2 {
		alias.Description = strings.TrimSpace(strings.Join(args[2:], " "))
	}

	if !config.IsValidAliasName(alias.Name) {
		return errInvalidAliasName(alias.Name)
	}
	if alias.Command == "" {
		return errors.New("command is required")
	}

	aliases, err := config.LoadAliases()
	if err != nil {
		return err
	}
	if findAliasIndex(aliases, alias.Name) != -1 {
		return fmt.Errorf("alias %q already exists", alias.Name)
	}

	aliases = append(aliases, alias)
	return config.SaveAliases(aliases)
}

func RunList(w io.Writer) error {
	aliases, err := config.LoadAliases()
	if err != nil {
		return err
	}
	for _, alias := range aliases {
		if alias.Description == "" {
			fmt.Fprintf(w, "%s\t%s\n", alias.Name, alias.Command)
			continue
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", alias.Name, alias.Command, alias.Description)
	}
	return nil
}

func RunRemove(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: asm rm <name>")
	}

	name := strings.TrimSpace(args[0])
	aliases, err := config.LoadAliases()
	if err != nil {
		return err
	}

	idx := findAliasIndex(aliases, name)
	if idx == -1 {
		return fmt.Errorf("alias %q not found", name)
	}

	aliases = append(aliases[:idx], aliases[idx+1:]...)
	return config.SaveAliases(aliases)
}

func RunDump(w io.Writer) {
	aliases, err := config.LoadAliases()
	if err != nil {
		return
	}
	fmt.Fprint(w, shell.GenerateAliasCommands(aliases))
}

func RunListNames(w io.Writer) {
	aliases, err := config.LoadAliases()
	if err != nil {
		return
	}
	fmt.Fprint(w, shell.GenerateAliasList(aliases))
}

func PrintConfigPath(w io.Writer) error {
	path, err := config.GetConfigPath()
	if err != nil {
		return err
	}
	fmt.Fprintln(w, path)
	return nil
}

func PrintVersion(w io.Writer) {
	fmt.Fprintf(w, "asm %s\n", Version)
}

func RunTUI() error {
	model, err := ui.InitialModel()
	if err != nil {
		return fmt.Errorf("error initializing: %w", err)
	}

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("error running program: %w", err)
	}
	return nil
}

func PrintInitScript(w io.Writer, exe string) {
	quotedExe := shellQuote(exe)
	fmt.Fprintln(w, "# asm shell setup")
	fmt.Fprintln(w, "function asm() {")
	fmt.Fprintln(w, "    if [ \"$1\" = \"off\" ]; then")
	fmt.Fprintln(w, "        local current_aliases=$("+quotedExe+" list-names)")
	fmt.Fprintln(w, "        if [ -n \"$current_aliases\" ]; then")
	fmt.Fprintln(w, "            for name in $current_aliases; do unalias \"$name\" 2>/dev/null; done")
	fmt.Fprintln(w, "        fi")
	fmt.Fprintln(w, "        echo \"Asm aliases disabled temporarily.\"")
	fmt.Fprintln(w, "        return")
	fmt.Fprintln(w, "    fi")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "    # 1. Get current aliases to clean up later")
	fmt.Fprintln(w, "    local old_aliases=$("+quotedExe+" list-names)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "    # 2. Run the TUI")
	fmt.Fprintln(w, "    "+quotedExe+" \"$@\"")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "    # 3. Clean up old aliases (suppress errors if not found)")
	fmt.Fprintln(w, "    if [ -n \"$old_aliases\" ]; then")
	fmt.Fprintln(w, "        for name in $old_aliases; do unalias \"$name\" 2>/dev/null; done")
	fmt.Fprintln(w, "    fi")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "    # 4. Load new aliases")
	fmt.Fprintln(w, "    source <("+quotedExe+" dump)")
	fmt.Fprintln(w, "}")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "# Initial load of aliases")
	fmt.Fprintln(w, "source <("+quotedExe+" dump)")
}

func PrintHelp(w io.Writer) {
	fmt.Fprintln(w, "asm - Alias Manager")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  asm             Launch the TUI management interface")
	fmt.Fprintln(w, "  asm add NAME COMMAND [DESCRIPTION]")
	fmt.Fprintln(w, "                  Add an alias")
	fmt.Fprintln(w, "  asm list        List aliases")
	fmt.Fprintln(w, "  asm rm NAME     Remove an alias")
	fmt.Fprintln(w, "  asm off         Temporarily disable all managed aliases")
	fmt.Fprintln(w, "  asm init        Output shell configuration script")
	fmt.Fprintln(w, "  asm path        Output config file path")
	fmt.Fprintln(w, "  asm version     Output version")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Setup:")
	fmt.Fprintln(w, "  Add the following line to your .zshrc or .bashrc:")
	fmt.Fprintln(w, "  source <(asm init)")
	fmt.Fprintln(w, "  # Or to make it faster, append the output of 'asm init' to your config file.")
}

func findAliasIndex(aliases []config.Alias, name string) int {
	for i, alias := range aliases {
		if alias.Name == name {
			return i
		}
	}
	return -1
}

func errInvalidAliasName(name string) error {
	return fmt.Errorf("invalid alias name %q: use letters, numbers, and underscores; start with a letter or underscore", name)
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

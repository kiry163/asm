package shell

import (
	"fmt"
	"strings"

	"github.com/kiry163/asm/internal/config"
)

// GenerateAliasCommands converts a list of aliases into shell commands.
// It currently supports standard POSIX alias syntax (Bash, Zsh).
func GenerateAliasCommands(aliases []config.Alias) string {
	var sb strings.Builder
	for _, a := range aliases {
		if !config.IsValidAliasName(a.Name) || a.Command == "" {
			continue
		}
		// Escape single quotes in the command to prevent shell syntax errors.
		// We wrap the command in single quotes, so existing single quotes must be closed, escaped, and re-opened.
		// e.g. echo 'hello' -> alias foo='echo '\''hello'\'''
		safeCmd := strings.ReplaceAll(a.Command, "'", "'\\''")
		sb.WriteString(fmt.Sprintf("alias %s='%s'\n", a.Name, safeCmd))
	}
	return sb.String()
}

// GenerateAliasList returns a space-separated list of alias names.
// This is useful for scripts that need to unalias existing commands before reloading.
func GenerateAliasList(aliases []config.Alias) string {
	var names []string
	for _, a := range aliases {
		if config.IsValidAliasName(a.Name) {
			names = append(names, a.Name)
		}
	}
	return strings.Join(names, " ")
}

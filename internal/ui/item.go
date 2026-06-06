package ui

import (
	"fmt"

	"github.com/kiry163/asm/internal/config"
)

// item wraps config.Alias to implement list.Item interface
type item struct {
	alias config.Alias
}

func (i item) Title() string { return i.alias.Name }
func (i item) Description() string {
	if i.alias.Description != "" {
		return fmt.Sprintf("%s (%s)", i.alias.Command, i.alias.Description)
	}
	return i.alias.Command
}
func (i item) FilterValue() string {
	return i.alias.Name + " " + i.alias.Command + " " + i.alias.Description
}

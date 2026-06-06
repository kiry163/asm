package ui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/kiry163/asm/internal/config"
)

var errorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("9")).Bold(true)

type state int

const (
	stateList state = iota
	stateForm
	stateDeleteConfirm
)

type Model struct {
	state      state
	list       list.Model
	inputs     []textinput.Model
	focusIndex int // 0:Name, 1:Command, 2:Description
	aliases    []config.Alias
	editName   string
	width      int
	height     int
	err        error
}

func InitialModel() (Model, error) {
	aliases, err := config.LoadAliases()
	if err != nil {
		return Model{}, err
	}

	// Setup List
	items := make([]list.Item, len(aliases))
	for i, a := range aliases {
		items[i] = item{alias: a}
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Alias Manager"
	l.AdditionalFullHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add alias")),
			key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete alias")),
			key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "edit alias")),
		}
	}

	// Setup Inputs
	tiName := textinput.New()
	tiName.Placeholder = "Alias Name (Required)"
	tiName.CharLimit = 32
	tiName.Width = 20

	tiCmd := textinput.New()
	tiCmd.Placeholder = "Command (Required)"
	tiCmd.CharLimit = 256
	tiCmd.Width = 50

	tiDesc := textinput.New()
	tiDesc.Placeholder = "Description (Optional)"
	tiDesc.CharLimit = 64
	tiDesc.Width = 50

	return Model{
		state:   stateList,
		list:    l,
		inputs:  []textinput.Model{tiName, tiCmd, tiDesc},
		aliases: aliases,
	}, nil
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width, msg.Height)

	case tea.KeyMsg:
		switch m.state {
		case stateList:
			switch msg.String() {
			case "q", "ctrl+c":
				return m, tea.Quit
			case "a":
				m.state = stateForm
				m.editName = ""
				m.err = nil
				m.resetInputs()
				cmds = append(cmds, m.inputs[0].Focus())
				return m, tea.Batch(cmds...)
			case "d":
				if len(m.list.Items()) > 0 {
					m.state = stateDeleteConfirm
					return m, nil
				}
			case "enter":
				if len(m.list.Items()) > 0 {
					m.state = stateForm
					itm := m.list.SelectedItem().(item)
					m.editName = itm.alias.Name
					m.err = nil
					m.setInputs(itm.alias)
					cmds = append(cmds, m.inputs[0].Focus())
					return m, tea.Batch(cmds...)
				}
			}

		case stateDeleteConfirm:
			switch msg.String() {
			case "y", "Y", "enter":
				itm := m.list.SelectedItem().(item)
				cmd = m.deleteAliasByName(itm.alias.Name)
				m.state = stateList
				return m, cmd
			case "n", "N", "esc":
				m.state = stateList
				return m, nil
			case "q", "ctrl+c":
				return m, tea.Quit
			}

		case stateForm:
			switch msg.String() {
			case "esc":
				m.state = stateList
				m.list.ResetSelected()
				return m, nil
			case "tab", "shift+tab", "enter", "up", "down":
				s := msg.String()

				if s == "enter" && m.focusIndex == len(m.inputs)-1 {
					// Save
					cmd = m.saveAlias()
					if m.err == nil {
						m.state = stateList
						return m, cmd
					}
					return m, nil
				}

				if s == "up" || s == "shift+tab" {
					m.focusIndex--
				} else {
					m.focusIndex++
				}

				if m.focusIndex > len(m.inputs)-1 {
					m.focusIndex = 0
				} else if m.focusIndex < 0 {
					m.focusIndex = len(m.inputs) - 1
				}

				cmds = make([]tea.Cmd, len(m.inputs))
				for i := 0; i <= len(m.inputs)-1; i++ {
					if i == m.focusIndex {
						cmds[i] = m.inputs[i].Focus()
						continue
					}
					m.inputs[i].Blur()
				}
				return m, tea.Batch(cmds...)
			}
		}
	}

	// Update components based on state
	if m.state == stateList {
		m.list, cmd = m.list.Update(msg)
		cmds = append(cmds, cmd)
	} else {
		for i := range m.inputs {
			m.inputs[i], cmd = m.inputs[i].Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if m.state == stateList {
		return m.list.View()
	}

	if m.state == stateDeleteConfirm {
		var aliasName string
		if len(m.list.Items()) > 0 {
			aliasName = m.list.SelectedItem().(item).alias.Name
		}
		return fmt.Sprintf(
			"\n\n  Are you sure you want to delete alias '%s'?\n\n  (y/n)\n\n",
			aliasName,
		)
	}

	return fmt.Sprintf(
		"\n  %s\n\n  %s\n\n  %s\n\n  %s\n\n  %s%s\n\n",
		"Create/Edit Alias",
		m.inputs[0].View(),
		m.inputs[1].View(),
		m.inputs[2].View(),
		"(esc to cancel, enter on last field to save)",
		m.errorView(),
	)
}

// Helpers

func (m *Model) resetInputs() {
	m.inputs[0].SetValue("")
	m.inputs[1].SetValue("")
	m.inputs[2].SetValue("")
	m.focusIndex = 0
}

func (m *Model) setInputs(a config.Alias) {
	m.inputs[0].SetValue(a.Name)
	m.inputs[1].SetValue(a.Command)
	m.inputs[2].SetValue(a.Description)
	m.focusIndex = 0
}

func (m *Model) saveAlias() tea.Cmd {
	m.err = nil
	newAlias := config.Alias{
		Name:        strings.TrimSpace(m.inputs[0].Value()),
		Command:     strings.TrimSpace(m.inputs[1].Value()),
		Description: strings.TrimSpace(m.inputs[2].Value()),
	}

	if newAlias.Name == "" || newAlias.Command == "" {
		if newAlias.Name == "" {
			m.setFieldError(0, errors.New("alias name is required"))
			return nil
		}
		m.setFieldError(1, errors.New("command is required"))
		return nil
	}

	if !config.IsValidAliasName(newAlias.Name) {
		m.setFieldError(0, errInvalidAliasName(newAlias.Name))
		return nil
	}

	if m.aliasNameExists(newAlias.Name, m.editName) {
		m.setFieldError(0, fmt.Errorf("alias %q already exists", newAlias.Name))
		return nil
	}

	if m.editName == "" {
		m.aliases = append(m.aliases, newAlias)
	} else {
		idx := m.findAliasIndex(m.editName)
		if idx == -1 {
			m.err = fmt.Errorf("alias %q not found", m.editName)
			return nil
		}
		m.aliases[idx] = newAlias
		m.editName = newAlias.Name
	}

	if err := config.SaveAliases(m.aliases); err != nil {
		m.err = err
		return nil
	}
	return m.refreshList()
}

func (m *Model) deleteAliasByName(name string) tea.Cmd {
	m.err = nil
	index := m.findAliasIndex(name)
	if index == -1 {
		m.err = fmt.Errorf("alias %q not found", name)
		return nil
	}

	m.aliases = append(m.aliases[:index], m.aliases[index+1:]...)
	if err := config.SaveAliases(m.aliases); err != nil {
		m.err = err
		return nil
	}
	return m.refreshList()
}

func (m *Model) refreshList() tea.Cmd {
	items := make([]list.Item, len(m.aliases))
	for i, a := range m.aliases {
		items[i] = item{alias: a}
	}
	return m.list.SetItems(items)
}

func (m Model) findAliasIndex(name string) int {
	for i, alias := range m.aliases {
		if alias.Name == name {
			return i
		}
	}
	return -1
}

func (m Model) aliasNameExists(name, exceptName string) bool {
	for _, alias := range m.aliases {
		if alias.Name == name && alias.Name != exceptName {
			return true
		}
	}
	return false
}

func (m *Model) setFieldError(index int, err error) {
	m.err = err
	m.focusIndex = index
	for i := range m.inputs {
		if i == index {
			m.inputs[i].Focus()
			continue
		}
		m.inputs[i].Blur()
	}
}

func errInvalidAliasName(name string) error {
	return fmt.Errorf("invalid alias name %q: use letters, numbers, and underscores; start with a letter or underscore", name)
}

func (m Model) errorView() string {
	if m.err == nil {
		return ""
	}
	return "\n\n  " + errorStyle.Render("Error: "+m.err.Error())
}

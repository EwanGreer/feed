package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type CommandMode struct {
	active bool
	input  textinput.Model
}

func NewCommandMode() CommandMode {
	ti := textinput.New()
	ti.Prompt = ":"
	ti.CharLimit = 256
	return CommandMode{input: ti}
}

func (c *CommandMode) Activate() {
	c.active = true
	c.input.SetValue("")
	c.input.Focus()
}

func (c *CommandMode) Deactivate() {
	c.active = false
	c.input.Blur()
}

func (c CommandMode) Active() bool {
	return c.active
}

func (c CommandMode) Update(msg tea.Msg) (CommandMode, tea.Cmd) {
	if !c.active {
		return c, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEsc:
			c.Deactivate()
			return c, nil
		case tea.KeyEnter:
			raw := strings.TrimSpace(c.input.Value())
			c.Deactivate()
			if raw == "" {
				return c, nil
			}
			parts := strings.Fields(raw)
			name := parts[0]
			var args []string
			if len(parts) > 1 {
				args = parts[1:]
			}
			return c, func() tea.Msg {
				return PluginCommandMsg{Name: name, Args: args}
			}
		}
	}

	var cmd tea.Cmd
	c.input, cmd = c.input.Update(msg)
	return c, cmd
}

func (c CommandMode) View() string {
	if !c.active {
		return ""
	}
	return c.input.View()
}

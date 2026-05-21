package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type clearStatusMsg struct{}

type StatusBar struct {
	text  string
	width int
}

func NewStatusBar() StatusBar {
	return StatusBar{}
}

func (s StatusBar) Update(msg tea.Msg) (StatusBar, tea.Cmd) {
	switch msg := msg.(type) {
	case StatusMsg:
		s.text = msg.Text
		return s, tea.Tick(5*time.Second, func(time.Time) tea.Msg {
			return clearStatusMsg{}
		})
	case clearStatusMsg:
		s.text = ""
	}
	return s, nil
}

func (s StatusBar) View() string {
	if s.text == "" {
		return ""
	}
	return StyleStatusBar.Width(s.width).Render(s.text)
}

func (s *StatusBar) SetWidth(w int) {
	s.width = w
}

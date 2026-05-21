package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type HelpOverlay struct {
	visible bool
	width   int
	height  int
}

func NewHelpOverlay() HelpOverlay {
	return HelpOverlay{}
}

func (h *HelpOverlay) Toggle() {
	h.visible = !h.visible
}

func (h *HelpOverlay) Hide() {
	h.visible = false
}

func (h *HelpOverlay) SetSize(w, he int) {
	h.width = w
	h.height = he
}

func (h HelpOverlay) Visible() bool {
	return h.visible
}

func (h HelpOverlay) View() string {
	if !h.visible {
		return ""
	}

	style := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("99")).
		Padding(1, 2).
		Width(50)

	content := strings.Join([]string{
		StyleTitle.Render("Keybindings") + "\n",
		"  " + StyleHighlight.Render("Navigation"),
		"  j/k, ↑/↓    Move up/down",
		"  Enter        Open selected",
		"  Esc          Go back",
		"  q            Quit",
		"",
		"  " + StyleHighlight.Render("Feeds"),
		"  r            Refresh feed",
		"  R            Refresh all",
		"  a            Add feed",
		"  d            Delete feed",
		"  /            Filter feeds",
		"",
		"  " + StyleHighlight.Render("Entries"),
		"  m            Toggle read/unread",
		"  M            Mark all read",
		"  /            Search entries",
		"",
		"  " + StyleHighlight.Render("Reader"),
		"  j/k          Scroll",
		"  n/p          Next/previous entry",
		"  o            Open in browser",
		"",
		"  " + StyleHighlight.Render("Global"),
		"  ?            Toggle this help",
		"  :            Command mode",
		"",
		"  " + StyleSubtle.Render("Press ? or Esc to close"),
	}, "\n")

	return lipgloss.Place(h.width, h.height,
		lipgloss.Center, lipgloss.Center,
		style.Render(content),
	)
}

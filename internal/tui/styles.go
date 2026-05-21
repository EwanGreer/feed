package tui

import "github.com/charmbracelet/lipgloss"

var (
	StyleTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("99"))

	StyleSubtle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	StyleHighlight = lipgloss.NewStyle().
			Foreground(lipgloss.Color("39"))

	StyleUnread = lipgloss.NewStyle().
			Foreground(lipgloss.Color("208"))

	StyleSelected = lipgloss.NewStyle().
			Background(lipgloss.Color("237")).
			Foreground(lipgloss.Color("117"))

	StyleStatusBar = lipgloss.NewStyle().
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("252")).
			Padding(0, 1)

	StyleError = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196"))

	StyleDivider = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))
)

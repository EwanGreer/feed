package tui

import "github.com/charmbracelet/bubbles/key"

type KeyMap struct {
	Up          key.Binding
	Down        key.Binding
	Enter       key.Binding
	Back        key.Binding
	Quit        key.Binding
	Refresh     key.Binding
	RefreshAll  key.Binding
	Add         key.Binding
	Delete      key.Binding
	Filter      key.Binding
	Search      key.Binding
	MarkRead    key.Binding
	MarkAllRead key.Binding
	OpenBrowser key.Binding
	NextEntry   key.Binding
	PrevEntry   key.Binding
	Help        key.Binding
	Command     key.Binding
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up:          key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("k/↑", "up")),
		Down:        key.NewBinding(key.WithKeys("j", "down"), key.WithHelp("j/↓", "down")),
		Enter:       key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open")),
		Back:        key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		Quit:        key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
		Refresh:     key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		RefreshAll:  key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "refresh all")),
		Add:         key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add feed")),
		Delete:      key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
		Filter:      key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
		Search:      key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
		MarkRead:    key.NewBinding(key.WithKeys("m"), key.WithHelp("m", "toggle read")),
		MarkAllRead: key.NewBinding(key.WithKeys("M"), key.WithHelp("M", "mark all read")),
		OpenBrowser: key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "open in browser")),
		NextEntry:   key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "next")),
		PrevEntry:   key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "previous")),
		Help:        key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Command:     key.NewBinding(key.WithKeys(":"), key.WithHelp(":", "command")),
	}
}

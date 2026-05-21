package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/EwanGreer/feed/internal/render"
	"github.com/EwanGreer/feed/internal/store"
)

type entryListState int

const (
	entryListNormal entryListState = iota
	entryListSearch
)

type EntryList struct {
	feedID     int64
	feedTitle  string
	entries    []store.Entry
	cursor     int
	state      entryListState
	input      textinput.Model
	searchText string
	filtered   []int
	width      int
	height     int
	keys       KeyMap
}

func NewEntryList(keys KeyMap) EntryList {
	ti := textinput.New()
	ti.CharLimit = 256
	ti.Placeholder = "search entries..."
	return EntryList{
		keys:  keys,
		input: ti,
	}
}

func (m *EntryList) SetSize(w, h int) {
	m.width = w
	m.height = h
}

func (m *EntryList) SetFeed(feedID int64, feedTitle string) {
	m.feedID = feedID
	m.feedTitle = feedTitle
	m.cursor = 0
	m.searchText = ""
	m.filtered = nil
}

func (m *EntryList) SetEntries(entries []store.Entry) {
	m.entries = entries
	m.applySearch()
}

func (m EntryList) SelectedEntry() *store.Entry {
	visible := m.visibleEntries()
	if m.cursor >= 0 && m.cursor < len(visible) {
		return &visible[m.cursor]
	}
	return nil
}

func (m EntryList) AllEntries() []store.Entry {
	return m.entries
}

func (m EntryList) visibleEntries() []store.Entry {
	if m.searchText == "" {
		return m.entries
	}
	var result []store.Entry
	for _, idx := range m.filtered {
		result = append(result, m.entries[idx])
	}
	return result
}

func (m EntryList) Update(msg tea.Msg) (EntryList, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m EntryList) handleKey(msg tea.KeyMsg) (EntryList, tea.Cmd) {
	if m.state == entryListSearch {
		return m.handleSearchKey(msg)
	}
	return m.handleNormalKey(msg)
}

func (m EntryList) handleNormalKey(msg tea.KeyMsg) (EntryList, tea.Cmd) {
	visible := m.visibleEntries()
	switch {
	case key.Matches(msg, m.keys.Down):
		if m.cursor < len(visible)-1 {
			m.cursor++
		}
	case key.Matches(msg, m.keys.Up):
		if m.cursor > 0 {
			m.cursor--
		}
	case key.Matches(msg, m.keys.Enter):
		if e := m.SelectedEntry(); e != nil {
			return m, func() tea.Msg { return openEntryMsg{Entry: *e} }
		}
	case key.Matches(msg, m.keys.Back):
		return m, func() tea.Msg { return backToFeedsMsg{} }
	case key.Matches(msg, m.keys.Search):
		m.state = entryListSearch
		m.input.SetValue("")
		m.input.Focus()
	case key.Matches(msg, m.keys.MarkRead):
		if e := m.SelectedEntry(); e != nil {
			return m, func() tea.Msg { return toggleReadMsg{EntryID: e.ID, CurrentlyRead: e.Read} }
		}
	case key.Matches(msg, m.keys.MarkAllRead):
		return m, func() tea.Msg { return markAllReadMsg{FeedID: m.feedID} }
	}
	return m, nil
}

func (m EntryList) handleSearchKey(msg tea.KeyMsg) (EntryList, tea.Cmd) {
	if msg.Type == tea.KeyEsc {
		m.state = entryListNormal
		m.searchText = ""
		m.input.Blur()
		m.applySearch()
		return m, nil
	}
	if msg.Type == tea.KeyEnter {
		m.state = entryListNormal
		m.input.Blur()
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	m.searchText = m.input.Value()
	m.applySearch()
	m.cursor = 0
	return m, cmd
}

func (m *EntryList) applySearch() {
	m.filtered = nil
	if m.searchText == "" {
		return
	}
	lower := strings.ToLower(m.searchText)
	for i, e := range m.entries {
		if strings.Contains(strings.ToLower(e.Title), lower) ||
			strings.Contains(strings.ToLower(e.Author), lower) {
			m.filtered = append(m.filtered, i)
		}
	}
}

func (m EntryList) View() string {
	var b strings.Builder

	title := StyleTitle.Render(m.feedTitle)
	visible := m.visibleEntries()
	unread := 0
	for _, e := range m.entries {
		if !e.Read {
			unread++
		}
	}
	subtitle := StyleSubtle.Render(fmt.Sprintf(" — %d unread", unread))
	b.WriteString(title + subtitle + "\n\n")

	if len(visible) == 0 {
		b.WriteString(StyleSubtle.Render("  No entries.\n"))
	}

	listHeight := m.height - 4
	if m.state == entryListSearch {
		listHeight -= 2
	}

	for i, e := range visible {
		if i >= listHeight {
			break
		}
		cursor := "  "
		style := lipgloss.NewStyle()
		if i == m.cursor {
			cursor = " "
			style = StyleSelected.Width(m.width - 1)
		}

		indicator := " "
		if !e.Read {
			indicator = "●"
		}

		timeStr := StyleSubtle.Render("—")
		if e.PublishedAt != nil {
			timeStr = StyleSubtle.Render(render.RelativeTime(*e.PublishedAt))
		}

		titleWidth := m.width - 12
		name := e.Title
		if len(name) > titleWidth {
			name = name[:titleWidth-1] + "…"
		}
		line := fmt.Sprintf("%s%s %-*s %s", cursor, indicator, titleWidth, name, timeStr)
		b.WriteString(style.Render(line) + "\n")
	}

	if m.state == entryListSearch {
		b.WriteString("\n" + m.input.View() + "\n")
	}

	b.WriteString("\n")
	b.WriteString(StyleSubtle.Render("j/k: move  Enter: read  Esc: back  m: mark read  M: mark all  /: search"))

	return b.String()
}

type openEntryMsg struct{ Entry store.Entry }
type backToFeedsMsg struct{}
type toggleReadMsg struct {
	EntryID       int64
	CurrentlyRead bool
}
type markAllReadMsg struct{ FeedID int64 }

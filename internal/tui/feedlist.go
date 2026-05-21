package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/EwanGreer/feed/internal/store"
)

type feedListState int

const (
	feedListNormal feedListState = iota
	feedListFilter
	feedListAdding
	feedListConfirmDelete
)

type FeedList struct {
	feeds        []store.Feed
	unreadCounts map[int64]int
	cursor       int
	state        feedListState
	input        textinput.Model
	filterText   string
	filtered     []int
	width        int
	height       int
	keys         KeyMap
	fetchingIDs  map[int64]bool
}

func NewFeedList(keys KeyMap) FeedList {
	ti := textinput.New()
	ti.CharLimit = 512
	return FeedList{
		keys:         keys,
		input:        ti,
		unreadCounts: make(map[int64]int),
		fetchingIDs:  make(map[int64]bool),
	}
}

func (m *FeedList) SetSize(w, h int) {
	m.width = w
	m.height = h
}

func (m *FeedList) SetFeeds(feeds []store.Feed) {
	m.feeds = feeds
	m.applyFilter()
}

func (m *FeedList) SetUnreadCounts(counts map[int64]int) {
	m.unreadCounts = counts
}

func (m FeedList) SelectedFeed() *store.Feed {
	visible := m.visibleFeeds()
	if m.cursor >= 0 && m.cursor < len(visible) {
		return &visible[m.cursor]
	}
	return nil
}

func (m FeedList) visibleFeeds() []store.Feed {
	if m.filterText == "" {
		return m.feeds
	}
	var result []store.Feed
	for _, idx := range m.filtered {
		result = append(result, m.feeds[idx])
	}
	return result
}

func (m FeedList) Update(msg tea.Msg) (FeedList, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)
	case FetchStartedMsg:
		m.fetchingIDs[msg.FeedID] = true
	case FetchCompletedMsg:
		delete(m.fetchingIDs, msg.FeedID)
	case FetchErrorMsg:
		delete(m.fetchingIDs, msg.FeedID)
	}
	return m, nil
}

func (m FeedList) handleKey(msg tea.KeyMsg) (FeedList, tea.Cmd) {
	switch m.state {
	case feedListFilter:
		return m.handleFilterKey(msg)
	case feedListAdding:
		return m.handleAddingKey(msg)
	case feedListConfirmDelete:
		return m.handleConfirmDeleteKey(msg)
	default:
		return m.handleNormalKey(msg)
	}
}

func (m FeedList) handleNormalKey(msg tea.KeyMsg) (FeedList, tea.Cmd) {
	visible := m.visibleFeeds()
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
		if f := m.SelectedFeed(); f != nil {
			return m, func() tea.Msg { return openFeedMsg{FeedID: f.ID} }
		}
	case key.Matches(msg, m.keys.Filter):
		m.state = feedListFilter
		m.input.SetValue("")
		m.input.Placeholder = "filter feeds..."
		m.input.Focus()
	case key.Matches(msg, m.keys.Add):
		m.state = feedListAdding
		m.input.SetValue("")
		m.input.Placeholder = "feed URL..."
		m.input.Focus()
	case key.Matches(msg, m.keys.Delete):
		if m.SelectedFeed() != nil {
			m.state = feedListConfirmDelete
		}
	case key.Matches(msg, m.keys.Refresh):
		if f := m.SelectedFeed(); f != nil {
			return m, func() tea.Msg { return refreshFeedMsg{FeedID: f.ID} }
		}
	case key.Matches(msg, m.keys.RefreshAll):
		return m, func() tea.Msg { return refreshAllMsg{} }
	case key.Matches(msg, m.keys.Quit):
		return m, tea.Quit
	}
	return m, nil
}

func (m FeedList) handleFilterKey(msg tea.KeyMsg) (FeedList, tea.Cmd) {
	if msg.Type == tea.KeyEsc {
		m.state = feedListNormal
		m.filterText = ""
		m.input.Blur()
		m.applyFilter()
		return m, nil
	}
	if msg.Type == tea.KeyEnter {
		m.state = feedListNormal
		m.input.Blur()
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	m.filterText = m.input.Value()
	m.applyFilter()
	m.cursor = 0
	return m, cmd
}

func (m FeedList) handleAddingKey(msg tea.KeyMsg) (FeedList, tea.Cmd) {
	if msg.Type == tea.KeyEsc {
		m.state = feedListNormal
		m.input.Blur()
		return m, nil
	}
	if msg.Type == tea.KeyEnter {
		url := strings.TrimSpace(m.input.Value())
		m.state = feedListNormal
		m.input.Blur()
		if url != "" {
			return m, func() tea.Msg { return addFeedMsg{URL: url} }
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m FeedList) handleConfirmDeleteKey(msg tea.KeyMsg) (FeedList, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		if f := m.SelectedFeed(); f != nil {
			m.state = feedListNormal
			return m, func() tea.Msg { return deleteFeedMsg{FeedID: f.ID} }
		}
	}
	m.state = feedListNormal
	return m, nil
}

func (m *FeedList) applyFilter() {
	m.filtered = nil
	if m.filterText == "" {
		return
	}
	lower := strings.ToLower(m.filterText)
	for i, f := range m.feeds {
		if strings.Contains(strings.ToLower(f.Title), lower) ||
			strings.Contains(strings.ToLower(f.URL), lower) {
			m.filtered = append(m.filtered, i)
		}
	}
}

func (m FeedList) View() string {
	var b strings.Builder

	title := StyleTitle.Render("feed")
	visible := m.visibleFeeds()
	subtitle := StyleSubtle.Render(fmt.Sprintf(" — %d feeds", len(m.feeds)))
	b.WriteString(title + subtitle + "\n\n")

	if len(visible) == 0 {
		b.WriteString(StyleSubtle.Render("  No feeds yet. Press 'a' to add one.\n"))
	}

	listHeight := m.height - 4
	if m.state == feedListFilter || m.state == feedListAdding {
		listHeight -= 2
	}
	if m.state == feedListConfirmDelete {
		listHeight -= 1
	}

	for i, f := range visible {
		if i >= listHeight {
			break
		}
		unread := m.unreadCounts[f.ID]
		cursor := "  "
		style := lipgloss.NewStyle()
		if i == m.cursor {
			cursor = " "
			style = StyleSelected.Width(m.width - 1)
		}

		indicator := " "
		if unread > 0 {
			indicator = "●"
		}
		if m.fetchingIDs[f.ID] {
			indicator = "⟳"
		}

		unreadStr := StyleSubtle.Render("—")
		if unread > 0 {
			unreadStr = StyleUnread.Render(fmt.Sprintf("%d new", unread))
		}

		titleWidth := m.width - 12
		name := f.Title
		if len(name) > titleWidth {
			name = name[:titleWidth-1] + "…"
		}
		line := fmt.Sprintf("%s%s %-*s %s", cursor, indicator, titleWidth, name, unreadStr)
		b.WriteString(style.Render(line) + "\n")
	}

	if m.state == feedListFilter || m.state == feedListAdding {
		b.WriteString("\n" + m.input.View() + "\n")
	}

	if m.state == feedListConfirmDelete {
		if f := m.SelectedFeed(); f != nil {
			b.WriteString("\n" + StyleError.Render(fmt.Sprintf("Delete '%s'? (y/N)", f.Title)))
		}
	}

	b.WriteString("\n")
	b.WriteString(StyleSubtle.Render("j/k: move  Enter: open  r: refresh  a: add  d: delete  /: filter  q: quit"))

	return b.String()
}

type openFeedMsg struct{ FeedID int64 }
type refreshFeedMsg struct{ FeedID int64 }
type refreshAllMsg struct{}
type addFeedMsg struct{ URL string }
type deleteFeedMsg struct{ FeedID int64 }

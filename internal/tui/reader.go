package tui

import (
	"os/exec"
	"runtime"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/EwanGreer/feed/internal/debug"
	"github.com/EwanGreer/feed/internal/render"
	"github.com/EwanGreer/feed/internal/store"
)

type Reader struct {
	entry          store.Entry
	feedTitle      string
	viewport       viewport.Model
	width          int
	height         int
	keys           KeyMap
	maxWidth       int
	openBrowserCmd string
	ready          bool
	loading        bool
	renderGen      uint64
}

func NewReader(keys KeyMap, maxWidth int, openBrowserCmd string) Reader {
	return Reader{
		keys:           keys,
		maxWidth:       maxWidth,
		openBrowserCmd: openBrowserCmd,
	}
}

func (m *Reader) SetSize(w, h int) {
	m.width = w
	m.height = h
	if m.ready {
		m.viewport.Width = w
		m.viewport.Height = h - 2
	}
}

func (m *Reader) SetEntry(entry store.Entry, feedTitle string) tea.Cmd {
	m.entry = entry
	m.feedTitle = feedTitle
	m.loading = true
	m.renderGen++

	if !m.ready {
		m.viewport = viewport.New(m.width, m.height-2)
		m.ready = true
	}

	maxWidth := m.maxWidth
	width := m.width
	gen := m.renderGen
	debug.Log("SetEntry: gen=%d entryID=%d title=%q", gen, entry.ID, entry.Title)
	return func() tea.Msg {
		start := time.Now()
		debug.Log("render goroutine started: gen=%d entryID=%d", gen, entry.ID)
		contentWidth := maxWidth
		if width < contentWidth {
			contentWidth = width
		}
		header := render.ArticleHeader(entry.Title, feedTitle, entry.URL, entry.PublishedAt)
		body := render.ArticleContent(entry.Content, entry.Summary, contentWidth)
		debug.Log("render goroutine done: gen=%d entryID=%d elapsed=%v output=%d bytes", gen, entry.ID, time.Since(start), len(header)+1+len(body))
		return ContentRenderedMsg{
			Gen:     gen,
			EntryID: entry.ID,
			Content: header + "\n" + body,
		}
	}
}

func (m *Reader) CancelRender() {
	m.renderGen++
	m.loading = false
}

func (m *Reader) ApplyContent(content string) {
	m.loading = false
	m.viewport.SetContent(content)
	m.viewport.GotoTop()
}

func (m Reader) Update(msg tea.Msg) (Reader, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m Reader) handleKey(msg tea.KeyMsg) (Reader, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Back):
		return m, func() tea.Msg { return backToEntriesMsg{} }
	case key.Matches(msg, m.keys.NextEntry):
		return m, func() tea.Msg { return nextEntryMsg{} }
	case key.Matches(msg, m.keys.PrevEntry):
		return m, func() tea.Msg { return prevEntryMsg{} }
	case key.Matches(msg, m.keys.OpenBrowser):
		if m.entry.URL != "" {
			return m, m.openInBrowser(m.entry.URL)
		}
	}
	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m Reader) openInBrowser(url string) tea.Cmd {
	return func() tea.Msg {
		cmd := m.openBrowserCmd
		if cmd == "" {
			switch runtime.GOOS {
			case "darwin":
				cmd = "open"
			case "windows":
				cmd = "start"
			default:
				cmd = "xdg-open"
			}
		}
		_ = exec.Command(cmd, url).Start()
		return StatusMsg{Text: "Opened in browser"}
	}
}

func (m Reader) View() string {
	if !m.ready {
		return ""
	}
	if m.loading {
		return StyleSubtle.Render("  Loading article...")
	}
	return m.viewport.View() + "\n" +
		StyleSubtle.Render("j/k: scroll  n/p: next/prev  o: browser  Esc: back  ?: help")
}

type backToEntriesMsg struct{}
type nextEntryMsg struct{}
type prevEntryMsg struct{}

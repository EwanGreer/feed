package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/EwanGreer/feed/internal/config"
	"github.com/EwanGreer/feed/internal/debug"
	"github.com/EwanGreer/feed/internal/fetcher"
	"github.com/EwanGreer/feed/internal/store"
)

type view int

const (
	viewFeedList view = iota
	viewEntryList
	viewReader
)

type App struct {
	cfg       *config.Config
	store     store.Store
	fetcher   *fetcher.Fetcher
	scheduler *fetcher.Scheduler

	activeView view
	feedList   FeedList
	entryList  EntryList
	reader     Reader
	statusBar  StatusBar
	help       HelpOverlay
	command    CommandMode
	keys       KeyMap

	width  int
	height int

	onPluginCommand func(name string, args []string)
}

type AppDeps struct {
	Config          *config.Config
	Store           store.Store
	Fetcher         *fetcher.Fetcher
	OnPluginCommand func(name string, args []string)
}

func NewApp(deps AppDeps) *App {
	keys := DefaultKeyMap()
	return &App{
		cfg:             deps.Config,
		store:           deps.Store,
		fetcher:         deps.Fetcher,
		activeView:      viewFeedList,
		feedList:        NewFeedList(keys),
		entryList:       NewEntryList(keys),
		reader:          NewReader(keys, deps.Config.ReaderMaxWidth, deps.Config.OpenBrowserCmd),
		statusBar:       NewStatusBar(),
		help:            NewHelpOverlay(),
		command:         NewCommandMode(),
		keys:            keys,
		onPluginCommand: deps.OnPluginCommand,
	}
}

func (a *App) Init() tea.Cmd {
	return a.loadFeeds()
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	debug.Log("Update: %T", msg)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.feedList.SetSize(msg.Width, msg.Height-1)
		a.entryList.SetSize(msg.Width, msg.Height-1)
		a.reader.SetSize(msg.Width, msg.Height-1)
		a.help.SetSize(msg.Width, msg.Height)
		a.statusBar.SetWidth(msg.Width)
		return a, nil

	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			return a, tea.Quit
		}
		if a.help.Visible() {
			if msg.String() == "?" || msg.Type == tea.KeyEsc {
				a.help.Hide()
			}
			return a, nil
		}
		if a.command.Active() {
			var cmd tea.Cmd
			a.command, cmd = a.command.Update(msg)
			return a, cmd
		}
		if key.Matches(msg, a.keys.Quit) {
			return a, tea.Quit
		}
		if key.Matches(msg, a.keys.Help) {
			a.help.Toggle()
			return a, nil
		}
		if key.Matches(msg, a.keys.Command) {
			a.command.Activate()
			return a, nil
		}
	}

	var cmd tea.Cmd

	a.statusBar, cmd = a.statusBar.Update(msg)
	var cmds []tea.Cmd
	if cmd != nil {
		cmds = append(cmds, cmd)
	}

	switch msg := msg.(type) {
	case FeedsLoadedMsg:
		a.feedList.SetFeeds(msg.Feeds)
		cmds = append(cmds, a.loadUnreadCounts())

	case UnreadCountsMsg:
		a.feedList.SetUnreadCounts(msg.Counts)

	case EntriesLoadedMsg:
		a.entryList.SetEntries(msg.Entries)

	case FetchCompletedMsg:
		a.feedList.Update(msg)
		cmds = append(cmds, a.loadFeeds())
		cmds = append(cmds, func() tea.Msg {
			return StatusMsg{Text: "Feed updated"}
		})

	case FetchErrorMsg:
		a.feedList.Update(msg)
		cmds = append(cmds, func() tea.Msg {
			return StatusMsg{Text: "Fetch error: " + msg.Err.Error()}
		})

	case FeedAddedMsg:
		cmds = append(cmds, a.loadFeeds())
		cmds = append(cmds, func() tea.Msg {
			return StatusMsg{Text: "Added: " + msg.Feed.Title}
		})

	case FeedDeletedMsg:
		cmds = append(cmds, a.loadFeeds())
		cmds = append(cmds, func() tea.Msg {
			return StatusMsg{Text: "Feed deleted"}
		})

	case PluginCommandMsg:
		if a.onPluginCommand != nil {
			a.onPluginCommand(msg.Name, msg.Args)
		}

	case openFeedMsg:
		a.activeView = viewEntryList
		feed, _ := a.store.GetFeed(msg.FeedID)
		if feed != nil {
			a.entryList.SetFeed(feed.ID, feed.Title)
		}
		cmds = append(cmds, a.loadEntries(msg.FeedID))

	case backToFeedsMsg:
		a.activeView = viewFeedList
		cmds = append(cmds, a.loadFeeds())

	case openEntryMsg:
		a.activeView = viewReader
		debug.Log("openEntry: id=%d title=%q content=%d bytes", msg.Entry.ID, msg.Entry.Title, len(msg.Entry.Content))
		cmds = append(cmds, a.reader.SetEntry(msg.Entry, a.entryList.feedTitle))
		cmds = append(cmds, a.markRead(msg.Entry.ID))

	case backToEntriesMsg:
		a.activeView = viewEntryList
		a.reader.CancelRender()
		cmds = append(cmds, a.loadEntries(a.entryList.feedID))

	case nextEntryMsg:
		entries := a.entryList.AllEntries()
		for i, e := range entries {
			if e.ID == a.reader.entry.ID && i < len(entries)-1 {
				next := entries[i+1]
				cmds = append(cmds, a.reader.SetEntry(next, a.entryList.feedTitle))
				cmds = append(cmds, a.markRead(next.ID))
				break
			}
		}

	case prevEntryMsg:
		entries := a.entryList.AllEntries()
		for i, e := range entries {
			if e.ID == a.reader.entry.ID && i > 0 {
				prev := entries[i-1]
				cmds = append(cmds, a.reader.SetEntry(prev, a.entryList.feedTitle))
				cmds = append(cmds, a.markRead(prev.ID))
				break
			}
		}

	case ContentRenderedMsg:
		debug.Log("ContentRendered: gen=%d (current=%d) entryID=%d content=%d bytes", msg.Gen, a.reader.renderGen, msg.EntryID, len(msg.Content))
		if msg.Gen == a.reader.renderGen {
			a.reader.ApplyContent(msg.Content)
			debug.Log("ContentRendered: applied to viewport")
		} else {
			debug.Log("ContentRendered: STALE, discarded")
		}

	case refreshFeedMsg:
		cmds = append(cmds, a.fetchFeed(msg.FeedID))

	case refreshAllMsg:
		feeds, _ := a.store.ListFeeds()
		for _, f := range feeds {
			cmds = append(cmds, a.fetchFeed(f.ID))
		}

	case addFeedMsg:
		cmds = append(cmds, a.addFeed(msg.URL))

	case deleteFeedMsg:
		cmds = append(cmds, a.deleteFeed(msg.FeedID))

	case toggleReadMsg:
		if msg.CurrentlyRead {
			cmds = append(cmds, a.markUnread(msg.EntryID))
		} else {
			cmds = append(cmds, a.markRead(msg.EntryID))
		}
		cmds = append(cmds, a.loadEntries(a.entryList.feedID))

	case markAllReadMsg:
		_ = a.store.MarkAllRead(msg.FeedID)
		cmds = append(cmds, a.loadEntries(msg.FeedID))
		cmds = append(cmds, a.loadUnreadCounts())

	default:
		switch a.activeView {
		case viewFeedList:
			var c tea.Cmd
			a.feedList, c = a.feedList.Update(msg)
			if c != nil {
				cmds = append(cmds, c)
			}
		case viewEntryList:
			var c tea.Cmd
			a.entryList, c = a.entryList.Update(msg)
			if c != nil {
				cmds = append(cmds, c)
			}
		case viewReader:
			var c tea.Cmd
			a.reader, c = a.reader.Update(msg)
			if c != nil {
				cmds = append(cmds, c)
			}
		}
	}

	return a, tea.Batch(cmds...)
}

func (a *App) View() string {
	if a.help.Visible() {
		return a.help.View()
	}

	var content string
	switch a.activeView {
	case viewFeedList:
		content = a.feedList.View()
	case viewEntryList:
		content = a.entryList.View()
	case viewReader:
		content = a.reader.View()
	}

	if a.command.Active() {
		content += "\n" + a.command.View()
	}

	if status := a.statusBar.View(); status != "" {
		content += "\n" + status
	}

	return content
}

func (a *App) loadFeeds() tea.Cmd {
	return func() tea.Msg {
		feeds, err := a.store.ListFeeds()
		if err != nil {
			return StatusMsg{Text: "Error loading feeds: " + err.Error()}
		}
		return FeedsLoadedMsg{Feeds: feeds}
	}
}

func (a *App) loadEntries(feedID int64) tea.Cmd {
	return func() tea.Msg {
		entries, err := a.store.ListEntries(feedID)
		if err != nil {
			return StatusMsg{Text: "Error loading entries: " + err.Error()}
		}
		return EntriesLoadedMsg{Entries: entries}
	}
}

func (a *App) loadUnreadCounts() tea.Cmd {
	return func() tea.Msg {
		feeds, _ := a.store.ListFeeds()
		counts := make(map[int64]int)
		for _, f := range feeds {
			count, _ := a.store.UnreadCount(f.ID)
			counts[f.ID] = count
		}
		return UnreadCountsMsg{Counts: counts}
	}
}

func (a *App) fetchFeed(feedID int64) tea.Cmd {
	return func() tea.Msg {
		feed, err := a.store.GetFeed(feedID)
		if err != nil {
			return FetchErrorMsg{FeedID: feedID, Err: err}
		}
		result, err := a.fetcher.Fetch(feed.URL, feed.ETag, feed.LastModified)
		if err != nil {
			return FetchErrorMsg{FeedID: feedID, Err: err}
		}
		if result.NotModified {
			return FetchCompletedMsg{FeedID: feedID}
		}

		now := time.Now()
		_ = a.store.UpdateFeedFetched(feedID, now, result.ETag, result.LastModified)

		var newEntries []store.Entry
		for _, fe := range result.Entries {
			entry, err := a.store.CreateEntry(
				feedID, fe.GUID, fe.URL, fe.Title,
				fe.Author, fe.Summary, fe.Content, fe.PublishedAt,
			)
			if err == nil && entry != nil {
				newEntries = append(newEntries, *entry)
			}
		}

		return FetchCompletedMsg{FeedID: feedID, NewEntries: newEntries}
	}
}

func (a *App) addFeed(url string) tea.Cmd {
	return func() tea.Msg {
		result, err := a.fetcher.Fetch(url, "", "")
		if err != nil {
			return StatusMsg{Text: "Failed to fetch: " + err.Error()}
		}

		feed, err := a.store.CreateFeed(
			url, result.Title, result.SiteURL, result.Description,
			int(a.cfg.DefaultFetchInterval.Seconds()),
		)
		if err != nil {
			return StatusMsg{Text: "Failed to add: " + err.Error()}
		}

		now := time.Now()
		_ = a.store.UpdateFeedFetched(feed.ID, now, result.ETag, result.LastModified)
		for _, fe := range result.Entries {
			_, _ = a.store.CreateEntry(
				feed.ID, fe.GUID, fe.URL, fe.Title,
				fe.Author, fe.Summary, fe.Content, fe.PublishedAt,
			)
		}

		return FeedAddedMsg{Feed: feed}
	}
}

func (a *App) deleteFeed(feedID int64) tea.Cmd {
	return func() tea.Msg {
		_ = a.store.DeleteFeed(feedID)
		return FeedDeletedMsg{FeedID: feedID}
	}
}

func (a *App) markRead(entryID int64) tea.Cmd {
	return func() tea.Msg {
		_ = a.store.MarkRead(entryID)
		return nil
	}
}

func (a *App) markUnread(entryID int64) tea.Cmd {
	return func() tea.Msg {
		_ = a.store.MarkUnread(entryID)
		return nil
	}
}

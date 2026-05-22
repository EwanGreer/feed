package tui

import "github.com/EwanGreer/feed/internal/store"

type FetchStartedMsg struct {
	FeedID int64
}

type FetchCompletedMsg struct {
	FeedID     int64
	NewEntries []store.Entry
}

type FetchErrorMsg struct {
	FeedID int64
	Err    error
}

type FeedsLoadedMsg struct {
	Feeds []store.Feed
}

type EntriesLoadedMsg struct {
	Entries []store.Entry
}

type UnreadCountsMsg struct {
	Counts map[int64]int
}

type FeedAddedMsg struct {
	Feed *store.Feed
}

type FeedDeletedMsg struct {
	FeedID int64
}

type StatusMsg struct {
	Text string
}

type PluginCommandMsg struct {
	Name string
	Args []string
}

type ContentRenderedMsg struct {
	Gen     uint64
	EntryID int64
	Content string
}

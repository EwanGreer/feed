package store

import "time"

type Feed struct {
	ID                   int64
	URL                  string
	Title                string
	SiteURL              string
	Description          string
	LastFetchedAt        *time.Time
	ETag                 string
	LastModified         string
	FetchIntervalSeconds int
	CreatedAt            time.Time
}

type Entry struct {
	ID          int64
	FeedID      int64
	GUID        string
	URL         string
	Title       string
	Author      string
	Summary     string
	Content     string
	PublishedAt *time.Time
	FetchedAt   time.Time
	Read        bool
}

type Store interface {
	// Feeds
	CreateFeed(url, title, siteURL, description string, fetchInterval int) (*Feed, error)
	GetFeed(id int64) (*Feed, error)
	GetFeedByURL(url string) (*Feed, error)
	ListFeeds() ([]Feed, error)
	UpdateFeedFetched(id int64, fetchedAt time.Time, etag, lastModified string) error
	DeleteFeed(id int64) error

	// Entries
	CreateEntry(feedID int64, guid, url, title, author, summary, content string, publishedAt *time.Time) (*Entry, error)
	ListEntries(feedID int64) ([]Entry, error)
	GetEntry(id int64) (*Entry, error)

	// Read state
	MarkRead(entryID int64) error
	MarkUnread(entryID int64) error
	MarkAllRead(feedID int64) error
	UnreadCount(feedID int64) (int, error)

	// Plugin config
	GetPluginConfig(pluginName, key string) (string, error)
	SetPluginConfig(pluginName, key, value string) error

	// Lifecycle
	Close() error
}

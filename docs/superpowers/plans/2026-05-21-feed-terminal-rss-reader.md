# Feed: Terminal RSS Reader — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a terminal RSS/Atom feed reader with full-screen Bubble Tea TUI, SQLite storage, background polling, Lua plugin system, and TOML configuration.

**Architecture:** Monolithic Bubble Tea app with composable models. Three full-screen views (FeedList → EntryList → Reader) connected via Elm-style message passing. Backend layers (store, fetcher, plugin manager) communicate with the TUI exclusively through typed Cmd/Msg. SQLite for all persistence, gopher-lua for plugin extensibility.

**Tech Stack:** Go 1.26, Bubble Tea, Lip Gloss, glamour, gofeed, modernc.org/sqlite, gopher-lua, html-to-markdown, Cobra, Viper

**Spec:** `docs/superpowers/specs/2026-05-21-feed-terminal-rss-reader-design.md`

---

## File Map

```
feed/
├── main.go                          # Cobra entrypoint, delegates to cmd/
├── cmd/
│   ├── root.go                      # Root command, config init, TUI launch
│   ├── add.go                       # feed add <url>
│   ├── remove.go                    # feed remove <url>
│   ├── list.go                      # feed list
│   └── refresh.go                   # feed refresh
├── internal/
│   ├── config/
│   │   └── config.go                # Config struct, Load(), defaults, Viper
│   ├── store/
│   │   ├── store.go                 # Store interface + domain types
│   │   ├── sqlite.go                # SQLite implementation
│   │   ├── sqlite_test.go           # Store integration tests
│   │   └── migrations.go            # Schema versioning + migration SQL
│   ├── fetcher/
│   │   ├── fetcher.go               # FetchFeed() — HTTP + gofeed + dedup
│   │   ├── fetcher_test.go          # Fetcher tests with httptest
│   │   ├── scheduler.go             # Background poll loop, worker pool
│   │   └── scheduler_test.go        # Scheduler tests
│   ├── render/
│   │   ├── render.go                # HTML → Markdown → ANSI pipeline
│   │   └── render_test.go           # Render pipeline tests
│   ├── tui/
│   │   ├── messages.go              # All Tea.Msg types
│   │   ├── keys.go                  # Key map definitions
│   │   ├── styles.go                # Lip Gloss styles
│   │   ├── statusbar.go             # Status bar component
│   │   ├── feedlist.go              # Feed list view
│   │   ├── entrylist.go             # Entry list view
│   │   ├── reader.go                # Article reader/pager
│   │   ├── help.go                  # Help overlay
│   │   ├── command.go               # Command mode (: prefix)
│   │   └── app.go                   # Top-level model, view routing
│   └── plugin/
│       ├── manager.go               # Plugin lifecycle, load, hook dispatch
│       ├── manager_test.go          # Plugin manager tests
│       ├── api.go                   # Lua API surface (feed.* functions)
│       └── sandbox.go               # Lua VM sandbox, rate limiter
```

---

### Task 1: Project Setup & Dependencies

**Files:**
- Modify: `go.mod`
- Create: `main.go`

- [ ] **Step 1: Initialize dependencies**

```bash
cd /home/shrek/development/feed
go get github.com/charmbracelet/bubbletea@latest
go get github.com/charmbracelet/lipgloss@latest
go get github.com/charmbracelet/glamour@latest
go get github.com/charmbracelet/bubbles@latest
go get github.com/mmcdole/gofeed@latest
go get modernc.org/sqlite@latest
go get github.com/yuin/gopher-lua@latest
go get github.com/JohannesKaufmann/html-to-markdown/v2@latest
go get github.com/spf13/cobra@latest
go get github.com/spf13/viper@latest
go get github.com/stretchr/testify@latest
```

- [ ] **Step 2: Create main.go entrypoint**

```go
// main.go
package main

import (
	"fmt"
	"os"

	"github.com/EwanGreer/feed/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

- [ ] **Step 3: Create minimal root command**

```go
// cmd/root.go
package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "feed",
	Short: "Terminal RSS feed reader",
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.Println("feed reader — TUI not yet implemented")
		return nil
	},
}

func Execute() error {
	return rootCmd.Execute()
}
```

- [ ] **Step 4: Verify build**

Run: `go build -o /dev/null .`
Expected: clean build, no errors

- [ ] **Step 5: Commit**

```bash
git init
echo -e "feed\n.superpowers/" > .gitignore
git add .gitignore go.mod go.sum main.go cmd/root.go
git commit -m "feat: project scaffold with dependencies and CLI entrypoint"
```

---

### Task 2: Configuration

**Files:**
- Create: `internal/config/config.go`

- [ ] **Step 1: Write the config package**

```go
// internal/config/config.go
package config

import (
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	DefaultFetchInterval time.Duration
	MaxConcurrentFetches int
	UserAgent            string
	DBPath               string
	ReaderMaxWidth       int
	OpenBrowserCmd       string
	PluginDir            string
	ExecAllowlist        []string
	HTTPRateLimit        int
	Keys                 KeyConfig
}

type KeyConfig struct {
	Quit       string
	Refresh    string
	RefreshAll string
	OpenBrowser string
	MarkRead   string
	MarkAllRead string
	Help       string
	Command    string
	Search     string
}

func Load() (*Config, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = filepath.Join(os.Getenv("HOME"), ".config")
	}
	dataDir := filepath.Join(os.Getenv("HOME"), ".local", "share")

	viper.SetConfigName("config")
	viper.SetConfigType("toml")
	viper.AddConfigPath(filepath.Join(configDir, "feed"))

	viper.SetDefault("default_fetch_interval", "1h")
	viper.SetDefault("max_concurrent_fetches", 5)
	viper.SetDefault("user_agent", "feed/1.0 (+https://github.com/EwanGreer/feed)")
	viper.SetDefault("db_path", filepath.Join(dataDir, "feed", "feed.db"))
	viper.SetDefault("reader_max_width", 80)
	viper.SetDefault("open_browser_cmd", "xdg-open")
	viper.SetDefault("plugin_dir", filepath.Join(configDir, "feed", "plugins"))
	viper.SetDefault("exec_allowlist", []string{"xdg-open", "open", "pbcopy", "xclip"})
	viper.SetDefault("http_rate_limit", 10)

	viper.SetDefault("keys.quit", "q")
	viper.SetDefault("keys.refresh", "r")
	viper.SetDefault("keys.refresh_all", "R")
	viper.SetDefault("keys.open_browser", "o")
	viper.SetDefault("keys.mark_read", "m")
	viper.SetDefault("keys.mark_all_read", "M")
	viper.SetDefault("keys.help", "?")
	viper.SetDefault("keys.command", ":")
	viper.SetDefault("keys.search", "/")

	_ = viper.ReadInConfig() // missing config file is fine — use defaults

	interval, err := time.ParseDuration(viper.GetString("default_fetch_interval"))
	if err != nil {
		interval = time.Hour
	}

	return &Config{
		DefaultFetchInterval: interval,
		MaxConcurrentFetches: viper.GetInt("max_concurrent_fetches"),
		UserAgent:            viper.GetString("user_agent"),
		DBPath:               viper.GetString("db_path"),
		ReaderMaxWidth:       viper.GetInt("reader_max_width"),
		OpenBrowserCmd:       viper.GetString("open_browser_cmd"),
		PluginDir:            viper.GetString("plugin_dir"),
		ExecAllowlist:        viper.GetStringSlice("exec_allowlist"),
		HTTPRateLimit:        viper.GetInt("http_rate_limit"),
		Keys: KeyConfig{
			Quit:        viper.GetString("keys.quit"),
			Refresh:     viper.GetString("keys.refresh"),
			RefreshAll:  viper.GetString("keys.refresh_all"),
			OpenBrowser: viper.GetString("keys.open_browser"),
			MarkRead:    viper.GetString("keys.mark_read"),
			MarkAllRead: viper.GetString("keys.mark_all_read"),
			Help:        viper.GetString("keys.help"),
			Command:     viper.GetString("keys.command"),
			Search:      viper.GetString("keys.search"),
		},
	}, nil
}
```

- [ ] **Step 2: Verify build**

Run: `go build ./internal/config/`
Expected: clean build

- [ ] **Step 3: Wire CLI flags into root command**

Update `cmd/root.go`:

```go
// cmd/root.go
package cmd

import (
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var rootCmd = &cobra.Command{
	Use:   "feed",
	Short: "Terminal RSS feed reader",
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.Println("feed reader — TUI not yet implemented")
		return nil
	},
}

func init() {
	rootCmd.PersistentFlags().String("db", "", "path to SQLite database")
	rootCmd.PersistentFlags().Duration("interval", 0, "default fetch interval (e.g. 30m, 1h)")

	_ = viper.BindPFlag("db_path", rootCmd.PersistentFlags().Lookup("db"))
	_ = viper.BindPFlag("default_fetch_interval", rootCmd.PersistentFlags().Lookup("interval"))
}

func Execute() error {
	return rootCmd.Execute()
}
```

- [ ] **Step 4: Verify build**

Run: `go build -o /dev/null .`
Expected: clean build

- [ ] **Step 5: Commit**

```bash
git add internal/config/config.go cmd/root.go
git commit -m "feat: config package with TOML loading, defaults, and CLI flag overrides"
```

---

### Task 3: Store — Domain Types & Interface

**Files:**
- Create: `internal/store/store.go`

- [ ] **Step 1: Write domain types and store interface**

```go
// internal/store/store.go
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
```

- [ ] **Step 2: Verify build**

Run: `go build ./internal/store/`
Expected: clean build

- [ ] **Step 3: Commit**

```bash
git add internal/store/store.go
git commit -m "feat: store interface and domain types"
```

---

### Task 4: Store — SQLite Migrations

**Files:**
- Create: `internal/store/migrations.go`

- [ ] **Step 1: Write migration system**

```go
// internal/store/migrations.go
package store

const schemaV1 = `
CREATE TABLE IF NOT EXISTS feeds (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	url TEXT UNIQUE NOT NULL,
	title TEXT NOT NULL DEFAULT '',
	site_url TEXT NOT NULL DEFAULT '',
	description TEXT NOT NULL DEFAULT '',
	last_fetched_at DATETIME,
	etag TEXT NOT NULL DEFAULT '',
	last_modified TEXT NOT NULL DEFAULT '',
	fetch_interval_seconds INTEGER NOT NULL DEFAULT 3600,
	created_at DATETIME NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS entries (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	feed_id INTEGER NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,
	guid TEXT NOT NULL,
	url TEXT NOT NULL DEFAULT '',
	title TEXT NOT NULL DEFAULT '',
	author TEXT NOT NULL DEFAULT '',
	summary TEXT NOT NULL DEFAULT '',
	content TEXT NOT NULL DEFAULT '',
	published_at DATETIME,
	fetched_at DATETIME NOT NULL DEFAULT (datetime('now')),
	UNIQUE(feed_id, guid)
);

CREATE INDEX IF NOT EXISTS idx_entries_feed_id ON entries(feed_id);
CREATE INDEX IF NOT EXISTS idx_entries_published_at ON entries(published_at DESC);

CREATE TABLE IF NOT EXISTS read_state (
	entry_id INTEGER UNIQUE NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
	read_at DATETIME NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS plugin_config (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	plugin_name TEXT NOT NULL,
	key TEXT NOT NULL,
	value TEXT NOT NULL DEFAULT '',
	UNIQUE(plugin_name, key)
);

PRAGMA user_version = 1;
`

var migrations = []string{
	schemaV1,
}
```

- [ ] **Step 2: Verify build**

Run: `go build ./internal/store/`
Expected: clean build

- [ ] **Step 3: Commit**

```bash
git add internal/store/migrations.go
git commit -m "feat: SQLite schema migration SQL"
```

---

### Task 5: Store — SQLite Implementation

**Files:**
- Create: `internal/store/sqlite.go`
- Create: `internal/store/sqlite_test.go`

- [ ] **Step 1: Write the failing test — create and list feeds**

```go
// internal/store/sqlite_test.go
package store_test

import (
	"testing"

	"github.com/EwanGreer/feed/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestStore(t *testing.T) store.Store {
	t.Helper()
	s, err := store.NewSQLite(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { s.Close() })
	return s
}

func TestCreateAndListFeeds(t *testing.T) {
	s := newTestStore(t)

	f, err := s.CreateFeed("https://go.dev/blog/feed.atom", "Go Blog", "https://go.dev/blog", "The Go Blog", 3600)
	require.NoError(t, err)
	assert.Equal(t, "Go Blog", f.Title)
	assert.Equal(t, "https://go.dev/blog/feed.atom", f.URL)
	assert.True(t, f.ID > 0)

	feeds, err := s.ListFeeds()
	require.NoError(t, err)
	assert.Len(t, feeds, 1)
	assert.Equal(t, "Go Blog", feeds[0].Title)
}

func TestCreateFeedDuplicateURL(t *testing.T) {
	s := newTestStore(t)

	_, err := s.CreateFeed("https://go.dev/blog/feed.atom", "Go Blog", "", "", 3600)
	require.NoError(t, err)

	_, err = s.CreateFeed("https://go.dev/blog/feed.atom", "Duplicate", "", "", 3600)
	assert.Error(t, err)
}

func TestDeleteFeedCascadesEntries(t *testing.T) {
	s := newTestStore(t)

	f, err := s.CreateFeed("https://example.com/feed", "Test", "", "", 3600)
	require.NoError(t, err)

	_, err = s.CreateEntry(f.ID, "guid-1", "https://example.com/1", "Post 1", "", "", "content", nil)
	require.NoError(t, err)

	err = s.DeleteFeed(f.ID)
	require.NoError(t, err)

	entries, err := s.ListEntries(f.ID)
	require.NoError(t, err)
	assert.Empty(t, entries)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/store/ -v -count=1`
Expected: FAIL — `NewSQLite` not defined

- [ ] **Step 3: Write the SQLite implementation**

```go
// internal/store/sqlite.go
package store

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLite(dsn string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("set WAL mode: %w", err)
	}
	if _, err := db.Exec("PRAGMA foreign_keys=ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	s := &SQLiteStore{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *SQLiteStore) migrate() error {
	var version int
	err := s.db.QueryRow("PRAGMA user_version").Scan(&version)
	if err != nil {
		return err
	}
	for i := version; i < len(migrations); i++ {
		if _, err := s.db.Exec(migrations[i]); err != nil {
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
	}
	return nil
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

// Feeds

func (s *SQLiteStore) CreateFeed(url, title, siteURL, description string, fetchInterval int) (*Feed, error) {
	res, err := s.db.Exec(
		`INSERT INTO feeds (url, title, site_url, description, fetch_interval_seconds) VALUES (?, ?, ?, ?, ?)`,
		url, title, siteURL, description, fetchInterval,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return s.GetFeed(id)
}

func (s *SQLiteStore) GetFeed(id int64) (*Feed, error) {
	f := &Feed{}
	err := s.db.QueryRow(
		`SELECT id, url, title, site_url, description, last_fetched_at, etag, last_modified, fetch_interval_seconds, created_at FROM feeds WHERE id = ?`,
		id,
	).Scan(&f.ID, &f.URL, &f.Title, &f.SiteURL, &f.Description, &f.LastFetchedAt, &f.ETag, &f.LastModified, &f.FetchIntervalSeconds, &f.CreatedAt)
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (s *SQLiteStore) GetFeedByURL(url string) (*Feed, error) {
	f := &Feed{}
	err := s.db.QueryRow(
		`SELECT id, url, title, site_url, description, last_fetched_at, etag, last_modified, fetch_interval_seconds, created_at FROM feeds WHERE url = ?`,
		url,
	).Scan(&f.ID, &f.URL, &f.Title, &f.SiteURL, &f.Description, &f.LastFetchedAt, &f.ETag, &f.LastModified, &f.FetchIntervalSeconds, &f.CreatedAt)
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (s *SQLiteStore) ListFeeds() ([]Feed, error) {
	rows, err := s.db.Query(
		`SELECT id, url, title, site_url, description, last_fetched_at, etag, last_modified, fetch_interval_seconds, created_at FROM feeds ORDER BY title`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var feeds []Feed
	for rows.Next() {
		var f Feed
		if err := rows.Scan(&f.ID, &f.URL, &f.Title, &f.SiteURL, &f.Description, &f.LastFetchedAt, &f.ETag, &f.LastModified, &f.FetchIntervalSeconds, &f.CreatedAt); err != nil {
			return nil, err
		}
		feeds = append(feeds, f)
	}
	return feeds, rows.Err()
}

func (s *SQLiteStore) UpdateFeedFetched(id int64, fetchedAt time.Time, etag, lastModified string) error {
	_, err := s.db.Exec(
		`UPDATE feeds SET last_fetched_at = ?, etag = ?, last_modified = ? WHERE id = ?`,
		fetchedAt, etag, lastModified, id,
	)
	return err
}

func (s *SQLiteStore) DeleteFeed(id int64) error {
	_, err := s.db.Exec(`DELETE FROM feeds WHERE id = ?`, id)
	return err
}

// Entries

func (s *SQLiteStore) CreateEntry(feedID int64, guid, url, title, author, summary, content string, publishedAt *time.Time) (*Entry, error) {
	res, err := s.db.Exec(
		`INSERT OR IGNORE INTO entries (feed_id, guid, url, title, author, summary, content, published_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		feedID, guid, url, title, author, summary, content, publishedAt,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	if id == 0 {
		return nil, nil // duplicate, ignored
	}
	return s.GetEntry(id)
}

func (s *SQLiteStore) ListEntries(feedID int64) ([]Entry, error) {
	rows, err := s.db.Query(
		`SELECT e.id, e.feed_id, e.guid, e.url, e.title, e.author, e.summary, e.content, e.published_at, e.fetched_at,
		        CASE WHEN r.entry_id IS NOT NULL THEN 1 ELSE 0 END as read
		 FROM entries e
		 LEFT JOIN read_state r ON e.id = r.entry_id
		 WHERE e.feed_id = ?
		 ORDER BY COALESCE(e.published_at, e.fetched_at) DESC`,
		feedID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.FeedID, &e.GUID, &e.URL, &e.Title, &e.Author, &e.Summary, &e.Content, &e.PublishedAt, &e.FetchedAt, &e.Read); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func (s *SQLiteStore) GetEntry(id int64) (*Entry, error) {
	e := &Entry{}
	err := s.db.QueryRow(
		`SELECT e.id, e.feed_id, e.guid, e.url, e.title, e.author, e.summary, e.content, e.published_at, e.fetched_at,
		        CASE WHEN r.entry_id IS NOT NULL THEN 1 ELSE 0 END as read
		 FROM entries e
		 LEFT JOIN read_state r ON e.id = r.entry_id
		 WHERE e.id = ?`,
		id,
	).Scan(&e.ID, &e.FeedID, &e.GUID, &e.URL, &e.Title, &e.Author, &e.Summary, &e.Content, &e.PublishedAt, &e.FetchedAt, &e.Read)
	if err != nil {
		return nil, err
	}
	return e, nil
}

// Read state

func (s *SQLiteStore) MarkRead(entryID int64) error {
	_, err := s.db.Exec(`INSERT OR IGNORE INTO read_state (entry_id) VALUES (?)`, entryID)
	return err
}

func (s *SQLiteStore) MarkUnread(entryID int64) error {
	_, err := s.db.Exec(`DELETE FROM read_state WHERE entry_id = ?`, entryID)
	return err
}

func (s *SQLiteStore) MarkAllRead(feedID int64) error {
	_, err := s.db.Exec(
		`INSERT OR IGNORE INTO read_state (entry_id) SELECT id FROM entries WHERE feed_id = ?`,
		feedID,
	)
	return err
}

func (s *SQLiteStore) UnreadCount(feedID int64) (int, error) {
	var count int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM entries e WHERE e.feed_id = ? AND NOT EXISTS (SELECT 1 FROM read_state r WHERE r.entry_id = e.id)`,
		feedID,
	).Scan(&count)
	return count, err
}

// Plugin config

func (s *SQLiteStore) GetPluginConfig(pluginName, key string) (string, error) {
	var value string
	err := s.db.QueryRow(
		`SELECT value FROM plugin_config WHERE plugin_name = ? AND key = ?`,
		pluginName, key,
	).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return value, err
}

func (s *SQLiteStore) SetPluginConfig(pluginName, key, value string) error {
	_, err := s.db.Exec(
		`INSERT INTO plugin_config (plugin_name, key, value) VALUES (?, ?, ?)
		 ON CONFLICT(plugin_name, key) DO UPDATE SET value = excluded.value`,
		pluginName, key, value,
	)
	return err
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/store/ -v -count=1`
Expected: all 3 tests PASS

- [ ] **Step 5: Add read state tests**

Append to `internal/store/sqlite_test.go`:

```go
func TestReadState(t *testing.T) {
	s := newTestStore(t)

	f, err := s.CreateFeed("https://example.com/feed", "Test", "", "", 3600)
	require.NoError(t, err)

	e1, err := s.CreateEntry(f.ID, "guid-1", "", "Post 1", "", "", "", nil)
	require.NoError(t, err)
	e2, err := s.CreateEntry(f.ID, "guid-2", "", "Post 2", "", "", "", nil)
	require.NoError(t, err)

	count, err := s.UnreadCount(f.ID)
	require.NoError(t, err)
	assert.Equal(t, 2, count)

	err = s.MarkRead(e1.ID)
	require.NoError(t, err)

	count, err = s.UnreadCount(f.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, count)

	err = s.MarkAllRead(f.ID)
	require.NoError(t, err)

	count, err = s.UnreadCount(f.ID)
	require.NoError(t, err)
	assert.Equal(t, 0, count)

	err = s.MarkUnread(e2.ID)
	require.NoError(t, err)

	count, err = s.UnreadCount(f.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestEntryDeduplication(t *testing.T) {
	s := newTestStore(t)

	f, err := s.CreateFeed("https://example.com/feed", "Test", "", "", 3600)
	require.NoError(t, err)

	e1, err := s.CreateEntry(f.ID, "same-guid", "", "Post 1", "", "", "", nil)
	require.NoError(t, err)
	assert.NotNil(t, e1)

	e2, err := s.CreateEntry(f.ID, "same-guid", "", "Post 1 again", "", "", "", nil)
	require.NoError(t, err)
	assert.Nil(t, e2) // duplicate returns nil

	entries, err := s.ListEntries(f.ID)
	require.NoError(t, err)
	assert.Len(t, entries, 1)
}

func TestPluginConfig(t *testing.T) {
	s := newTestStore(t)

	val, err := s.GetPluginConfig("pocket", "api_key")
	require.NoError(t, err)
	assert.Empty(t, val)

	err = s.SetPluginConfig("pocket", "api_key", "abc123")
	require.NoError(t, err)

	val, err = s.GetPluginConfig("pocket", "api_key")
	require.NoError(t, err)
	assert.Equal(t, "abc123", val)

	err = s.SetPluginConfig("pocket", "api_key", "updated")
	require.NoError(t, err)

	val, err = s.GetPluginConfig("pocket", "api_key")
	require.NoError(t, err)
	assert.Equal(t, "updated", val)
}
```

- [ ] **Step 6: Run all store tests**

Run: `go test ./internal/store/ -v -count=1`
Expected: all 6 tests PASS

- [ ] **Step 7: Commit**

```bash
git add internal/store/
git commit -m "feat: SQLite store with migrations, CRUD, read state, and plugin config"
```

---

### Task 6: Fetcher — Feed Fetching

**Files:**
- Create: `internal/fetcher/fetcher.go`
- Create: `internal/fetcher/fetcher_test.go`

- [ ] **Step 1: Write the failing test — fetch and parse a feed**

```go
// internal/fetcher/fetcher_test.go
package fetcher_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/EwanGreer/feed/internal/fetcher"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testAtomFeed = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Test Blog</title>
  <link href="https://example.com"/>
  <entry>
    <id>urn:uuid:1</id>
    <title>First Post</title>
    <link href="https://example.com/first"/>
    <summary>Summary of first post</summary>
    <content type="html">&lt;p&gt;Full content here&lt;/p&gt;</content>
    <updated>2026-05-20T12:00:00Z</updated>
    <author><name>Alice</name></author>
  </entry>
  <entry>
    <id>urn:uuid:2</id>
    <title>Second Post</title>
    <link href="https://example.com/second"/>
    <updated>2026-05-19T12:00:00Z</updated>
  </entry>
</feed>`

func TestFetchFeed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/atom+xml")
		w.Write([]byte(testAtomFeed))
	}))
	defer srv.Close()

	f := fetcher.New("test-agent/1.0")
	result, err := f.Fetch(srv.URL, "", "")
	require.NoError(t, err)

	assert.Equal(t, "Test Blog", result.Title)
	assert.Equal(t, "https://example.com", result.SiteURL)
	assert.Len(t, result.Entries, 2)
	assert.Equal(t, "First Post", result.Entries[0].Title)
	assert.Equal(t, "urn:uuid:1", result.Entries[0].GUID)
	assert.Equal(t, "<p>Full content here</p>", result.Entries[0].Content)
	assert.Equal(t, "Alice", result.Entries[0].Author)
	assert.False(t, result.NotModified)
}

func TestFetchFeedConditionalNotModified(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"etag-123"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Write([]byte(testAtomFeed))
	}))
	defer srv.Close()

	f := fetcher.New("test-agent/1.0")
	result, err := f.Fetch(srv.URL, `"etag-123"`, "")
	require.NoError(t, err)
	assert.True(t, result.NotModified)
	assert.Empty(t, result.Entries)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/fetcher/ -v -count=1`
Expected: FAIL — package not found

- [ ] **Step 3: Write the fetcher implementation**

```go
// internal/fetcher/fetcher.go
package fetcher

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
)

type FetchResult struct {
	Title       string
	SiteURL     string
	Description string
	Entries     []FetchedEntry
	ETag        string
	LastModified string
	NotModified bool
}

type FetchedEntry struct {
	GUID        string
	URL         string
	Title       string
	Author      string
	Summary     string
	Content     string
	PublishedAt *time.Time
}

type Fetcher struct {
	userAgent string
	client    *http.Client
}

func New(userAgent string) *Fetcher {
	return &Fetcher{
		userAgent: userAgent,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (f *Fetcher) Fetch(feedURL, etag, lastModified string) (*FetchResult, error) {
	req, err := http.NewRequest("GET", feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("User-Agent", f.userAgent)
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	if lastModified != "" {
		req.Header.Set("If-Modified-Since", lastModified)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", feedURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified {
		return &FetchResult{NotModified: true}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: status %d", feedURL, resp.StatusCode)
	}

	parser := gofeed.NewParser()
	parsed, err := parser.Parse(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", feedURL, err)
	}

	result := &FetchResult{
		Title:        parsed.Title,
		SiteURL:      extractLink(parsed),
		Description:  parsed.Description,
		ETag:         resp.Header.Get("ETag"),
		LastModified: resp.Header.Get("Last-Modified"),
	}

	for _, item := range parsed.Items {
		entry := FetchedEntry{
			GUID:    itemGUID(item),
			URL:     item.Link,
			Title:   item.Title,
			Summary: item.Description,
			Content: item.Content,
		}
		if item.Author != nil {
			entry.Author = item.Author.Name
		}
		if item.PublishedParsed != nil {
			t := item.PublishedParsed.UTC()
			entry.PublishedAt = &t
		} else if item.UpdatedParsed != nil {
			t := item.UpdatedParsed.UTC()
			entry.PublishedAt = &t
		}
		result.Entries = append(result.Entries, entry)
	}

	return result, nil
}

func itemGUID(item *gofeed.Item) string {
	if item.GUID != "" {
		return item.GUID
	}
	h := sha256.New()
	h.Write([]byte(item.Link))
	h.Write([]byte(item.Title))
	if item.PublishedParsed != nil {
		h.Write([]byte(item.PublishedParsed.String()))
	}
	return fmt.Sprintf("sha256:%x", h.Sum(nil))
}

func extractLink(feed *gofeed.Feed) string {
	if feed.Link != "" {
		return feed.Link
	}
	if feed.FeedLink != "" {
		idx := strings.LastIndex(feed.FeedLink, "/")
		if idx > 0 {
			return feed.FeedLink[:idx]
		}
	}
	return ""
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/fetcher/ -v -count=1`
Expected: both tests PASS

- [ ] **Step 5: Commit**

```bash
git add internal/fetcher/fetcher.go internal/fetcher/fetcher_test.go
git commit -m "feat: feed fetcher with HTTP conditional requests and gofeed parsing"
```

---

### Task 7: Fetcher — Background Scheduler

**Files:**
- Create: `internal/fetcher/scheduler.go`
- Create: `internal/fetcher/scheduler_test.go`

- [ ] **Step 1: Write the failing test — scheduler triggers fetches**

```go
// internal/fetcher/scheduler_test.go
package fetcher_test

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/EwanGreer/feed/internal/fetcher"
	"github.com/stretchr/testify/assert"
)

func TestSchedulerTickTriggersFetch(t *testing.T) {
	var fetchCount atomic.Int32

	onFetch := func(feedID int64) {
		fetchCount.Add(1)
	}

	feeds := []fetcher.ScheduledFeed{
		{ID: 1, URL: "https://example.com/feed", Interval: 50 * time.Millisecond},
	}

	sched := fetcher.NewScheduler(feeds, onFetch)
	sched.Start()
	defer sched.Stop()

	time.Sleep(200 * time.Millisecond)

	assert.GreaterOrEqual(t, fetchCount.Load(), int32(2))
}

func TestSchedulerManualRefresh(t *testing.T) {
	var fetchedID atomic.Int64

	onFetch := func(feedID int64) {
		fetchedID.Store(feedID)
	}

	feeds := []fetcher.ScheduledFeed{
		{ID: 42, URL: "https://example.com/feed", Interval: time.Hour},
	}

	sched := fetcher.NewScheduler(feeds, onFetch)
	sched.Start()
	defer sched.Stop()

	sched.RefreshNow(42)
	time.Sleep(50 * time.Millisecond)

	assert.Equal(t, int64(42), fetchedID.Load())
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/fetcher/ -v -count=1 -run TestScheduler`
Expected: FAIL — `NewScheduler` not defined

- [ ] **Step 3: Write the scheduler**

```go
// internal/fetcher/scheduler.go
package fetcher

import (
	"sync"
	"time"
)

type ScheduledFeed struct {
	ID       int64
	URL      string
	Interval time.Duration
}

type Scheduler struct {
	feeds     []ScheduledFeed
	onFetch   func(feedID int64)
	refreshCh chan int64
	stopCh    chan struct{}
	wg        sync.WaitGroup
}

func NewScheduler(feeds []ScheduledFeed, onFetch func(feedID int64)) *Scheduler {
	return &Scheduler{
		feeds:     feeds,
		onFetch:   onFetch,
		refreshCh: make(chan int64, 16),
		stopCh:    make(chan struct{}),
	}
}

func (s *Scheduler) Start() {
	s.wg.Add(1)
	go s.run()
}

func (s *Scheduler) Stop() {
	close(s.stopCh)
	s.wg.Wait()
}

func (s *Scheduler) RefreshNow(feedID int64) {
	select {
	case s.refreshCh <- feedID:
	default:
	}
}

func (s *Scheduler) RefreshAll() {
	for _, f := range s.feeds {
		s.RefreshNow(f.ID)
	}
}

func (s *Scheduler) UpdateFeeds(feeds []ScheduledFeed) {
	s.feeds = feeds
}

func (s *Scheduler) run() {
	defer s.wg.Done()

	nextFetch := make(map[int64]time.Time)
	for _, f := range s.feeds {
		nextFetch[f.ID] = time.Now()
	}

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case feedID := <-s.refreshCh:
			s.onFetch(feedID)
		case now := <-ticker.C:
			for _, f := range s.feeds {
				if due, ok := nextFetch[f.ID]; ok && now.After(due) {
					s.onFetch(f.ID)
					nextFetch[f.ID] = now.Add(f.Interval)
				}
			}
		}
	}
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/fetcher/ -v -count=1 -run TestScheduler`
Expected: both tests PASS

- [ ] **Step 5: Commit**

```bash
git add internal/fetcher/scheduler.go internal/fetcher/scheduler_test.go
git commit -m "feat: background feed polling scheduler with manual refresh"
```

---

### Task 8: Render Pipeline

**Files:**
- Create: `internal/render/render.go`
- Create: `internal/render/render_test.go`

- [ ] **Step 1: Write the failing test**

```go
// internal/render/render_test.go
package render_test

import (
	"testing"
	"time"

	"github.com/EwanGreer/feed/internal/render"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderHTML(t *testing.T) {
	output, err := render.HTML("<p>Hello <strong>world</strong></p>", 80)
	require.NoError(t, err)
	assert.Contains(t, output, "Hello")
	assert.Contains(t, output, "world")
}

func TestRenderEmptyContentFallsBackToSummary(t *testing.T) {
	output := render.ArticleContent("", "This is the summary", 80)
	assert.Contains(t, output, "summary")
}

func TestRenderNoContentOrSummary(t *testing.T) {
	output := render.ArticleContent("", "", 80)
	assert.Contains(t, output, "Open in browser")
}

func TestRenderArticleHeader(t *testing.T) {
	published := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	header := render.ArticleHeader("My Post", "Go Blog", "https://example.com/post", &published)
	assert.Contains(t, header, "My Post")
	assert.Contains(t, header, "Go Blog")
	assert.Contains(t, header, "https://example.com/post")
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/render/ -v -count=1`
Expected: FAIL — package not found

- [ ] **Step 3: Write the render pipeline**

```go
// internal/render/render.go
package render

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/glamour"
	htmltomd "github.com/JohannesKaufmann/html-to-markdown/v2"
)

func HTML(htmlContent string, maxWidth int) (string, error) {
	md, err := htmltomd.ConvertString(htmlContent)
	if err != nil {
		return htmlContent, nil // fallback to raw content
	}
	return Markdown(md, maxWidth)
}

func Markdown(mdContent string, maxWidth int) (string, error) {
	renderer, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(maxWidth),
	)
	if err != nil {
		return mdContent, nil
	}
	out, err := renderer.Render(mdContent)
	if err != nil {
		return mdContent, nil
	}
	return out, nil
}

func ArticleContent(content, summary string, maxWidth int) string {
	if content != "" {
		rendered, err := HTML(content, maxWidth)
		if err == nil {
			return rendered
		}
	}
	if summary != "" {
		rendered, err := HTML(summary, maxWidth)
		if err == nil {
			return rendered
		}
		return summary
	}
	return "No content available. Press 'o' to open in browser to read."
}

func ArticleHeader(title, feedName, url string, publishedAt *time.Time) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("\033[1m%s\033[0m\n", title))

	parts := []string{feedName}
	if publishedAt != nil {
		parts = append(parts, relativeTime(*publishedAt))
	}
	if url != "" {
		parts = append(parts, url)
	}
	b.WriteString(strings.Join(parts, " · "))
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", 60))
	b.WriteString("\n")

	return b.String()
}

func relativeTime(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		m := int(d.Minutes())
		if m == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", m)
	case d < 24*time.Hour:
		h := int(d.Hours())
		if h == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", h)
	case d < 7*24*time.Hour:
		days := int(d.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	case d < 30*24*time.Hour:
		weeks := int(d.Hours() / 24 / 7)
		if weeks == 1 {
			return "1 week ago"
		}
		return fmt.Sprintf("%d weeks ago", weeks)
	default:
		months := int(d.Hours() / 24 / 30)
		if months == 1 {
			return "1 month ago"
		}
		return fmt.Sprintf("%d months ago", months)
	}
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/render/ -v -count=1`
Expected: all 4 tests PASS

- [ ] **Step 5: Commit**

```bash
git add internal/render/
git commit -m "feat: HTML-to-terminal render pipeline with glamour and article headers"
```

---

### Task 9: TUI — Messages, Keys, Styles

**Files:**
- Create: `internal/tui/messages.go`
- Create: `internal/tui/keys.go`
- Create: `internal/tui/styles.go`

- [ ] **Step 1: Write TUI message types**

```go
// internal/tui/messages.go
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
```

- [ ] **Step 2: Write key map definitions**

```go
// internal/tui/keys.go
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
```

- [ ] **Step 3: Write Lip Gloss style definitions**

```go
// internal/tui/styles.go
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
```

- [ ] **Step 4: Verify build**

Run: `go build ./internal/tui/`
Expected: clean build

- [ ] **Step 5: Commit**

```bash
git add internal/tui/messages.go internal/tui/keys.go internal/tui/styles.go
git commit -m "feat: TUI message types, key map, and Lip Gloss styles"
```

---

### Task 10: TUI — Status Bar

**Files:**
- Create: `internal/tui/statusbar.go`

- [ ] **Step 1: Write the status bar component**

```go
// internal/tui/statusbar.go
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
```

- [ ] **Step 2: Verify build**

Run: `go build ./internal/tui/`
Expected: clean build

- [ ] **Step 3: Commit**

```bash
git add internal/tui/statusbar.go
git commit -m "feat: TUI status bar component with auto-clear"
```

---

### Task 11: TUI — Feed List View

**Files:**
- Create: `internal/tui/feedlist.go`

- [ ] **Step 1: Write the feed list model**

```go
// internal/tui/feedlist.go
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
	filtered     []int // indices into feeds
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

	listHeight := m.height - 4 // title + input + status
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

// Internal messages for app-level routing
type openFeedMsg struct{ FeedID int64 }
type refreshFeedMsg struct{ FeedID int64 }
type refreshAllMsg struct{}
type addFeedMsg struct{ URL string }
type deleteFeedMsg struct{ FeedID int64 }
```

- [ ] **Step 2: Verify build**

Run: `go build ./internal/tui/`
Expected: clean build

- [ ] **Step 3: Commit**

```bash
git add internal/tui/feedlist.go
git commit -m "feat: TUI feed list view with filter, add, delete, and navigation"
```

---

### Task 12: TUI — Entry List View

**Files:**
- Create: `internal/tui/entrylist.go`

- [ ] **Step 1: Write the entry list model**

```go
// internal/tui/entrylist.go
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
	feedID    int64
	feedTitle string
	entries   []store.Entry
	cursor    int
	state     entryListState
	input     textinput.Model
	searchText string
	filtered  []int
	width     int
	height    int
	keys      KeyMap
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

// Internal messages
type openEntryMsg struct{ Entry store.Entry }
type backToFeedsMsg struct{}
type toggleReadMsg struct {
	EntryID     int64
	CurrentlyRead bool
}
type markAllReadMsg struct{ FeedID int64 }
```

- [ ] **Step 2: Export relativeTime from render package**

The entry list calls `render.RelativeTime` but Task 8 defined it as lowercase `relativeTime`. In `internal/render/render.go`, rename `relativeTime` to `RelativeTime` (the function signature line and the call in `ArticleHeader`):

```go
// Change this line:
func relativeTime(t time.Time) string {
// To:
func RelativeTime(t time.Time) string {

// And update the call in ArticleHeader:
parts = append(parts, RelativeTime(*publishedAt))
```

- [ ] **Step 3: Verify build**

Run: `go build ./internal/tui/`
Expected: clean build

- [ ] **Step 4: Commit**

```bash
git add internal/tui/entrylist.go internal/render/render.go
git commit -m "feat: TUI entry list view with search, mark read, and navigation"
```

---

### Task 13: TUI — Reader View

**Files:**
- Create: `internal/tui/reader.go`

- [ ] **Step 1: Write the reader model**

```go
// internal/tui/reader.go
package tui

import (
	"os/exec"
	"runtime"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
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
		m.viewport.Height = h - 2 // room for help line
	}
}

func (m *Reader) SetEntry(entry store.Entry, feedTitle string) {
	m.entry = entry
	m.feedTitle = feedTitle

	contentWidth := m.maxWidth
	if m.width < contentWidth {
		contentWidth = m.width
	}

	header := render.ArticleHeader(entry.Title, feedTitle, entry.URL, entry.PublishedAt)
	body := render.ArticleContent(entry.Content, entry.Summary, contentWidth)
	content := header + "\n" + body

	if !m.ready {
		m.viewport = viewport.New(m.width, m.height-2)
		m.ready = true
	}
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
		return "Loading..."
	}
	return m.viewport.View() + "\n" +
		StyleSubtle.Render("j/k: scroll  n/p: next/prev  o: browser  Esc: back  ?: help")
}

// Internal messages
type backToEntriesMsg struct{}
type nextEntryMsg struct{}
type prevEntryMsg struct{}
```

- [ ] **Step 2: Verify build**

Run: `go build ./internal/tui/`
Expected: clean build

- [ ] **Step 3: Commit**

```bash
git add internal/tui/reader.go
git commit -m "feat: TUI reader view with viewport scrolling and browser open"
```

---

### Task 14: TUI — Help Overlay & Command Mode

**Files:**
- Create: `internal/tui/help.go`
- Create: `internal/tui/command.go`

- [ ] **Step 1: Write the help overlay**

```go
// internal/tui/help.go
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
```

- [ ] **Step 2: Write the command mode component**

```go
// internal/tui/command.go
package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type CommandMode struct {
	active bool
	input  textinput.Model
}

func NewCommandMode() CommandMode {
	ti := textinput.New()
	ti.Prompt = ":"
	ti.CharLimit = 256
	return CommandMode{input: ti}
}

func (c *CommandMode) Activate() {
	c.active = true
	c.input.SetValue("")
	c.input.Focus()
}

func (c *CommandMode) Deactivate() {
	c.active = false
	c.input.Blur()
}

func (c CommandMode) Active() bool {
	return c.active
}

func (c CommandMode) Update(msg tea.Msg) (CommandMode, tea.Cmd) {
	if !c.active {
		return c, nil
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEsc:
			c.Deactivate()
			return c, nil
		case tea.KeyEnter:
			raw := strings.TrimSpace(c.input.Value())
			c.Deactivate()
			if raw == "" {
				return c, nil
			}
			parts := strings.Fields(raw)
			name := parts[0]
			var args []string
			if len(parts) > 1 {
				args = parts[1:]
			}
			return c, func() tea.Msg {
				return PluginCommandMsg{Name: name, Args: args}
			}
		}
	}

	var cmd tea.Cmd
	c.input, cmd = c.input.Update(msg)
	return c, cmd
}

func (c CommandMode) View() string {
	if !c.active {
		return ""
	}
	return c.input.View()
}
```

- [ ] **Step 3: Verify build**

Run: `go build ./internal/tui/`
Expected: clean build

- [ ] **Step 4: Commit**

```bash
git add internal/tui/help.go internal/tui/command.go
git commit -m "feat: TUI help overlay and command mode for plugin commands"
```

---

### Task 15: TUI — App Model (Wiring Everything Together)

**Files:**
- Create: `internal/tui/app.go`

- [ ] **Step 1: Write the app model**

```go
// internal/tui/app.go
package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/key"
	"github.com/EwanGreer/feed/internal/config"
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

	// Status bar always processes messages
	a.statusBar, cmd = a.statusBar.Update(msg)
	var cmds []tea.Cmd
	if cmd != nil {
		cmds = append(cmds, cmd)
	}

	// Route messages to active view and handle cross-view navigation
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

	// Navigation messages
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
		a.reader.SetEntry(msg.Entry, a.entryList.feedTitle)
		cmds = append(cmds, a.markRead(msg.Entry.ID))

	case backToEntriesMsg:
		a.activeView = viewEntryList
		cmds = append(cmds, a.loadEntries(a.entryList.feedID))

	case nextEntryMsg:
		entries := a.entryList.AllEntries()
		for i, e := range entries {
			if e.ID == a.reader.entry.ID && i < len(entries)-1 {
				next := entries[i+1]
				a.reader.SetEntry(next, a.entryList.feedTitle)
				cmds = append(cmds, a.markRead(next.ID))
				break
			}
		}

	case prevEntryMsg:
		entries := a.entryList.AllEntries()
		for i, e := range entries {
			if e.ID == a.reader.entry.ID && i > 0 {
				prev := entries[i-1]
				a.reader.SetEntry(prev, a.entryList.feedTitle)
				cmds = append(cmds, a.markRead(prev.ID))
				break
			}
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
		// Forward to active view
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

// Commands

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
```

- [ ] **Step 2: Verify build**

Run: `go build ./internal/tui/`
Expected: clean build

- [ ] **Step 3: Commit**

```bash
git add internal/tui/app.go
git commit -m "feat: TUI app model wiring all views with navigation and store commands"
```

---

### Task 16: Plugin System — Manager & API

**Files:**
- Create: `internal/plugin/manager.go`
- Create: `internal/plugin/api.go`
- Create: `internal/plugin/sandbox.go`
- Create: `internal/plugin/manager_test.go`

- [ ] **Step 1: Write the failing test**

```go
// internal/plugin/manager_test.go
package plugin_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/EwanGreer/feed/internal/plugin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadAndDispatchHook(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "test-plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0o755))

	luaCode := `
feed.register({
  name = "test-plugin",
  version = "1.0",
  commands = {}
})

feed.on("on_feed_added", function(f)
  feed.notify("added: " .. f.title)
end)
`
	require.NoError(t, os.WriteFile(filepath.Join(pluginDir, "plugin.lua"), []byte(luaCode), 0o644))

	var notified string
	deps := plugin.ManagerDeps{
		PluginDir:     dir,
		ExecAllowlist: []string{},
		HTTPRateLimit: 10,
		OnNotify:      func(msg string) { notified = msg },
		GetConfig:     func(p, k string) string { return "" },
		SetConfig:     func(p, k, v string) {},
	}

	mgr, err := plugin.NewManager(deps)
	require.NoError(t, err)
	defer mgr.Close()

	mgr.Dispatch("on_feed_added", map[string]any{"title": "Go Blog"})
	assert.Equal(t, "added: Go Blog", notified)
}

func TestPluginCommandRegistration(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "cmd-plugin")
	require.NoError(t, os.MkdirAll(pluginDir, 0o755))

	luaCode := `
feed.register({
  name = "cmd-plugin",
  version = "1.0",
  commands = { "greet" }
})

feed.on("on_command", function(name, args)
  if name == "greet" then
    feed.notify("hello " .. args[1])
  end
end)
`
	require.NoError(t, os.WriteFile(filepath.Join(pluginDir, "plugin.lua"), []byte(luaCode), 0o644))

	var notified string
	deps := plugin.ManagerDeps{
		PluginDir:     dir,
		ExecAllowlist: []string{},
		HTTPRateLimit: 10,
		OnNotify:      func(msg string) { notified = msg },
		GetConfig:     func(p, k string) string { return "" },
		SetConfig:     func(p, k, v string) {},
	}

	mgr, err := plugin.NewManager(deps)
	require.NoError(t, err)
	defer mgr.Close()

	mgr.DispatchCommand("greet", []string{"world"})
	assert.Equal(t, "hello world", notified)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/plugin/ -v -count=1`
Expected: FAIL — package not found

- [ ] **Step 3: Write the sandbox**

```go
// internal/plugin/sandbox.go
package plugin

import (
	"sync"
	"time"
)

type RateLimiter struct {
	mu         sync.Mutex
	maxPerMin  int
	timestamps []time.Time
}

func NewRateLimiter(maxPerMinute int) *RateLimiter {
	return &RateLimiter{maxPerMin: maxPerMinute}
}

func (r *RateLimiter) Allow() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-time.Minute)

	var valid []time.Time
	for _, t := range r.timestamps {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}
	r.timestamps = valid

	if len(r.timestamps) >= r.maxPerMin {
		return false
	}
	r.timestamps = append(r.timestamps, now)
	return true
}
```

- [ ] **Step 4: Write the Lua API surface**

```go
// internal/plugin/api.go
package plugin

import (
	lua "github.com/yuin/gopher-lua"
)

func (p *loadedPlugin) registerAPI(L *lua.LState, mgr *Manager) {
	feedMod := L.NewTable()

	// feed.register(opts)
	L.SetField(feedMod, "register", L.NewFunction(func(L *lua.LState) int {
		opts := L.CheckTable(1)

		if name := opts.RawGetString("name"); name != lua.LNil {
			p.name = name.String()
		}
		if cmds := opts.RawGetString("commands"); cmds != lua.LNil {
			if tbl, ok := cmds.(*lua.LTable); ok {
				tbl.ForEach(func(_, val lua.LValue) {
					p.commands = append(p.commands, val.String())
				})
			}
		}
		return 0
	}))

	// feed.on(hookName, fn)
	L.SetField(feedMod, "on", L.NewFunction(func(L *lua.LState) int {
		hookName := L.CheckString(1)
		fn := L.CheckFunction(2)
		p.hooks[hookName] = append(p.hooks[hookName], fn)
		return 0
	}))

	// feed.notify(msg)
	L.SetField(feedMod, "notify", L.NewFunction(func(L *lua.LState) int {
		msg := L.CheckString(1)
		if mgr.deps.OnNotify != nil {
			mgr.deps.OnNotify(msg)
		}
		return 0
	}))

	// feed.current_entry()
	L.SetField(feedMod, "current_entry", L.NewFunction(func(L *lua.LState) int {
		if mgr.deps.GetCurrentEntry != nil {
			entry := mgr.deps.GetCurrentEntry()
			if entry != nil {
				tbl := L.NewTable()
				L.SetField(tbl, "title", lua.LString(entry["title"]))
				L.SetField(tbl, "url", lua.LString(entry["url"]))
				L.SetField(tbl, "author", lua.LString(entry["author"]))
				L.Push(tbl)
				return 1
			}
		}
		L.Push(lua.LNil)
		return 1
	}))

	// feed.current_feed()
	L.SetField(feedMod, "current_feed", L.NewFunction(func(L *lua.LState) int {
		if mgr.deps.GetCurrentFeed != nil {
			feed := mgr.deps.GetCurrentFeed()
			if feed != nil {
				tbl := L.NewTable()
				L.SetField(tbl, "title", lua.LString(feed["title"]))
				L.SetField(tbl, "url", lua.LString(feed["url"]))
				L.Push(tbl)
				return 1
			}
		}
		L.Push(lua.LNil)
		return 1
	}))

	// feed.config sub-table
	configMod := L.NewTable()
	L.SetField(configMod, "get", L.NewFunction(func(L *lua.LState) int {
		key := L.CheckString(1)
		val := mgr.deps.GetConfig(p.name, key)
		L.Push(lua.LString(val))
		return 1
	}))
	L.SetField(configMod, "set", L.NewFunction(func(L *lua.LState) int {
		key := L.CheckString(1)
		val := L.CheckString(2)
		mgr.deps.SetConfig(p.name, key, val)
		return 0
	}))
	L.SetField(feedMod, "config", configMod)

	// feed.http sub-table
	httpMod := L.NewTable()
	L.SetField(httpMod, "get", L.NewFunction(func(L *lua.LState) int {
		if !p.rateLimiter.Allow() {
			L.ArgError(1, "rate limit exceeded")
			return 0
		}
		url := L.CheckString(1)
		body, err := mgr.httpGet(url)
		if err != nil {
			L.Push(lua.LNil)
			L.Push(lua.LString(err.Error()))
			return 2
		}
		L.Push(lua.LString(body))
		L.Push(lua.LNil)
		return 2
	}))
	L.SetField(httpMod, "post", L.NewFunction(func(L *lua.LState) int {
		if !p.rateLimiter.Allow() {
			L.ArgError(1, "rate limit exceeded")
			return 0
		}
		url := L.CheckString(1)
		payload := L.CheckString(2)
		body, err := mgr.httpPost(url, payload)
		if err != nil {
			L.Push(lua.LNil)
			L.Push(lua.LString(err.Error()))
			return 2
		}
		L.Push(lua.LString(body))
		L.Push(lua.LNil)
		return 2
	}))
	L.SetField(feedMod, "http", httpMod)

	// feed.exec(cmd, args)
	L.SetField(feedMod, "exec", L.NewFunction(func(L *lua.LState) int {
		cmdName := L.CheckString(1)
		allowed := false
		for _, a := range mgr.deps.ExecAllowlist {
			if a == cmdName {
				allowed = true
				break
			}
		}
		if !allowed {
			L.ArgError(1, "command not in exec_allowlist: "+cmdName)
			return 0
		}
		var args []string
		if tbl := L.OptTable(2, nil); tbl != nil {
			tbl.ForEach(func(_, val lua.LValue) {
				args = append(args, val.String())
			})
		}
		output, err := mgr.execCommand(cmdName, args)
		if err != nil {
			L.Push(lua.LNil)
			L.Push(lua.LString(err.Error()))
			return 2
		}
		L.Push(lua.LString(output))
		L.Push(lua.LNil)
		return 2
	}))

	L.SetGlobal("feed", feedMod)
}
```

- [ ] **Step 5: Write the plugin manager**

```go
// internal/plugin/manager.go
package plugin

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	lua "github.com/yuin/gopher-lua"
)

type ManagerDeps struct {
	PluginDir       string
	ExecAllowlist   []string
	HTTPRateLimit   int
	OnNotify        func(msg string)
	GetConfig       func(pluginName, key string) string
	SetConfig       func(pluginName, key, value string)
	GetCurrentEntry func() map[string]string
	GetCurrentFeed  func() map[string]string
}

type loadedPlugin struct {
	name        string
	dir         string
	state       *lua.LState
	hooks       map[string][]*lua.LFunction
	commands    []string
	rateLimiter *RateLimiter
}

type Manager struct {
	deps    ManagerDeps
	plugins []*loadedPlugin
	client  *http.Client
}

func NewManager(deps ManagerDeps) (*Manager, error) {
	mgr := &Manager{
		deps: deps,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}

	if deps.PluginDir == "" {
		return mgr, nil
	}

	entries, err := os.ReadDir(deps.PluginDir)
	if err != nil {
		if os.IsNotExist(err) {
			return mgr, nil
		}
		return nil, fmt.Errorf("read plugin dir: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pluginFile := filepath.Join(deps.PluginDir, entry.Name(), "plugin.lua")
		if _, err := os.Stat(pluginFile); err != nil {
			continue
		}

		p, err := mgr.loadPlugin(pluginFile, entry.Name())
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to load plugin %s: %v\n", entry.Name(), err)
			continue
		}
		mgr.plugins = append(mgr.plugins, p)
	}

	return mgr, nil
}

func (mgr *Manager) loadPlugin(path, dirName string) (*loadedPlugin, error) {
	L := lua.NewState(lua.Options{SkipOpenLibs: false})

	p := &loadedPlugin{
		name:        dirName,
		dir:         filepath.Dir(path),
		state:       L,
		hooks:       make(map[string][]*lua.LFunction),
		rateLimiter: NewRateLimiter(mgr.deps.HTTPRateLimit),
	}

	p.registerAPI(L, mgr)

	if err := L.DoFile(path); err != nil {
		L.Close()
		return nil, fmt.Errorf("execute %s: %w", path, err)
	}

	return p, nil
}

func (mgr *Manager) Close() {
	for _, p := range mgr.plugins {
		p.state.Close()
	}
}

func (mgr *Manager) Dispatch(hookName string, data map[string]any) {
	for _, p := range mgr.plugins {
		fns, ok := p.hooks[hookName]
		if !ok {
			continue
		}
		for _, fn := range fns {
			tbl := p.state.NewTable()
			for k, v := range data {
				p.state.SetField(tbl, k, lua.LString(fmt.Sprint(v)))
			}
			if err := p.state.CallByParam(lua.P{Fn: fn, NRet: 0, Protect: true}, tbl); err != nil {
				fmt.Fprintf(os.Stderr, "plugin %s hook %s error: %v\n", p.name, hookName, err)
			}
		}
	}
}

func (mgr *Manager) DispatchCommand(name string, args []string) {
	for _, p := range mgr.plugins {
		for _, cmd := range p.commands {
			if cmd == name {
				fns, ok := p.hooks["on_command"]
				if !ok {
					continue
				}
				argsTbl := p.state.NewTable()
				for _, a := range args {
					argsTbl.Append(lua.LString(a))
				}
				for _, fn := range fns {
					if err := p.state.CallByParam(lua.P{Fn: fn, NRet: 0, Protect: true}, lua.LString(name), argsTbl); err != nil {
						fmt.Fprintf(os.Stderr, "plugin %s command %s error: %v\n", p.name, name, err)
					}
				}
			}
		}
	}
}

func (mgr *Manager) httpGet(url string) (string, error) {
	if !strings.HasPrefix(url, "https://") {
		return "", fmt.Errorf("only HTTPS URLs allowed")
	}
	resp, err := mgr.client.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return string(body), err
}

func (mgr *Manager) httpPost(url, payload string) (string, error) {
	if !strings.HasPrefix(url, "https://") {
		return "", fmt.Errorf("only HTTPS URLs allowed")
	}
	resp, err := mgr.client.Post(url, "application/json", strings.NewReader(payload))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return string(body), err
}

func (mgr *Manager) execCommand(name string, args []string) (string, error) {
	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()
	return string(output), err
}
```

- [ ] **Step 6: Run tests to verify they pass**

Run: `go test ./internal/plugin/ -v -count=1`
Expected: both tests PASS

- [ ] **Step 7: Commit**

```bash
git add internal/plugin/
git commit -m "feat: Lua plugin system with hook dispatch, API surface, and sandboxing"
```

---

### Task 17: CLI Subcommands

**Files:**
- Create: `cmd/add.go`
- Create: `cmd/remove.go`
- Create: `cmd/list.go`
- Create: `cmd/refresh.go`

- [ ] **Step 1: Write the add command**

```go
// cmd/add.go
package cmd

import (
	"fmt"

	"github.com/EwanGreer/feed/internal/config"
	"github.com/EwanGreer/feed/internal/fetcher"
	"github.com/EwanGreer/feed/internal/store"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <url>",
	Short: "Add a feed subscription",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		s, err := store.NewSQLite(cfg.DBPath)
		if err != nil {
			return err
		}
		defer s.Close()

		f := fetcher.New(cfg.UserAgent)
		result, err := f.Fetch(args[0], "", "")
		if err != nil {
			return fmt.Errorf("failed to fetch feed: %w", err)
		}

		feed, err := s.CreateFeed(
			args[0], result.Title, result.SiteURL, result.Description,
			int(cfg.DefaultFetchInterval.Seconds()),
		)
		if err != nil {
			return fmt.Errorf("failed to add feed: %w", err)
		}

		for _, e := range result.Entries {
			_, _ = s.CreateEntry(feed.ID, e.GUID, e.URL, e.Title, e.Author, e.Summary, e.Content, e.PublishedAt)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Added: %s (%d entries)\n", feed.Title, len(result.Entries))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
```

- [ ] **Step 2: Write the remove command**

```go
// cmd/remove.go
package cmd

import (
	"fmt"

	"github.com/EwanGreer/feed/internal/config"
	"github.com/EwanGreer/feed/internal/store"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:   "remove <url>",
	Short: "Remove a feed subscription",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		s, err := store.NewSQLite(cfg.DBPath)
		if err != nil {
			return err
		}
		defer s.Close()

		feed, err := s.GetFeedByURL(args[0])
		if err != nil {
			return fmt.Errorf("feed not found: %s", args[0])
		}

		if err := s.DeleteFeed(feed.ID); err != nil {
			return fmt.Errorf("failed to remove: %w", err)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Removed: %s\n", feed.Title)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
}
```

- [ ] **Step 3: Write the list command**

```go
// cmd/list.go
package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/EwanGreer/feed/internal/config"
	"github.com/EwanGreer/feed/internal/store"
	"github.com/spf13/cobra"
)

var listJSON bool

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all feed subscriptions",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		s, err := store.NewSQLite(cfg.DBPath)
		if err != nil {
			return err
		}
		defer s.Close()

		feeds, err := s.ListFeeds()
		if err != nil {
			return err
		}

		if listJSON {
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			return enc.Encode(feeds)
		}

		if len(feeds) == 0 {
			fmt.Fprintln(cmd.OutOrStdout(), "No feeds. Use 'feed add <url>' to subscribe.")
			return nil
		}

		for _, f := range feeds {
			unread, _ := s.UnreadCount(f.ID)
			fmt.Fprintf(cmd.OutOrStdout(), "%-40s %s (%d unread)\n", f.Title, f.URL, unread)
		}
		return nil
	},
}

func init() {
	listCmd.Flags().BoolVar(&listJSON, "json", false, "output as JSON")
	rootCmd.AddCommand(listCmd)
}
```

- [ ] **Step 4: Write the refresh command**

```go
// cmd/refresh.go
package cmd

import (
	"fmt"

	"github.com/EwanGreer/feed/internal/config"
	"github.com/EwanGreer/feed/internal/fetcher"
	"github.com/EwanGreer/feed/internal/store"
	"github.com/spf13/cobra"
)

var refreshCmd = &cobra.Command{
	Use:   "refresh",
	Short: "Fetch all feeds (one-shot, no TUI)",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		s, err := store.NewSQLite(cfg.DBPath)
		if err != nil {
			return err
		}
		defer s.Close()

		feeds, err := s.ListFeeds()
		if err != nil {
			return err
		}

		f := fetcher.New(cfg.UserAgent)

		for _, feed := range feeds {
			result, err := f.Fetch(feed.URL, feed.ETag, feed.LastModified)
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "Error fetching %s: %v\n", feed.Title, err)
				continue
			}
			if result.NotModified {
				fmt.Fprintf(cmd.OutOrStdout(), "%s: not modified\n", feed.Title)
				continue
			}

			var newCount int
			for _, e := range result.Entries {
				entry, _ := s.CreateEntry(feed.ID, e.GUID, e.URL, e.Title, e.Author, e.Summary, e.Content, e.PublishedAt)
				if entry != nil {
					newCount++
				}
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s: %d new entries\n", feed.Title, newCount)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(refreshCmd)
}
```

- [ ] **Step 5: Verify build**

Run: `go build -o /dev/null .`
Expected: clean build

- [ ] **Step 6: Commit**

```bash
git add cmd/add.go cmd/remove.go cmd/list.go cmd/refresh.go
git commit -m "feat: CLI subcommands — add, remove, list, refresh"
```

---

### Task 18: Wire Root Command to TUI

**Files:**
- Modify: `cmd/root.go`

- [ ] **Step 1: Update root command to launch TUI**

```go
// cmd/root.go
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/EwanGreer/feed/internal/config"
	"github.com/EwanGreer/feed/internal/fetcher"
	"github.com/EwanGreer/feed/internal/plugin"
	"github.com/EwanGreer/feed/internal/store"
	"github.com/EwanGreer/feed/internal/tui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var rootCmd = &cobra.Command{
	Use:   "feed",
	Short: "Terminal RSS feed reader",
	RunE:  runTUI,
}

func init() {
	rootCmd.PersistentFlags().String("db", "", "path to SQLite database")
	rootCmd.PersistentFlags().Duration("interval", 0, "default fetch interval (e.g. 30m, 1h)")

	_ = viper.BindPFlag("db_path", rootCmd.PersistentFlags().Lookup("db"))
	_ = viper.BindPFlag("default_fetch_interval", rootCmd.PersistentFlags().Lookup("interval"))
}

func Execute() error {
	return rootCmd.Execute()
}

func runTUI(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}

	s, err := store.NewSQLite(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer s.Close()

	f := fetcher.New(cfg.UserAgent)

	pluginMgr, err := plugin.NewManager(plugin.ManagerDeps{
		PluginDir:     cfg.PluginDir,
		ExecAllowlist: cfg.ExecAllowlist,
		HTTPRateLimit: cfg.HTTPRateLimit,
		GetConfig:     func(p, k string) string { v, _ := s.GetPluginConfig(p, k); return v },
		SetConfig:     func(p, k, v string) { _ = s.SetPluginConfig(p, k, v) },
	})
	if err != nil {
		return fmt.Errorf("init plugins: %w", err)
	}
	defer pluginMgr.Close()

	app := tui.NewApp(tui.AppDeps{
		Config:  cfg,
		Store:   s,
		Fetcher: f,
		OnPluginCommand: func(name string, args []string) {
			pluginMgr.DispatchCommand(name, args)
		},
	})

	p := tea.NewProgram(app, tea.WithAltScreen())
	_, err = p.Run()
	return err
}
```

- [ ] **Step 2: Verify build**

Run: `go build -o /dev/null .`
Expected: clean build

- [ ] **Step 3: Commit**

```bash
git add cmd/root.go
git commit -m "feat: wire root command to launch TUI with store, fetcher, and plugin manager"
```

---

### Task 19: Integration Smoke Test

**Files:** (no new files — manual verification)

- [ ] **Step 1: Build the binary**

Run: `go build -o ./feed .`
Expected: clean build, binary created

- [ ] **Step 2: Run all tests**

Run: `go test ./... -v -count=1`
Expected: all tests PASS

- [ ] **Step 3: Test CLI subcommands**

```bash
./feed list
./feed add https://go.dev/blog/feed.atom
./feed list
./feed refresh
./feed list
```

Expected: feeds are added, listed, and refreshed without errors

- [ ] **Step 4: Launch TUI**

Run: `./feed`
Expected: TUI launches in alt screen, shows the added feed with entries, j/k navigation works, Enter opens entries, Esc goes back, q quits

- [ ] **Step 5: Clean up binary**

```bash
rm ./feed
```

- [ ] **Step 6: Commit any fixups**

If any issues were found and fixed during smoke testing, commit those fixes.

```bash
git add -A
git commit -m "fix: smoke test fixups"
```

# Feed: Terminal RSS Reader — Design Spec

**Date:** 2026-05-21
**Module:** github.com/EwanGreer/feed
**Go version:** 1.26.3

## Overview

A terminal RSS/Atom feed reader built in Go. Full-screen Bubble Tea TUI with vim-style navigation, built-in article rendering, background polling, Lua plugin system, and TOML configuration with CLI flag overrides. General-purpose reader for tech blogs, news, research, and curation.

## Core Dependencies

| Library | Purpose |
|---|---|
| `charmbracelet/bubbletea` | TUI framework (Elm architecture) |
| `charmbracelet/lipgloss` | Terminal styling |
| `charmbracelet/glamour` | Markdown → ANSI rendering |
| `mmcdole/gofeed` | RSS/Atom feed parsing |
| `modernc.org/sqlite` | SQLite driver (pure Go, no CGO) |
| `yuin/gopher-lua` | Embedded Lua VM for plugins |
| `JohannesKaufmann/html-to-markdown` | HTML → Markdown conversion |
| `spf13/cobra` | CLI command framework |
| `spf13/viper` | Configuration management |

## Data Model

Four tables in SQLite:

### feeds

| Column | Type | Constraints |
|---|---|---|
| id | INTEGER | PRIMARY KEY |
| url | TEXT | UNIQUE NOT NULL |
| title | TEXT | |
| site_url | TEXT | |
| description | TEXT | |
| last_fetched_at | DATETIME | |
| etag | TEXT | |
| last_modified | TEXT | |
| fetch_interval_seconds | INTEGER | DEFAULT 3600 |
| created_at | DATETIME | NOT NULL |

### entries

| Column | Type | Constraints |
|---|---|---|
| id | INTEGER | PRIMARY KEY |
| feed_id | INTEGER | FK → feeds.id ON DELETE CASCADE |
| guid | TEXT | NOT NULL |
| url | TEXT | |
| title | TEXT | |
| author | TEXT | |
| summary | TEXT | |
| content | TEXT | |
| published_at | DATETIME | |
| fetched_at | DATETIME | NOT NULL |

UNIQUE constraint on `(feed_id, guid)` for deduplication. When a feed has no GUID, generate one by hashing `url + title + published_at`.

### read_state

| Column | Type | Constraints |
|---|---|---|
| entry_id | INTEGER | FK → entries.id ON DELETE CASCADE, UNIQUE |
| read_at | DATETIME | NOT NULL |

Separate table rather than a column on entries — enables fast unread count queries and bulk mark-as-read without touching the entries table.

### plugin_config

| Column | Type | Constraints |
|---|---|---|
| id | INTEGER | PRIMARY KEY |
| plugin_name | TEXT | NOT NULL |
| key | TEXT | NOT NULL |
| value | TEXT | |

UNIQUE on `(plugin_name, key)`.

## Architecture

Monolithic Bubble Tea application with composable models. All communication between TUI and backend layers uses Bubble Tea's Cmd/Msg system.

### Package Structure

```
feed/
├── cmd/
│   └── root.go              # Cobra CLI: root, add, remove, list, refresh
├── internal/
│   ├── config/
│   │   └── config.go        # TOML parsing, defaults, CLI flag merging
│   ├── store/
│   │   ├── store.go         # Store interface
│   │   ├── sqlite.go        # SQLite implementation
│   │   └── migrations.go    # Schema migrations
│   ├── fetcher/
│   │   ├── fetcher.go       # Feed fetching, HTTP with ETag/Last-Modified
│   │   └── scheduler.go     # Background polling scheduler
│   ├── tui/
│   │   ├── app.go           # Top-level Bubble Tea model, view routing
│   │   ├── feedlist.go      # Feed list view
│   │   ├── entrylist.go     # Entry list view
│   │   ├── reader.go        # Article reader/pager view
│   │   ├── statusbar.go     # Status bar component
│   │   ├── help.go          # Help overlay
│   │   ├── command.go       # Command mode (: prefix)
│   │   ├── keys.go          # Keybinding definitions
│   │   ├── styles.go        # Lip Gloss style definitions
│   │   └── messages.go      # All Tea.Msg types
│   ├── render/
│   │   └── render.go        # HTML → Markdown → ANSI pipeline
│   └── plugin/
│       ├── manager.go       # Plugin lifecycle, loading, hook dispatch
│       ├── api.go           # Go API surface exposed to Lua
│       └── sandbox.go       # Lua VM sandboxing, rate limiting
├── main.go                  # Entrypoint
├── go.mod
└── go.sum
```

### Component Diagram

```
┌─────────────────────────────────────────────────────────┐
│                    main.go (CLI)                        │
│              cobra flags + config loading                │
└──────────────────────┬──────────────────────────────────┘
                       │
                       ▼
┌─────────────────────────────────────────────────────────┐
│                   App Model (TUI)                       │
│            Bubble Tea top-level program                  │
│                                                         │
│  ┌──────────┐  ┌──────────────┐  ┌──────────────────┐  │
│  │ FeedList  │  │ EntryList    │  │ Reader (Pager)   │  │
│  │  Model    │◄─┤  Model       │◄─┤  Model           │  │
│  └──────────┘  └──────────────┘  └──────────────────┘  │
│       ▲              ▲                    ▲              │
│       │              │                    │              │
│  ┌────┴──────────────┴────────────────────┴──────────┐  │
│  │              Message Bus (Tea.Cmd/Msg)             │  │
│  └───────────────────┬───────────────────────────────┘  │
└──────────────────────┼──────────────────────────────────┘
                       │
          ┌────────────┼────────────┐
          ▼            ▼            ▼
┌──────────────┐ ┌──────────┐ ┌──────────────┐
│   Store      │ │ Fetcher  │ │ Plugin Mgr   │
│  (SQLite)    │ │ (gofeed) │ │ (gopher-lua) │
└──────────────┘ └──────────┘ └──────────────┘
```

## TUI Layout & Navigation

### Layout: Full-screen swap

Each view takes the entire terminal. Enter drills in, Esc goes back. Three screens:

1. **FeedList** — all subscribed feeds with unread counts
2. **EntryList** — entries for the selected feed
3. **Reader** — rendered article content in a scrollable pager

### Navigation Flow

```
FeedList ──Enter──▶ EntryList ──Enter──▶ Reader
   ◀──Esc/q──          ◀──Esc──           │
                                    n/p: next/prev entry
```

### View States

**FeedList** — states: `normal`, `filter`, `adding`

| Mode | Key | Action |
|---|---|---|
| normal | j/k | Navigate up/down |
| normal | Enter | Open feed → EntryList |
| normal | r | Refresh selected feed |
| normal | R | Refresh all feeds |
| normal | a | Enter adding mode (prompt for URL) |
| normal | d | Delete selected feed (confirmation prompt) |
| normal | / | Enter filter mode |
| normal | q | Quit application |
| filter | typing | Filter feeds by name |
| filter | Esc | Return to normal |
| adding | typing | Enter feed URL |
| adding | Enter | Confirm add |
| adding | Esc | Cancel |

**EntryList** — states: `normal`, `search`

| Mode | Key | Action |
|---|---|---|
| normal | j/k | Navigate up/down |
| normal | Enter | Open entry → Reader |
| normal | m | Toggle read/unread |
| normal | M | Mark all read |
| normal | / | Enter search mode |
| normal | Esc | Back to FeedList |
| search | typing | Search entries |
| search | Esc | Return to normal |

**Reader** — state: `normal`

| Key | Action |
|---|---|
| j/k | Scroll content |
| n/p | Next/previous entry |
| o | Open in external browser |
| Esc | Back to EntryList |

**Global keybindings** (all views):

| Key | Action |
|---|---|
| ? | Help overlay |
| : | Command mode (plugin commands) |

## Fetcher & Polling

### Background Polling

A fetcher goroutine starts with the app and runs a ticker-based scheduler. Each feed has its own `fetch_interval_seconds` (default from config). On each tick, the scheduler checks which feeds are due and fetches them concurrently via a bounded worker pool.

### HTTP Behavior

- **Conditional requests**: Store `etag` and `last_modified` per feed. Send `If-None-Match` / `If-Modified-Since` headers. On 304, skip parsing.
- **Backoff on failure**: Double the interval on error (cap at 1 hour). Reset on success.
- **Worker pool**: Default 5 concurrent fetches (configurable). Prevents hammering during bulk refresh.
- **User-Agent**: `feed/1.0 (+https://github.com/EwanGreer/feed)`

### Deduplication

UNIQUE constraint on `(feed_id, guid)` at the database level. For feeds without GUIDs, generate a synthetic GUID by hashing `url + title + published_at`.

### TUI Messages

The fetcher communicates with the TUI exclusively through typed messages:

- `FetchStartedMsg{feedID}` — TUI shows spinner on that feed
- `FetchCompletedMsg{feedID, newEntries}` — TUI updates list, bumps unread count
- `FetchErrorMsg{feedID, err}` — TUI shows error in status bar

## HTML Rendering Pipeline

```
Entry.content (HTML)
  → html-to-markdown      → Markdown string
  → glamour (Charm)        → ANSI-styled terminal output
  → Bubble Tea viewport    → Scrollable pager
```

### Edge Cases

- **Images**: Render as `[image: alt text]` with URL below
- **Code blocks**: glamour renders with syntax highlighting via chroma
- **Links**: Inline as `text (url)`
- **Empty content**: Fall back to `summary`. If neither exists, show title + "Open in browser to read."
- **Width**: Wrap to `reader_max_width` (default 80), centered if terminal is wider

### Article Header

```
Title (bold, highlighted)
Feed Name · relative time · URL
────────────────────────────────
```

## Plugin System

### Plugin Structure

```
~/.config/feed/plugins/
├── save-to-pocket/
│   ├── plugin.lua      # entrypoint
│   └── config.toml     # plugin-specific config (optional)
├── notify-desktop/
│   └── plugin.lua
```

### Hook Points

| Hook | Fires when | Use case |
|---|---|---|
| `on_new_entries(feed, entries)` | New entries fetched | Notifications, auto-tagging |
| `on_entry_read(entry)` | User opens an entry | Tracking, analytics |
| `on_command(name, args)` | User types `:command` | Custom actions |
| `on_feed_added(feed)` | Feed added | Auto-categorization |
| `on_feed_removed(feed)` | Feed removed | Cleanup |

### Lua API Surface

```lua
-- Registration
feed.register({
  name = "plugin-name",
  version = "1.0",
  commands = { "cmd-name" }
})

-- Hook registration
feed.on("hook_name", function(...) end)

-- Context
feed.current_entry()       -- active entry in reader
feed.current_feed()        -- active feed

-- Output
feed.notify(msg)           -- status bar message

-- Network (sandboxed, HTTPS only, rate-limited)
feed.http.get(url, opts)
feed.http.post(url, body)

-- Config (plugin-scoped, stored in plugin_config table)
feed.config.get(key)
feed.config.set(key, val)

-- Exec (allowlisted commands only)
feed.exec(cmd, args)
```

### Sandboxing

- Each plugin runs in an isolated Lua state via gopher-lua
- `feed.*` API is the only bridge to Go — no raw filesystem or network access
- `feed.http` restricted to HTTPS, rate-limited per plugin (configurable, default 10 req/min)
- `feed.exec` only runs commands from `exec_allowlist` in main config

## Configuration

### Config File

Location: `~/.config/feed/config.toml`

```toml
# General
default_fetch_interval = "1h"
max_concurrent_fetches = 5
user_agent = "feed/1.0 (+https://github.com/EwanGreer/feed)"

# Database
db_path = "~/.local/share/feed/feed.db"

# Reader
reader_max_width = 80
open_browser_cmd = "xdg-open"

# Plugin
plugin_dir = "~/.config/feed/plugins"
exec_allowlist = ["xdg-open", "open", "pbcopy", "xclip"]
http_rate_limit = 10

# Keybindings (overrides)
[keys]
quit = "q"
refresh = "r"
refresh_all = "R"
open_browser = "o"
mark_read = "m"
mark_all_read = "M"
help = "?"
command = ":"
search = "/"
```

### CLI Commands

```
feed                          # launch TUI
feed --db /path/to/feed.db    # override db path
feed --interval 30m           # override fetch interval
feed add <url>                # add a feed (headless)
feed remove <url>             # remove a feed (headless)
feed list                     # list feeds (JSON or table)
feed refresh                  # one-shot fetch all (headless)
```

### Resolution Order

CLI flags > config file > built-in defaults. Managed by Viper.

Headless subcommands (`add`, `remove`, `list`, `refresh`) operate directly on the database without launching the TUI — useful for scripting and automation.

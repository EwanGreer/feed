# feed

A terminal RSS/Atom reader with a TUI, built in Go.

![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-blue)

## Features

- Full-screen terminal UI with vim-style navigation (powered by [Bubble Tea](https://github.com/charmbracelet/bubbletea))
- Three-pane layout: feed list, entry list, and article reader
- Markdown-rendered article content with [Glamour](https://github.com/charmbracelet/glamour)
- Background feed scheduling with conditional fetch (ETag/Last-Modified)
- CLI subcommands for headless usage (`add`, `remove`, `list`, `refresh`)
- Lua plugin system with sandboxed execution, hook dispatch, and HTTP/exec APIs
- SQLite storage with zero external dependencies
- TOML configuration with sensible defaults

## Install

```sh
go install github.com/EwanGreer/feed@latest
```

Or build from source:

```sh
git clone https://github.com/ewangreer/feed.git
cd feed
go build -o feed .
```

## Usage

Launch the TUI:

```sh
feed
```

Manage feeds from the command line:

```sh
feed add https://example.com/feed.xml
feed list
feed list --json
feed remove https://example.com/feed.xml
feed refresh
```

### Keybindings

| Key | Action |
|-----|--------|
| `j/k` or `arrows` | Navigate |
| `enter` | Open feed / entry |
| `esc` | Go back |
| `r` | Refresh current feed |
| `R` | Refresh all feeds |
| `m` | Toggle read/unread |
| `M` | Mark all read |
| `o` | Open in browser |
| `a` | Add feed |
| `d` | Delete feed |
| `/` | Search / filter |
| `:` | Command mode |
| `?` | Help |
| `q` | Quit |

## Configuration

Config is read from `~/.config/feed/config.toml`:

```toml
default_fetch_interval = "1h"
max_concurrent_fetches = 5
reader_max_width = 80
open_browser_cmd = "xdg-open"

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

The database defaults to `~/.local/share/feed/feed.db` and can be overridden with `--db` or the `db_path` config key.

## Plugins

Feed supports Lua plugins placed in `~/.config/feed/plugins/`. Each plugin lives in its own directory and can register hooks and commands. Plugins run in a sandbox with controlled access to HTTP requests and shell execution via an allowlist.

## Flags

```
--db <path>        Path to SQLite database
--interval <dur>   Default fetch interval (e.g. 30m, 1h)
--debug <file>     Write debug log to file
```

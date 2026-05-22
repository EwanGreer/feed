# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

`feed` is a terminal RSS/Atom reader built in Go. It provides a Bubble Tea TUI for browsing feeds and reading articles, with CLI subcommands for feed management and a Lua plugin system.

## Build & Run

```bash
go build -o feed .
go run . --debug=debug.log    # run TUI with debug logging
go test ./...                 # all tests
go test ./internal/store/     # single package
go test -run TestName ./internal/store/  # single test
```

No Makefile, no linter config, no CI pipeline yet.

## Architecture

**Entrypoint:** `main.go` → `cmd.Execute()` → cobra root command launches the TUI (`runTUI`).

**CLI layer** (`cmd/`): Cobra commands — `add`, `remove`, `list`, `refresh` plus the root command which starts the TUI. Persistent flags `--db` and `--interval` are bound to viper.

**TUI** (`internal/tui/`): Bubble Tea app with three views navigated as a stack: `FeedList → EntryList → Reader`. The `App` struct in `app.go` is the top-level model that owns all sub-components and routes messages. TUI components communicate via typed messages defined in `messages.go`. Key bindings are in `keys.go` and configurable via config.

**Store** (`internal/store/`): `Store` interface with a single `SQLiteStore` implementation using `modernc.org/sqlite` (pure Go, no CGO). Schema migrations are version-tracked via `PRAGMA user_version` in `migrations.go`. Read state is a separate `read_state` table (not a column on entries). Entries are deduplicated by `(feed_id, guid)` using `INSERT OR IGNORE`.

**Fetcher** (`internal/fetcher/`): HTTP client wrapping `gofeed` parser. Supports conditional requests via ETag/If-Modified-Since. Generates synthetic GUIDs (sha256) when feeds don't provide them. `Scheduler` handles periodic background fetching.

**Render** (`internal/render/`): HTML → Markdown (via `html-to-markdown`) → terminal output (via `glamour`). `render.Init()` must be called before `tea.NewProgram()` to detect terminal background color.

**Plugin system** (`internal/plugin/`): Lua plugins loaded from `~/.config/feed/plugins/<name>/plugin.lua`. Plugins register hooks and commands via a sandboxed API (`api.go`). The sandbox (`sandbox.go`) restricts filesystem access, allows only HTTPS, and rate-limits HTTP calls. Exec is restricted to an allowlist.

**Config** (`internal/config/`): Viper-based, reads TOML from `~/.config/feed/config.toml`. Defaults are set in code. Key bindings are configurable under `[keys]`.

**Debug** (`internal/debug/`): Conditional file logger enabled via `--debug` flag. Includes `debug.Timer()` for performance tracing.

## Key Conventions

- Dependencies are injected via `*Deps` structs (e.g., `AppDeps`, `ManagerDeps`).
- The `Store` interface is the only database abstraction — all SQL lives in `sqlite.go`.
- TUI state changes flow through Bubble Tea messages, not direct mutation.
- The database path defaults to `~/.local/share/feed/feed.db`.

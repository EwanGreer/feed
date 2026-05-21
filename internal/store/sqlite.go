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
		`SELECT id, url, title, site_url, description, last_fetched_at, etag, last_modified, fetch_interval_seconds, created_at FROM feeds WHERE id = ?`, id,
	).Scan(&f.ID, &f.URL, &f.Title, &f.SiteURL, &f.Description, &f.LastFetchedAt, &f.ETag, &f.LastModified, &f.FetchIntervalSeconds, &f.CreatedAt)
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (s *SQLiteStore) GetFeedByURL(url string) (*Feed, error) {
	f := &Feed{}
	err := s.db.QueryRow(
		`SELECT id, url, title, site_url, description, last_fetched_at, etag, last_modified, fetch_interval_seconds, created_at FROM feeds WHERE url = ?`, url,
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

func (s *SQLiteStore) CreateEntry(feedID int64, guid, url, title, author, summary, content string, publishedAt *time.Time) (*Entry, error) {
	res, err := s.db.Exec(
		`INSERT OR IGNORE INTO entries (feed_id, guid, url, title, author, summary, content, published_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		feedID, guid, url, title, author, summary, content, publishedAt,
	)
	if err != nil {
		return nil, err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return nil, nil
	}
	id, _ := res.LastInsertId()
	return s.GetEntry(id)
}

func (s *SQLiteStore) ListEntries(feedID int64) ([]Entry, error) {
	rows, err := s.db.Query(
		`SELECT e.id, e.feed_id, e.guid, e.url, e.title, e.author, e.summary, e.content, e.published_at, e.fetched_at,
		        CASE WHEN r.entry_id IS NOT NULL THEN 1 ELSE 0 END as read
		 FROM entries e
		 LEFT JOIN read_state r ON e.id = r.entry_id
		 WHERE e.feed_id = ?
		 ORDER BY COALESCE(e.published_at, e.fetched_at) DESC`, feedID,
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
		 WHERE e.id = ?`, id,
	).Scan(&e.ID, &e.FeedID, &e.GUID, &e.URL, &e.Title, &e.Author, &e.Summary, &e.Content, &e.PublishedAt, &e.FetchedAt, &e.Read)
	if err != nil {
		return nil, err
	}
	return e, nil
}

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
		`INSERT OR IGNORE INTO read_state (entry_id) SELECT id FROM entries WHERE feed_id = ?`, feedID,
	)
	return err
}

func (s *SQLiteStore) UnreadCount(feedID int64) (int, error) {
	var count int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM entries e WHERE e.feed_id = ? AND NOT EXISTS (SELECT 1 FROM read_state r WHERE r.entry_id = e.id)`, feedID,
	).Scan(&count)
	return count, err
}

func (s *SQLiteStore) GetPluginConfig(pluginName, key string) (string, error) {
	var value string
	err := s.db.QueryRow(
		`SELECT value FROM plugin_config WHERE plugin_name = ? AND key = ?`, pluginName, key,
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

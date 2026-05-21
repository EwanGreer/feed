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
	assert.Nil(t, e2)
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

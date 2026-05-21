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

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
	Title        string
	SiteURL      string
	Description  string
	Entries      []FetchedEntry
	ETag         string
	LastModified string
	NotModified  bool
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
		client:    &http.Client{Timeout: 30 * time.Second},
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

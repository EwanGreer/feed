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
	assert.Contains(t, output, "open in browser")
}

func TestRenderArticleHeader(t *testing.T) {
	published := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC)
	header := render.ArticleHeader("My Post", "Go Blog", "https://example.com/post", &published)
	assert.Contains(t, header, "My Post")
	assert.Contains(t, header, "Go Blog")
	assert.Contains(t, header, "https://example.com/post")
}

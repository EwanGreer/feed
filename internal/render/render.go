package render

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/glamour"
	htmltomd "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/muesli/termenv"

	"github.com/EwanGreer/feed/internal/debug"
)

var cachedStyleName = "dark"

// Init detects the terminal background color before Bubble Tea takes over.
// Must be called before tea.NewProgram().Run().
func Init() {
	if termenv.HasDarkBackground() {
		cachedStyleName = "dark"
	} else {
		cachedStyleName = "light"
	}
	debug.Log("render.Init: detected style=%s", cachedStyleName)
}

func newRenderer(maxWidth int) (*glamour.TermRenderer, error) {
	return glamour.NewTermRenderer(
		glamour.WithStylePath(cachedStyleName),
		glamour.WithWordWrap(maxWidth),
	)
}

func HTML(htmlContent string, maxWidth int) (string, error) {
	done := debug.Timer(fmt.Sprintf("render.HTML (%d bytes, width=%d)", len(htmlContent), maxWidth))
	defer done()

	t0 := time.Now()
	md, err := htmltomd.ConvertString(htmlContent)
	if err != nil {
		return htmlContent, nil
	}
	debug.Log("  html-to-md: %v (%d bytes -> %d bytes)", time.Since(t0), len(htmlContent), len(md))

	t1 := time.Now()
	renderer, err := newRenderer(maxWidth)
	if err != nil {
		return md, nil
	}
	debug.Log("  glamour init: %v", time.Since(t1))

	t2 := time.Now()
	out, err := renderer.Render(md)
	if err != nil {
		return md, nil
	}
	debug.Log("  glamour render: %v (%d bytes -> %d bytes)", time.Since(t2), len(md), len(out))

	return out, nil
}

func Markdown(mdContent string, maxWidth int) (string, error) {
	renderer, err := newRenderer(maxWidth)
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
	debug.Log("ArticleContent called: content=%d bytes, summary=%d bytes", len(content), len(summary))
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
		parts = append(parts, RelativeTime(*publishedAt))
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

func RelativeTime(t time.Time) string {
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

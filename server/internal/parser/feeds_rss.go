package parser

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"net/url"
	"strings"
	"time"

	"ap-scraper/internal/model"
)

// ParseFeed extracts article metadata from an AP RSS feed (one of AP's verified
// Flipboard magazines). Feed items carry an AP article link, title, publication
// date, opening lines, author and an image.
//
// Returned articles are deduplicated by canonical URL within this parse result.
// IngestedAt is intentionally left as 0 for the caller to set at runtime.
func ParseFeed(feed []byte) ([]model.Article, error) {
	var parsed rssFeed
	if err := xml.NewDecoder(bytes.NewReader(feed)).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("parse rss: %w", err)
	}
	if parsed.Channel == nil {
		return nil, fmt.Errorf("parse rss: missing channel")
	}

	articles := make([]model.Article, 0, len(parsed.Channel.Items))

	for _, item := range parsed.Channel.Items {
		canonURL, ok := canonicalAPArticleURL(item.Link)
		if !ok {
			continue
		}

		title := strings.TrimSpace(item.Title)
		published, ok := parseRSSDate(item.PubDate)
		if title == "" || !ok {
			continue
		}

		postedAt := published.UnixMilli()
		articles = append(articles, model.Article{
			URL:        canonURL,
			Title:      title,
			ImageURL:   strings.TrimSpace(item.MediaContent.URL),
			Blurb:      strings.TrimSpace(item.Description),
			PostedAt:   postedAt,
			UpdatedAt:  postedAt, // RSS carries a single date; reuse it.
			IngestedAt: 0,
		})
	}

	return DedupeArticles(articles), nil
}

// DedupeArticles drops duplicate articles by canonical URL, keeping the first
// occurrence. Use it to merge results from multiple feeds.
func DedupeArticles(articles []model.Article) []model.Article {
	seen := make(map[string]struct{}, len(articles))
	out := make([]model.Article, 0, len(articles))
	for _, a := range articles {
		if _, exists := seen[a.URL]; exists {
			continue
		}
		seen[a.URL] = struct{}{}
		out = append(out, a)
	}
	return out
}

const (
	apHost        = "apnews.com"
	apArticlePath = "/article/"
)

// canonicalAPArticleURL returns the URL of an AP article on a canonical domain.
func canonicalAPArticleURL(href string) (string, bool) {
	href = strings.TrimSpace(href)
	if href == "" {
		return "", false
	}

	u, err := url.Parse(href)
	if err != nil {
		return "", false
	}

	// Allow relative URLs.
	if !u.IsAbs() {
		u.Scheme = "https"
		u.Host = apHost
	}

	if !strings.EqualFold(u.Host, apHost) {
		return "", false
	}
	if !strings.HasPrefix(u.Path, apArticlePath) {
		return "", false
	}

	// Canonicalize: scheme/host lowercased, strip query/fragment.
	u.Scheme = "https"
	u.Host = apHost
	u.RawQuery = ""
	u.Fragment = ""

	return u.String(), true
}

type rssFeed struct {
	Channel *rssChannel `xml:"channel"`
}

type rssChannel struct {
	Items []rssItem `xml:"item"`
}

type rssItem struct {
	Title        string `xml:"title"`
	Link         string `xml:"link"`
	PubDate      string `xml:"pubDate"`
	Description  string `xml:"description"`
	MediaContent struct {
		URL string `xml:"url,attr"`
	} `xml:"content"` // matches <media:content> by local name
}

func parseRSSDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC1123, time.RFC1123Z, time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

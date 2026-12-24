package config

import (
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// repoRoot locates the repository root from this source file's location
// (<root>/server/internal/config/config.go -> <root>). It returns "" when the
// source tree is not available (e.g. a deployed binary), in which case paths
// fall back to the process working directory.
func repoRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
	info, err := os.Stat(filepath.Join(root, "server"))
	if err != nil || !info.IsDir() {
		return ""
	}
	return root
}

// pathFromRoot resolves rel (relative to the repository root) to an absolute
// path when the source tree is known, otherwise returns fallback unchanged.
func pathFromRoot(rel, fallback string) string {
	if root := repoRoot(); root != "" {
		return filepath.Join(root, rel)
	}
	return fallback
}

var (
	// DBPath is the SQLite database path. Resolved against the repo root when
	// running from a source checkout; "./data/apnews.db" relative to the CWD otherwise.
	DBPath = pathFromRoot(filepath.Join("server", "data", "apnews.db"), "./data/apnews.db")

	// WebUIDir is the static web UI directory. Resolved against the repo root
	// when running from a source checkout; "../web" relative to the CWD otherwise.
	WebUIDir = pathFromRoot("web", "../web")
)

var (
	// FeedURLs are the RSS feeds from AP's verified Flipboard
	// account that the app merges into one list. AP shut down its own feeds
	// (and blocks apnews.com), so these Flipboard feeds are what AP currently
	// publishes; items link to apnews.com articles and carry headline,
	// excerpt, image and date. The same story can appear in several feeds;
	// feeds are merged and deduplicated by canonical article URL.
	FeedURLs = []string{
		"https://flipboard.com/@associatedpress/international-news-miluvhmaz.rss",
		"https://flipboard.com/@associatedpress/u.s.-news-lhl4uphvz.rss",
		"https://flipboard.com/@associatedpress/politics-h8vn14lnz.rss",
		"https://flipboard.com/@associatedpress/business-and-finance-pbj3bpclz.rss",
	}
)

const (
	HTTPAddr = ":8081"
)

// IngestInterval is how often the scheduler runs a live ingest (fetch + parse + store).
const IngestInterval = 2 * time.Hour

// FetchTimeout bounds HTTP GET of each feed.
const FetchTimeout = 30 * time.Second

// ArticleRetentionPeriod: articles with posted_at older than this (relative to now, UTC) are deleted after each ingest.
const ArticleRetentionPeriod = 2 * 24 * time.Hour

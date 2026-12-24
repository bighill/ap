package jobs

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"ap-scraper/internal/model"
	"ap-scraper/internal/parser"
	"ap-scraper/internal/store"
)

// IngestConfig controls a single ingest run.
type IngestConfig struct {
	// FeedURLs lists the AP RSS feeds to merge into one article list.
	// A feed that fails to fetch or parse is logged and skipped; the ingest
	// fails only if every feed fails.
	FeedURLs     []string
	FetchTimeout time.Duration
	Retention    time.Duration
}

// RunIngest fetches the RSS feeds, parses them, upserts articles, and applies retention.
func RunIngest(ctx context.Context, st *store.Store, cfg IngestConfig) error {
	var articles []model.Article
	var errs []error
	var feedBytes int

	for _, feedURL := range cfg.FeedURLs {
		body, err := Fetch(ctx, feedURL, cfg.FetchTimeout)
		if err != nil {
			log.Printf("ingest: fetch %s: %v", feedURL, err)
			errs = append(errs, err)
			continue
		}
		parsed, err := parser.ParseFeed(body)
		if err != nil {
			log.Printf("ingest: parse %s: %v", feedURL, err)
			errs = append(errs, err)
			continue
		}
		feedBytes += len(body)
		articles = append(articles, parsed...)
	}

	if len(articles) == 0 && len(errs) > 0 {
		return fmt.Errorf("all %d feeds failed, last error: %w", len(cfg.FeedURLs), errs[len(errs)-1])
	}
	articles = parser.DedupeArticles(articles)
	if len(articles) == 0 {
		log.Printf("ingest: no articles parsed from %d feeds", len(cfg.FeedURLs))
	}

	ingestedAt := time.Now().UTC().UnixMilli()
	for i := range articles {
		articles[i].IngestedAt = ingestedAt
	}

	if err := st.UpsertArticles(ctx, articles); err != nil {
		return err
	}

	retentionThreshold := time.Now().UTC().Add(-cfg.Retention).UnixMilli()
	deleted, err := st.DeleteOlderThanPostedAt(ctx, retentionThreshold)
	if err != nil {
		return err
	}

	log.Printf(
		"ingest: ingested %d articles (feeds=%d feed_bytes=%d deleted_old=%d)",
		len(articles),
		len(cfg.FeedURLs)-len(errs),
		feedBytes,
		deleted,
	)
	return nil
}

// Fetch fetches the raw bytes of a URL (feed XML or page HTML) and returns them.
func Fetch(ctx context.Context, pageURL string, timeout time.Duration) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("fetch page returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}

	return body, nil
}

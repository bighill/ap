package config

import (
	"strings"
	"testing"
	"time"
)

func TestConfig_pathsNonEmpty(t *testing.T) {
	t.Parallel()

	if DBPath == "" {
		t.Fatal("DBPath empty")
	}
	if len(FeedURLs) == 0 {
		t.Fatal("FeedURLs empty")
	}
}

func TestConfig_feedURLs(t *testing.T) {
	t.Parallel()

	for _, u := range FeedURLs {
		if !strings.HasPrefix(u, "https://") {
			t.Fatalf("FeedURLs entry should be https: %q", u)
		}
		if !strings.HasSuffix(u, ".rss") {
			t.Fatalf("unexpected FeedURLs entry: %q", u)
		}
	}
}

func TestConfig_durationsPositive(t *testing.T) {
	t.Parallel()

	if IngestInterval <= 0 {
		t.Fatalf("IngestInterval %v", IngestInterval)
	}
	if FetchTimeout <= 0 {
		t.Fatalf("FetchTimeout %v", FetchTimeout)
	}
	if ArticleRetentionPeriod <= 0 {
		t.Fatalf("ArticleRetentionPeriod %v", ArticleRetentionPeriod)
	}
	// Documented default: 2 hours.
	if IngestInterval != 2*time.Hour {
		t.Fatalf("IngestInterval = %v, want 2h", IngestInterval)
	}
}

package scheduler

import (
	"context"
	"errors"
	"testing"
	"time"

	"ap-scraper/internal/jobs"
)

type fakeStore struct {
	lastIngestAt    time.Time
	hasLastIngestAt bool
	setCalled       bool
}

func (f *fakeStore) LastIngestAt(ctx context.Context) (time.Time, bool, error) {
	return f.lastIngestAt, f.hasLastIngestAt, nil
}

func (f *fakeStore) SetLastIngestAt(ctx context.Context, t time.Time) error {
	f.setCalled = true
	f.lastIngestAt = t
	f.hasLastIngestAt = true
	return nil
}

func TestNew_nonNil(t *testing.T) {
	t.Parallel()

	s := New(nil, time.Minute, jobs.IngestConfig{})
	if s == nil {
		t.Fatal("New returned nil")
	}
	if s.interval != time.Minute {
		t.Fatalf("interval %v", s.interval)
	}
	if s.runIngest == nil {
		t.Fatal("runIngest not initialized")
	}
	if s.nowFn == nil {
		t.Fatal("nowFn not initialized")
	}
}

func TestShouldRunIngest(t *testing.T) {
	t.Parallel()

	now := time.UnixMilli(1_000_000).UTC()
	interval := 10 * time.Minute

	tests := []struct {
		name     string
		last     time.Time
		hasLast  bool
		expected bool
	}{
		{
			name:     "missing last ingest runs",
			hasLast:  false,
			expected: true,
		},
		{
			name:     "exactly at interval skips",
			last:     now.Add(-interval),
			hasLast:  true,
			expected: false,
		},
		{
			name:     "within interval skips",
			last:     now.Add(-interval + time.Second),
			hasLast:  true,
			expected: false,
		},
		{
			name:     "after interval runs",
			last:     now.Add(-interval - time.Second),
			hasLast:  true,
			expected: true,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := shouldRunIngest(now, tc.last, tc.hasLast, interval)
			if got != tc.expected {
				t.Fatalf("shouldRunIngest() = %v, expected %v", got, tc.expected)
			}
		})
	}
}

func TestScheduler_ingestsAndMarksLastRun(t *testing.T) {
	t.Parallel()

	fs := &fakeStore{}
	ingestCalled := false

	s := New(fs, time.Hour, jobs.IngestConfig{})
	s.nowFn = func() time.Time { return time.UnixMilli(1_000_000).UTC() }
	s.runIngest = func(ctx context.Context, st ingestStore, cfg jobs.IngestConfig) error {
		ingestCalled = true
		return nil
	}

	s.maybeRun(context.Background())

	if !ingestCalled {
		t.Fatal("ingest was not called")
	}
	if !fs.setCalled {
		t.Fatal("SetLastIngestAt was not called")
	}
}

func TestScheduler_ingestErrorDoesNotSetLastIngestAt(t *testing.T) {
	t.Parallel()

	fs := &fakeStore{}

	s := New(fs, time.Hour, jobs.IngestConfig{})
	s.nowFn = func() time.Time { return time.UnixMilli(1_000_000).UTC() }
	s.runIngest = func(ctx context.Context, st ingestStore, cfg jobs.IngestConfig) error {
		return errors.New("ingest failed")
	}

	s.maybeRun(context.Background())

	if fs.setCalled {
		t.Fatal("SetLastIngestAt should not be called after a failed ingest")
	}
}

package scheduler

import (
	"context"
	"log"
	"time"

	"ap-scraper/internal/jobs"
	"ap-scraper/internal/store"
)

// ingestStore is the subset of Store needed to drive the scheduler itself.
type ingestStore interface {
	LastIngestAt(context.Context) (time.Time, bool, error)
	SetLastIngestAt(context.Context, time.Time) error
}

// Scheduler runs periodic ingest jobs.
type Scheduler struct {
	store     ingestStore
	interval  time.Duration
	ingest    jobs.IngestConfig
	nowFn     func() time.Time
	runIngest func(context.Context, ingestStore, jobs.IngestConfig) error
}

// New returns a scheduler that uses the given ingest settings.
func New(st ingestStore, interval time.Duration, ingest jobs.IngestConfig) *Scheduler {
	return &Scheduler{
		store:    st,
		interval: interval,
		ingest:   ingest,
		nowFn:    time.Now,
		runIngest: func(ctx context.Context, s ingestStore, cfg jobs.IngestConfig) error {
			return jobs.RunIngest(ctx, s.(*store.Store), cfg)
		},
	}
}

// Run blocks until ctx is cancelled. It checks whether an ingest is due on startup and each interval tick.
// Ingest errors are logged; they do not stop the scheduler.
func (s *Scheduler) Run(ctx context.Context) error {
	t := time.NewTicker(s.interval)
	defer t.Stop()

	s.maybeRun(ctx)

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			s.maybeRun(ctx)
		}
	}
}

func (s *Scheduler) maybeRun(ctx context.Context) {
	lastIngestAt, ok, err := s.store.LastIngestAt(ctx)
	if err != nil {
		log.Printf("scheduler: read last ingest timestamp failed: %v", err)
		return
	}

	now := s.nowFn().UTC()
	if !shouldRunIngest(now, lastIngestAt, ok, s.interval) {
		log.Printf("scheduler: skipping ingest; last_ingest_at=%s interval=%s", lastIngestAt.Format(time.RFC3339), s.interval)
		return
	}

	if err := s.runIngest(ctx, s.store, s.ingest); err != nil {
		log.Printf("scheduler: ingest failed: %v", err)
		return
	}
	if err := s.store.SetLastIngestAt(ctx, now); err != nil {
		log.Printf("scheduler: persist last ingest timestamp failed: %v", err)
		return
	}

}

func shouldRunIngest(now, lastIngestAt time.Time, hasLastIngest bool, interval time.Duration) bool {
	if !hasLastIngest {
		return true
	}
	return now.Sub(lastIngestAt) > interval
}

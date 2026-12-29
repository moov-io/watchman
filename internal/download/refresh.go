package download

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/moov-io/base/log"
	"github.com/moov-io/base/telemetry"
)

// Trigger labels describe what initiated a refresh.
const (
	TriggerStartup   = "startup"
	TriggerScheduled = "scheduled"
	TriggerManual    = "manual"
)

// ErrAlreadyRunning is returned when a refresh is requested while another is in progress.
var ErrAlreadyRunning = errors.New("a data refresh is already running")

// State describes the lifecycle of the current or most recent refresh.
type State string

const (
	StateIdle      State = "idle"
	StateRunning   State = "running"
	StateSucceeded State = "succeeded"
	StateFailed    State = "failed"
)

// Status is a snapshot of the current or most recent data refresh.
type Status struct {
	State   State  `json:"state"`
	Trigger string `json:"trigger,omitempty"`

	StartedAt  *time.Time `json:"startedAt,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
	Duration   string     `json:"duration,omitempty"`
	LastError  string     `json:"lastError,omitempty"`
}

// statsUpdater receives download stats after a successful refresh (e.g. index.Lists).
type statsUpdater interface {
	Update(Stats)
}

// embeddingRebuilder rebuilds optional embedding indexes after refresh.
type embeddingRebuilder interface {
	RebuildEmbeddingIndex(ctx context.Context) error
}

// ListHistory stores a snapshot of refreshed list entities. Optional.
type ListHistory interface {
	StoreRefreshAsync(ctx context.Context, stats Stats)
}

// RefreshMetrics records telemetry for list refresh runs. Optional.
type RefreshMetrics interface {
	RecordLists(lists map[string]int, at time.Time)
	RecordSuccess(lists map[string]int, at time.Time, dur time.Duration)
	RecordError(dur time.Duration)
}

// Refresher coordinates full data refreshes with single-flight semantics and status tracking.
type Refresher struct {
	baseCtx context.Context
	logger  log.Logger

	dl            Downloader
	indexedLists  statsUpdater
	searchService embeddingRebuilder
	listHistory   ListHistory

	mu      sync.Mutex
	metrics RefreshMetrics
	running bool
	status  Status
}

func NewRefresher(baseCtx context.Context, logger log.Logger, dl Downloader, su statsUpdater, es embeddingRebuilder, history ListHistory) *Refresher {
	return &Refresher{
		baseCtx:       baseCtx,
		logger:        logger,
		dl:            dl,
		indexedLists:  su,
		searchService: es,
		listHistory:   history,
		status:        Status{State: StateIdle},
	}
}

// SetMetrics attaches an optional RefreshMetrics recorder.
func (r *Refresher) SetMetrics(m RefreshMetrics) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.metrics = m
}

// RefreshNow runs a full refresh synchronously. Returns ErrAlreadyRunning if one is in progress.
func (r *Refresher) RefreshNow(ctx context.Context, trigger string) error {
	start, ok := r.start(trigger)
	if !ok {
		return ErrAlreadyRunning
	}
	lists, endedAt, err := r.run(ctx)
	r.finish(start, lists, endedAt, err)
	return err
}

// TriggerAsync starts a refresh in the background. Returns false if one is already running.
func (r *Refresher) TriggerAsync(trigger string) bool {
	start, ok := r.start(trigger)
	if !ok {
		return false
	}
	go func() {
		lists, endedAt, err := r.run(r.baseCtx)
		r.finish(start, lists, endedAt, err)
		if err != nil {
			r.logger.Error().LogErrorf("background %s data refresh failed: %v", trigger, err)
		}
	}()
	return true
}

// Status returns a snapshot of the current or most recent refresh.
func (r *Refresher) Status() Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.status
}

func (r *Refresher) start(trigger string) (time.Time, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.running {
		return time.Time{}, false
	}
	r.running = true
	now := time.Now().UTC()
	r.status = Status{
		State:     StateRunning,
		Trigger:   trigger,
		StartedAt: &now,
	}
	return now, true
}

func (r *Refresher) finish(start time.Time, lists map[string]int, endedAt time.Time, err error) {
	end := time.Now().UTC()
	dur := end.Sub(start)

	r.mu.Lock()
	m := r.metrics
	r.mu.Unlock()

	if m != nil {
		if err != nil {
			if lists != nil {
				if endedAt.IsZero() {
					endedAt = end
				}
				m.RecordLists(lists, endedAt)
			}
			m.RecordError(dur)
		} else {
			if endedAt.IsZero() {
				endedAt = end
			}
			m.RecordSuccess(lists, endedAt, dur)
		}
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.running = false
	r.status.FinishedAt = &end
	r.status.Duration = dur.String()
	if err != nil {
		r.status.State = StateFailed
		r.status.LastError = err.Error()
		return
	}
	r.status.State = StateSucceeded
	r.status.LastError = ""
}

func (r *Refresher) run(ctx context.Context) (map[string]int, time.Time, error) {
	ctx, span := telemetry.StartSpan(ctx, "refresh-all-sources")
	defer span.End()

	stats, err := r.dl.RefreshAll(ctx)
	if err != nil {
		return nil, time.Time{}, err
	}

	entityCount := len(stats.Entities)
	r.logger.Info().Logf("data refreshed - %v entities from %v lists took %v (using %.2fGB)",
		entityCount, len(stats.Lists), stats.EndedAt.Sub(stats.StartedAt), getCurrentMemoryUsed())

	if r.indexedLists != nil {
		// Index takes ownership of the entity slice inside the corpus. Swap
		// before history so a full store queue cannot block search.
		r.indexedLists.Update(stats)
	}
	if r.listHistory != nil {
		// Copy from stats still held on this stack. A full queue blocks here
		// (single-flight) after the new corpus is live.
		r.listHistory.StoreRefreshAsync(ctx, stats)
	}
	if r.indexedLists != nil {
		// Drop RefreshAll's extra root so this stack does not keep the previous
		// generation plus the live corpus until run returns.
		stats.Entities = nil
		stats.TFIDFIndex = nil
	}
	if r.searchService != nil {
		// Rebuild reads entities from the live index (corpus), not stats.Entities.
		if err := r.searchService.RebuildEmbeddingIndex(ctx); err != nil {
			return stats.Lists, stats.EndedAt, fmt.Errorf("failed to rebuild embedding index: %w", err)
		}
	}

	r.logger.Info().Logf("search index swapped (%d entities, heap %.2fGB)", entityCount, getCurrentMemoryUsed())
	return stats.Lists, stats.EndedAt, nil
}

func getCurrentMemoryUsed() float64 {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	return float64(mem.Alloc) / 1024 / 1024 / 1024
}

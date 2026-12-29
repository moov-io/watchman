package download

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/moov-io/base/log"
	"github.com/moov-io/watchman/pkg/search"

	"github.com/stretchr/testify/require"
)

// fakeDownloader implements Downloader for tests.
type fakeDownloader struct {
	stats   Stats
	err     error
	started chan struct{}
	release chan struct{}

	mu    sync.Mutex
	calls int
}

func (f *fakeDownloader) RefreshAll(ctx context.Context) (Stats, error) {
	f.mu.Lock()
	f.calls++
	f.mu.Unlock()

	if f.started != nil {
		f.started <- struct{}{}
	}
	if f.release != nil {
		<-f.release
	}
	if f.err != nil {
		return Stats{}, f.err
	}
	return f.stats, nil
}

func (f *fakeDownloader) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func okStats() Stats {
	return Stats{
		Lists:      map[string]int{"us_ofac": 3},
		ListHashes: map[string]string{"us_ofac": "abc"},
	}
}

// testStatsUpdater is a minimal statsUpdater for tests that records the last update.
type testStatsUpdater struct {
	last Stats
}

func (t *testStatsUpdater) Update(s Stats) { t.last = s }

func newTestRefresher(t *testing.T, dl Downloader) (*Refresher, *testStatsUpdater) {
	t.Helper()
	up := &testStatsUpdater{}
	r := NewRefresher(context.Background(), log.NewTestLogger(), dl, up, nil, nil)
	return r, up
}

type recordingHistory struct {
	mu    sync.Mutex
	calls int
	stats Stats
}

func (r *recordingHistory) StoreRefreshAsync(_ context.Context, stats Stats) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls++
	r.stats = stats
}

func TestRefresher_StoresListHistoryAfterIndexUpdate(t *testing.T) {
	stats := okStats()
	stats.Entities = []search.Entity[search.Value]{{
		Name:     "Acme",
		Type:     search.EntityBusiness,
		Source:   search.SourceUSOFAC,
		SourceID: "1",
	}}
	dl := &fakeDownloader{stats: stats}
	hist := &recordingHistory{}
	up := &testStatsUpdater{}
	r := NewRefresher(context.Background(), log.NewTestLogger(), dl, up, nil, hist)

	require.NoError(t, r.RefreshNow(context.Background(), TriggerStartup))
	require.Equal(t, 1, hist.calls)
	require.Equal(t, "abc", hist.stats.ListHashes["us_ofac"])
	require.Len(t, hist.stats.Entities, 1)
	require.Equal(t, map[string]int{"us_ofac": 3}, up.last.Lists)
	require.Equal(t, "abc", up.last.ListHashes["us_ofac"])
}

func TestRefresher_RefreshNowSuccess(t *testing.T) {
	dl := &fakeDownloader{stats: okStats()}
	r, up := newTestRefresher(t, dl)

	require.Equal(t, StateIdle, r.Status().State)

	err := r.RefreshNow(context.Background(), TriggerStartup)
	require.NoError(t, err)

	st := r.Status()
	require.Equal(t, StateSucceeded, st.State)
	require.Equal(t, TriggerStartup, st.Trigger)
	require.NotNil(t, st.StartedAt)
	require.NotNil(t, st.FinishedAt)
	require.NotEmpty(t, st.Duration)
	require.Empty(t, st.LastError)

	require.Equal(t, map[string]int{"us_ofac": 3}, up.last.Lists)
}

func TestRefresher_RefreshNowFailure(t *testing.T) {
	dl := &fakeDownloader{err: errors.New("boom")}
	r, up := newTestRefresher(t, dl)

	err := r.RefreshNow(context.Background(), TriggerManual)
	require.Error(t, err)

	st := r.Status()
	require.Equal(t, StateFailed, st.State)
	require.Equal(t, "boom", st.LastError)
	require.NotNil(t, st.FinishedAt)

	require.Empty(t, up.last.Lists)

	// Slot must be released
	dl.err = nil
	require.NoError(t, r.RefreshNow(context.Background(), TriggerScheduled))
	require.Equal(t, StateSucceeded, r.Status().State)
}

func TestRefresher_ConcurrencyGuard(t *testing.T) {
	dl := &fakeDownloader{
		stats:   okStats(),
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
	r, _ := newTestRefresher(t, dl)

	done := make(chan error, 1)
	go func() {
		done <- r.RefreshNow(context.Background(), TriggerScheduled)
	}()

	<-dl.started

	require.Equal(t, StateRunning, r.Status().State)

	require.ErrorIs(t, r.RefreshNow(context.Background(), TriggerManual), ErrAlreadyRunning)
	require.False(t, r.TriggerAsync(TriggerManual))

	close(dl.release)
	require.NoError(t, <-done)

	require.Equal(t, StateSucceeded, r.Status().State)
	require.Equal(t, 1, dl.callCount())
}

func TestRefresher_TriggerAsync(t *testing.T) {
	dl := &fakeDownloader{stats: okStats()}
	r, _ := newTestRefresher(t, dl)

	require.True(t, r.TriggerAsync(TriggerManual))

	require.Eventually(t, func() bool {
		return r.Status().State == StateSucceeded
	}, 2*time.Second, 5*time.Millisecond)

	require.Equal(t, TriggerManual, r.Status().Trigger)
}

type recordingRefreshMetrics struct {
	mu           sync.Mutex
	listCalls    int
	successCalls int
	errorCalls   int
	lastLists    map[string]int
	lastAt       time.Time
	lastDur      time.Duration
}

func (m *recordingRefreshMetrics) RecordLists(lists map[string]int, at time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.listCalls++
	m.lastLists = lists
	m.lastAt = at
}

func (m *recordingRefreshMetrics) RecordSuccess(lists map[string]int, at time.Time, dur time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.successCalls++
	m.lastLists = lists
	m.lastAt = at
	m.lastDur = dur
}

func (m *recordingRefreshMetrics) RecordError(dur time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.errorCalls++
	m.lastDur = dur
}

type failingEmbeddingRebuilder struct{ err error }

func (f failingEmbeddingRebuilder) RebuildEmbeddingIndex(context.Context) error {
	return f.err
}

func TestRefresher_RecordsMetrics(t *testing.T) {
	endedAt := time.Unix(1700000500, 0).UTC()
	stats := okStats()
	stats.EndedAt = endedAt

	dl := &fakeDownloader{stats: stats}
	r, _ := newTestRefresher(t, dl)
	rec := &recordingRefreshMetrics{}
	r.SetMetrics(rec)

	require.NoError(t, r.RefreshNow(context.Background(), TriggerStartup))
	require.Equal(t, 0, rec.listCalls)
	require.Equal(t, 1, rec.successCalls)
	require.Equal(t, 0, rec.errorCalls)
	require.Equal(t, map[string]int{"us_ofac": 3}, rec.lastLists)
	require.Equal(t, endedAt, rec.lastAt)

	dl.err = errors.New("network down")
	require.Error(t, r.RefreshNow(context.Background(), TriggerManual))
	require.Equal(t, 0, rec.listCalls)
	require.Equal(t, 1, rec.successCalls)
	require.Equal(t, 1, rec.errorCalls)
}

func TestRefresher_RecordsListsWhenEmbeddingRebuildFails(t *testing.T) {
	endedAt := time.Unix(1700000900, 0).UTC()
	stats := okStats()
	stats.EndedAt = endedAt

	dl := &fakeDownloader{stats: stats}
	up := &testStatsUpdater{}
	r := NewRefresher(context.Background(), log.NewTestLogger(), dl, up, failingEmbeddingRebuilder{err: errors.New("ollama down")}, nil)
	rec := &recordingRefreshMetrics{}
	r.SetMetrics(rec)

	err := r.RefreshNow(context.Background(), TriggerScheduled)
	require.ErrorContains(t, err, "failed to rebuild embedding index")
	require.Equal(t, map[string]int{"us_ofac": 3}, up.last.Lists)
	require.Equal(t, 1, rec.listCalls)
	require.Equal(t, 0, rec.successCalls)
	require.Equal(t, 1, rec.errorCalls)
	require.Equal(t, map[string]int{"us_ofac": 3}, rec.lastLists)
	require.Equal(t, endedAt, rec.lastAt)
}

// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package metrics

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// RefreshDurationBuckets covers full sanctions-list refreshes, which typically
// download, parse, and index multiple lists over seconds to a few minutes.
var RefreshDurationBuckets = []float64{1, 2.5, 5, 10, 20, 30, 60, 120, 300}

// RefreshMetrics collects Prometheus metrics describing sanctions-list refresh
// runs and the freshness/size of each loaded list.
type RefreshMetrics struct {
	mu              sync.Mutex
	knownLists      map[string]struct{}
	lastSuccess     *prometheus.GaugeVec
	entities        *prometheus.GaugeVec
	refreshErrors   prometheus.Counter
	refreshDuration prometheus.Histogram
}

// NewRefreshMetrics registers the list refresh collectors against reg. Pass
// prometheus.DefaultRegisterer to have them served by the admin server.
func NewRefreshMetrics(reg prometheus.Registerer) *RefreshMetrics {
	factory := promauto.With(reg)
	return &RefreshMetrics{
		knownLists: make(map[string]struct{}),
		lastSuccess: factory.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "watchman",
			Subsystem: "list",
			Name:      "last_success_timestamp_seconds",
			Help:      "Unix timestamp of the last successful load for each sanctions list",
		}, []string{"list"}),
		entities: factory.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "watchman",
			Subsystem: "list",
			Name:      "entities",
			Help:      "Number of entities loaded for each sanctions list in the last successful refresh",
		}, []string{"list"}),
		refreshErrors: factory.NewCounter(prometheus.CounterOpts{
			Namespace: "watchman",
			Subsystem: "list",
			Name:      "refresh_errors_total",
			Help:      "Total number of failed sanctions-list refresh runs",
		}),
		refreshDuration: factory.NewHistogram(prometheus.HistogramOpts{
			Namespace: "watchman",
			Subsystem: "list",
			Name:      "refresh_duration_seconds",
			Help:      "Duration of sanctions-list refresh runs, in seconds",
			Buckets:   RefreshDurationBuckets,
		}),
	}
}

// RecordLists updates per-list freshness and entity-count gauges without
// recording a refresh completion duration. Lists previously recorded but absent
// from this snapshot have their entity count zeroed while preserving their last
// successful load timestamp.
func (m *RefreshMetrics) RecordLists(lists map[string]int, at time.Time) {
	ts := float64(at.Unix())

	m.mu.Lock()
	defer m.mu.Unlock()

	for list := range m.knownLists {
		if _, ok := lists[list]; !ok {
			m.entities.WithLabelValues(list).Set(0)
		}
	}
	for list, count := range lists {
		m.lastSuccess.WithLabelValues(list).Set(ts)
		m.entities.WithLabelValues(list).Set(float64(count))
		m.knownLists[list] = struct{}{}
	}
}

// RecordSuccess updates per-list freshness and entity-count gauges and observes
// the duration of a successful refresh run. Lists previously recorded but absent
// from this snapshot have their entity count zeroed while preserving their last
// successful load timestamp.
func (m *RefreshMetrics) RecordSuccess(lists map[string]int, at time.Time, dur time.Duration) {
	m.RecordLists(lists, at)
	m.refreshDuration.Observe(dur.Seconds())
}

// RecordError increments the refresh error counter and observes the duration of
// a failed refresh run.
func (m *RefreshMetrics) RecordError(dur time.Duration) {
	m.refreshErrors.Inc()
	m.refreshDuration.Observe(dur.Seconds())
}

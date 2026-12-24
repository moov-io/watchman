// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package metrics

import (
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/require"
)

func gaugeValue(tb testing.TB, gv *prometheus.GaugeVec, label string) float64 {
	tb.Helper()

	g, err := gv.GetMetricWithLabelValues(label)
	require.NoError(tb, err)

	var pb dto.Metric
	require.NoError(tb, g.Write(&pb))
	require.NotNil(tb, pb.Gauge)

	return pb.Gauge.GetValue()
}

func counterValue(tb testing.TB, c prometheus.Counter) float64 {
	tb.Helper()

	var pb dto.Metric
	require.NoError(tb, c.Write(&pb))
	require.NotNil(tb, pb.Counter)

	return pb.Counter.GetValue()
}

func histogramCount(tb testing.TB, h prometheus.Histogram) uint64 {
	tb.Helper()

	var pb dto.Metric
	require.NoError(tb, h.Write(&pb))
	require.NotNil(tb, pb.Histogram)

	return pb.Histogram.GetSampleCount()
}

func TestRefreshMetrics_RecordSuccessAndError(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := NewRefreshMetrics(reg)

	ts := time.Unix(1700000000, 0).UTC()
	m.RecordSuccess(map[string]int{
		"us_ofac": 12000,
		"eu_csl":  4500,
	}, ts, 3*time.Second)

	require.Equal(t, float64(1700000000), gaugeValue(t, m.lastSuccess, "us_ofac"))
	require.Equal(t, float64(12000), gaugeValue(t, m.entities, "us_ofac"))
	require.Equal(t, float64(1700000000), gaugeValue(t, m.lastSuccess, "eu_csl"))
	require.Equal(t, float64(4500), gaugeValue(t, m.entities, "eu_csl"))
	require.Equal(t, float64(0), counterValue(t, m.refreshErrors))
	require.Equal(t, uint64(1), histogramCount(t, m.refreshDuration))

	m.RecordError(1500 * time.Millisecond)

	require.Equal(t, float64(1), counterValue(t, m.refreshErrors))
	require.Equal(t, uint64(2), histogramCount(t, m.refreshDuration))

	// Previous success values remain intact after a failed refresh.
	require.Equal(t, float64(1700000000), gaugeValue(t, m.lastSuccess, "us_ofac"))
	require.Equal(t, float64(12000), gaugeValue(t, m.entities, "us_ofac"))

	// A subsequent successful refresh omitting eu_csl zeroes its entity gauge
	// without advancing its lastSuccess timestamp.
	ts2 := time.Unix(1700003600, 0).UTC()
	m.RecordSuccess(map[string]int{"us_ofac": 12500}, ts2, 2*time.Second)

	require.Equal(t, float64(1700003600), gaugeValue(t, m.lastSuccess, "us_ofac"))
	require.Equal(t, float64(12500), gaugeValue(t, m.entities, "us_ofac"))
	require.Equal(t, float64(1700000000), gaugeValue(t, m.lastSuccess, "eu_csl"))
	require.Equal(t, float64(0), gaugeValue(t, m.entities, "eu_csl"))
}

func TestRefreshMetrics_ExposedOnRegistry(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := NewRefreshMetrics(reg)

	m.RecordSuccess(map[string]int{"us_ofac": 3}, time.Unix(1700000100, 0).UTC(), time.Second)
	m.RecordError(time.Second)

	families, err := reg.Gather()
	require.NoError(t, err)

	names := make(map[string]bool, len(families))
	for _, f := range families {
		names[f.GetName()] = true
	}

	require.True(t, names["watchman_list_last_success_timestamp_seconds"])
	require.True(t, names["watchman_list_entities"])
	require.True(t, names["watchman_list_refresh_errors_total"])
	require.True(t, names["watchman_list_refresh_duration_seconds"])
}

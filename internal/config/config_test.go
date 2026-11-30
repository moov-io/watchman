// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package config

import (
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/moov-io/base/log"

	"github.com/stretchr/testify/require"
)

func TestLoadConfig(t *testing.T) {
	logger := log.NewTestLogger()

	conf, err := LoadConfig(logger)
	require.NoError(t, err)
	require.NotNil(t, conf)

	require.Equal(t, ":8084", conf.Servers.BindAddress)
	require.Nil(t, conf.Servers.Pprof, "omitted Pprof keeps historical admin pprof behavior")
	require.Equal(t, 12*time.Hour, conf.Download.RefreshInterval)
	require.Empty(t, conf.Download.IgnoredDownloadErrors, "default config should have empty IgnoredDownloadErrors")
	require.False(t, conf.Deepparse.Enabled, "deepparse is opt-in")
	require.Equal(t, "http://localhost:8000", conf.Deepparse.BaseURL)
	require.Equal(t, "bpemb-attention", conf.Deepparse.Model)
	require.Equal(t, 10*time.Second, conf.Deepparse.Timeout)
}

func TestLoadConfig_Pprof(t *testing.T) {
	t.Setenv("APP_CONFIG", "testdata/pprof.yml")

	conf, err := LoadConfig(log.NewTestLogger())
	require.NoError(t, err)
	require.NotNil(t, conf.Servers.Pprof)
	require.True(t, conf.Servers.Pprof.Enabled)
	require.Equal(t, "test-pprof-secret", conf.Servers.Pprof.Secret)
	require.True(t, conf.Servers.Pprof.Block)
	require.True(t, conf.Servers.Pprof.Mutex)
}

func TestLoadConfig_Slim(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	require.True(t, ok)
	overlay := filepath.Join(filepath.Dir(thisFile), "..", "..", "configs", "config.slim.yml")

	t.Setenv("APP_CONFIG", overlay)

	conf, err := LoadConfig(log.NewTestLogger())
	require.NoError(t, err)
	require.False(t, conf.Deepparse.Enabled, "slim overlay must not enable deepparse")
	require.Equal(t, "http://localhost:8000", conf.Deepparse.BaseURL)
	require.Equal(t, "bpemb-attention", conf.Deepparse.Model)
	require.Equal(t, 10*time.Second, conf.Deepparse.Timeout)
	require.False(t, conf.PostalPool.Enabled)
	require.Equal(t, ":8084", conf.Servers.BindAddress, "slim overlay must keep default server bind")
	require.Equal(t, 12*time.Hour, conf.Download.RefreshInterval)
}

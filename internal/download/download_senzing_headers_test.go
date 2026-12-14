package download_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/moov-io/base/log"
	"github.com/moov-io/watchman/internal/download"

	"github.com/stretchr/testify/require"
)

func TestDownloader_SenzingListHeaders(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "pkg", "sources", "senzing", "testdata", "persons.jsonl"))
	require.NoError(t, err)

	var mu sync.Mutex
	seen := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen[r.URL.Path] = r.Header.Get("Authorization")
		mu.Unlock()
		w.Write(body)
	}))
	t.Cleanup(srv.Close)

	t.Setenv("TEST_SENZING_FEED_KEY", "secret-123")
	t.Setenv("TEST_SENZING_UNSET_KEY", "")

	conf := download.Config{
		Senzing: []download.SenzingList{
			{SourceList: "keyed", Location: srv.URL + "/keyed.jsonl",
				Headers: map[string]string{"Authorization": "Bearer ${TEST_SENZING_FEED_KEY}"}},
			{SourceList: "unset", Location: srv.URL + "/unset.jsonl",
				Headers: map[string]string{"Authorization": "Bearer ${TEST_SENZING_UNSET_KEY}"}},
			{SourceList: "plain", Location: srv.URL + "/plain.jsonl"},
		},
	}
	dl, err := download.NewDownloader(log.NewTestLogger(), conf, nil)
	require.NoError(t, err)

	stats, err := dl.RefreshAll(context.Background())
	require.NoError(t, err)
	require.Equal(t, 3, stats.Lists["keyed"])
	require.Equal(t, 3, stats.Lists["unset"])
	require.Equal(t, 3, stats.Lists["plain"])

	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, "Bearer secret-123", seen["/keyed.jsonl"], "configured header is sent with its own list")
	require.Empty(t, seen["/unset.jsonl"], "a header that expands to nothing is not sent")
	require.Empty(t, seen["/plain.jsonl"], "headers never leak to another list's download")
}

func TestDownloader_OpenSanctionsListHeadersOverrideApiKey(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "pkg", "sources", "senzing", "testdata", "persons.jsonl"))
	require.NoError(t, err)

	var mu sync.Mutex
	seen := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen[r.URL.Path] = r.Header.Get("Authorization")
		mu.Unlock()
		w.Write(body)
	}))
	t.Cleanup(srv.Close)

	t.Setenv("OPENSANCTIONS_API_KEY", "")
	t.Setenv("TEST_SENZING_FEED_KEY", "secret-123")

	conf := download.Config{
		OpenSanctions: download.OpenSanctionsConfig{
			ApiKey: "shared-os-key",
			Lists: []download.SenzingList{
				{SourceList: "os-keyed", Location: srv.URL + "/os-keyed.jsonl",
					Headers: map[string]string{"authorization": "Bearer ${TEST_SENZING_FEED_KEY}"}},
				{SourceList: "os-plain", Location: srv.URL + "/os-plain.jsonl"},
			},
		},
	}
	dl, err := download.NewDownloader(log.NewTestLogger(), conf, nil)
	require.NoError(t, err)

	stats, err := dl.RefreshAll(context.Background())
	require.NoError(t, err)
	require.Equal(t, 3, stats.Lists["os-keyed"])
	require.Equal(t, 3, stats.Lists["os-plain"])

	mu.Lock()
	defer mu.Unlock()
	require.Equal(t, "Bearer secret-123", seen["/os-keyed.jsonl"], "per-list Authorization replaces the shared OpenSanctions key")
	require.Equal(t, "Token shared-os-key", seen["/os-plain.jsonl"], "lists without Headers still send the shared OpenSanctions key")
}

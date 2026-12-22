package search_test

import (
	"context"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moov-io/base/log"
	"github.com/moov-io/watchman/internal/config"
	"github.com/moov-io/watchman/internal/index"
	"github.com/moov-io/watchman/internal/ingest"
	"github.com/moov-io/watchman/internal/ofactest"
	"github.com/moov-io/watchman/internal/search"
	public "github.com/moov-io/watchman/pkg/search"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/require"
)

type testSetup struct {
	logger log.Logger

	searchService search.Service
	ingestService ingest.Service

	router *mux.Router

	client public.Client
}

func testAPI(tb testing.TB) testSetup {
	tb.Helper()

	logger := log.NewTestLogger()

	searchConfig := search.DefaultConfig()
	ingestRepository := &ingest.MockRepository{}
	indexedLists := index.NewLists(ingestRepository)
	searchService, err := search.NewService(logger, searchConfig, nil, indexedLists)
	require.NoError(tb, err)

	dl := ofactest.GetDownloader(tb)
	stats, err := dl.RefreshAll(context.Background())
	require.NoError(tb, err)

	indexedLists.Update(stats)

	conf, err := config.LoadConfig(logger)
	require.NoError(tb, err)

	ingestService := ingest.NewService(logger, conf.Ingest, ingestRepository)

	searchController := search.NewController(logger, searchService, nil)
	ingestController := ingest.NewController(logger, ingestService, conf.Ingest, indexedLists)

	router := mux.NewRouter()
	searchController.AppendRoutes(router)
	ingestController.AppendRoutes(router)

	server := httptest.NewServer(router)
	tb.Cleanup(func() {
		server.Close()
	})

	client := public.NewClient(nil, server.URL)

	return testSetup{
		logger:        logger,
		searchService: searchService,
		ingestService: ingestService,
		router:        router,
		client:        client,
	}
}

func TestClient_SearchByEntity(t *testing.T) {
	scope := testAPI(t)

	t.Run("normal", func(t *testing.T) {
		ctx := context.Background()
		query := public.Entity[public.Value]{
			Name: "P-532",
			Type: public.EntityAircraft,
		}
		opts := public.SearchOpts{
			Limit: 2,
		}

		response, err := scope.client.SearchByEntity(ctx, query, opts)
		require.NoError(t, err)
		require.NotEmpty(t, response.Entities)

		require.Empty(t, response.Entities[0].Details)
		require.InDelta(t, response.Entities[0].Details.FinalScore, 0.00, 0.001)
	})

	t.Run("debug", func(t *testing.T) {
		ctx := context.Background()
		query := public.Entity[public.Value]{
			Name: "P-532",
			Type: public.EntityAircraft,
		}
		opts := public.SearchOpts{
			Limit: 10,
			Debug: true,
		}

		response, err := scope.client.SearchByEntity(ctx, query, opts)
		require.NoError(t, err)
		require.NotEmpty(t, response.Entities)

		require.NotEmpty(t, response.Entities[0].Details)
		require.Greater(t, response.Entities[0].Details.FinalScore, 0.01)
	})

	t.Run("error", func(t *testing.T) {
		ctx := context.Background()
		query := public.Entity[public.Value]{
			Name: "Sea",
			Type: public.EntityVessel,
			Vessel: &public.Vessel{
				Tonnage: int(math.MaxInt),
			},
		}
		var opts public.SearchOpts

		response, err := scope.client.SearchByEntity(ctx, query, opts)
		require.ErrorContains(t, err, "reading vessel tonnage: strconv.ParseInt:")
		require.Empty(t, response.Entities)
	})
}

func TestClient_IngestFile(t *testing.T) {
	// Load our ingest config
	t.Setenv("APP_CONFIG_SECRETS", filepath.Join("..", "..", "internal", "ingest", "testdata", "fincen-config.yml"))

	scope := testAPI(t)

	t.Run("fincen-person", func(t *testing.T) {
		ctx := context.Background()

		fd, err := os.Open(filepath.Join("..", "..", "internal", "ingest", "testdata", "fincen-person.csv"))
		require.NoError(t, err)

		response, err := scope.client.IngestFile(ctx, "fincen-person", fd)
		require.NoError(t, err)

		require.Equal(t, "fincen-person", response.FileType)
		require.Len(t, response.Entities, 3)

		// Export that file
		exported, err := scope.client.ExportFile(ctx, "fincen-person")
		require.NoError(t, err)
		require.Len(t, exported, 3)
	})
}

func TestClient_NonOKStatusAndContext(t *testing.T) {
	t.Run("IngestFile returns error on 413", func(t *testing.T) {
		var gotPath string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.EscapedPath()
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			_, _ = w.Write([]byte(`{"error":"request body exceeds 128 byte limit"}`))
		}))
		defer srv.Close()

		c := public.NewClient(srv.Client(), srv.URL)
		_, err := c.IngestFile(context.Background(), "my/custom", strings.NewReader("body"))
		require.ErrorContains(t, err, "status 413")
		require.ErrorContains(t, err, "request body exceeds 128 byte limit")
		require.Equal(t, "/v2/ingest/my%2Fcustom", gotPath)
	})

	t.Run("ExportFile returns error on 400", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"unknown file type"}`))
		}))
		defer srv.Close()

		c := public.NewClient(srv.Client(), srv.URL)
		_, err := c.ExportFile(context.Background(), "missing")
		require.ErrorContains(t, err, "status 400")
		require.ErrorContains(t, err, "unknown file type")
	})

	t.Run("ListInfo returns error on non-200 and respects canceled context", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found"}`))
		}))
		defer srv.Close()

		c := public.NewClient(srv.Client(), srv.URL)
		_, err := c.ListInfo(context.Background())
		require.ErrorContains(t, err, "status 404")
		require.ErrorContains(t, err, "not found")

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err = c.ListInfo(ctx)
		require.ErrorIs(t, err, context.Canceled)
	})

	t.Run("preserves body read error on non-200 response", func(t *testing.T) {
		httpClient := &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusBadRequest,
					Header:     make(http.Header),
					Body:       errReadCloser{err: context.Canceled},
				}, nil
			}),
		}

		c := public.NewClient(httpClient, "http://example.invalid")
		_, err := c.ListInfo(context.Background())
		require.ErrorContains(t, err, "status 400")
		require.ErrorIs(t, err, context.Canceled)
	})
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type errReadCloser struct{ err error }

func (e errReadCloser) Read([]byte) (int, error) { return 0, e.err }
func (e errReadCloser) Close() error             { return nil }

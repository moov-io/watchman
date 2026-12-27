package download_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/moov-io/base/log"
	"github.com/moov-io/watchman/pkg/download"

	"github.com/stretchr/testify/require"
)

func TestClient_GetFiles_InitialDir(t *testing.T) {
	logger := log.NewTestLogger()

	dl := download.New(logger, nil)
	require.NotNil(t, dl)

	ctx := context.Background()
	dir := filepath.Join("..", "sources", "ofac", "testdata")

	namesAndSources := make(map[string]string)
	namesAndSources["sdn.csv"] = "https://example.com"
	namesAndSources["alt.csv"] = "https://example.com"
	namesAndSources["sdn_comments.csv"] = "https://example.com"

	files, err := dl.GetFiles(ctx, dir, namesAndSources)
	require.NoError(t, err)
	require.Len(t, files, 3)

	require.NotNil(t, files["sdn.csv"])
	require.NotNil(t, files["alt.csv"])
	require.NotNil(t, files["sdn_comments.csv"])
}

func TestClient_DownloadFile(t *testing.T) {
	logger := log.NewTestLogger()

	dl := download.New(logger, nil)
	require.NotNil(t, dl)

	namesAndSources := map[string]string{
		"client": "file://client.go",
		"test":   "file://client_test.go",
	}

	files, err := dl.GetFiles(context.Background(), "", namesAndSources)
	require.NoError(t, err)
	require.Len(t, files, 2)

	require.NotNil(t, files["client"])
	require.NotNil(t, files["test"])

	require.NoError(t, files["client"].Close())
	require.NoError(t, files["test"].Close())
}

func TestClient_WithAdditionalHeaders(t *testing.T) {
	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Write([]byte("ok"))
	}))
	defer server.Close()

	dl := download.New(log.NewTestLogger(), server.Client(),
		download.WithAdditionalHeaders(map[string]string{"Authorization": "Token abc123"}))

	files, err := dl.GetFiles(context.Background(), "", map[string]string{
		"list.json": server.URL + "/list.json",
	})
	require.NoError(t, err)
	require.Len(t, files, 1)
	t.Cleanup(func() { files.Close() })

	body, err := io.ReadAll(files["list.json"])
	require.NoError(t, err)
	require.Equal(t, "ok", string(body))
	require.Equal(t, "Token abc123", gotAuth)
}

func TestClient_ErrorStatusIsNotAFile(t *testing.T) {
	for _, status := range []int{http.StatusForbidden, http.StatusNotFound} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				w.Write([]byte("<html><body><h1>error page</h1></body></html>"))
			}))
			t.Cleanup(server.Close)

			dl := download.New(log.NewTestLogger(), server.Client())

			files, err := dl.GetFiles(context.Background(), "", map[string]string{
				"sdn.csv": server.URL + "/sdn.csv",
			})
			require.Error(t, err)
			require.Contains(t, err.Error(), "sdn.csv")
			require.Contains(t, err.Error(), fmt.Sprintf("HTTP status %d", status))
			require.Empty(t, files, "a %d response must not be returned as the list file", status)
			require.NoError(t, files.Close())
		})
	}
}

func TestClient_GetFiles_PartialDownloadFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sdn.csv" {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("not found"))
			return
		}
		w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	dl := download.New(log.NewTestLogger(), server.Client())
	files, err := dl.GetFiles(context.Background(), "", map[string]string{
		"sdn.csv":          server.URL + "/sdn.csv",
		"add.csv":          server.URL + "/add.csv",
		"alt.csv":          server.URL + "/alt.csv",
		"sdn_comments.csv": server.URL + "/sdn_comments.csv",
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "sdn.csv")
	require.Empty(t, files)
	require.NoError(t, files.Close())
}

func TestClient_GetFiles_LocalFilesDoNotMaskFailedDownload(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "add.csv"), []byte("add"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "alt.csv"), []byte("alt"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sdn_comments.csv"), []byte("comments"), 0o600))

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("not found"))
	}))
	t.Cleanup(server.Close)

	dl := download.New(log.NewTestLogger(), server.Client())
	files, err := dl.GetFiles(context.Background(), dir, map[string]string{
		"sdn.csv":          server.URL + "/sdn.csv",
		"add.csv":          server.URL + "/add.csv",
		"alt.csv":          server.URL + "/alt.csv",
		"sdn_comments.csv": server.URL + "/sdn_comments.csv",
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "sdn.csv")
	require.Empty(t, files)
	require.NoError(t, files.Close())
}

type closeRecorder struct {
	n   int
	err error
}

func (c *closeRecorder) Read([]byte) (int, error) { return 0, io.EOF }

func (c *closeRecorder) Close() error {
	c.n++
	return c.err
}

func TestFiles_Close_ClosesAll(t *testing.T) {
	a := &closeRecorder{err: errors.New("a")}
	b := &closeRecorder{}
	fs := download.Files{
		"a.csv": a,
		"b.csv": b,
	}

	err := fs.Close()
	require.Error(t, err)
	require.Contains(t, err.Error(), "a.csv")
	require.Equal(t, 1, a.n)
	require.Equal(t, 1, b.n)
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestClient_CanceledContextDoesNotRetry(t *testing.T) {
	var attempts atomic.Int32
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			attempts.Add(1)
			return nil, errors.New("unexpected transport call")
		}),
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	dl := download.New(log.NewTestLogger(), httpClient)
	files, err := dl.GetFiles(ctx, "", map[string]string{
		"sdn.csv": "https://example.invalid/sdn.csv",
	})
	require.ErrorIs(t, err, context.Canceled)
	require.Empty(t, files)
	require.Equal(t, int32(0), attempts.Load())
}

func TestClient_CancelsBetweenRetries(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)

		firstAttempt := make(chan struct{})
		var attempts atomic.Int32
		httpClient := &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if attempts.Add(1) == 1 {
					close(firstAttempt)
				}
				return nil, errors.New("temporary network error")
			}),
		}

		type result struct {
			files download.Files
			err   error
		}
		done := make(chan result, 1)
		dl := download.New(log.NewTestLogger(), httpClient)
		go func() {
			files, err := dl.GetFiles(ctx, "", map[string]string{
				"sdn.csv": "https://example.invalid/sdn.csv",
			})
			done <- result{files: files, err: err}
		}()

		<-firstAttempt
		// Wait until retryDownload is durably blocked inside its 100ms retry wait.
		synctest.Wait()

		waitStart := time.Now()
		cancel()
		res := <-done
		elapsed := time.Since(waitStart)

		require.ErrorIs(t, res.err, context.Canceled)
		require.Empty(t, res.files)
		require.Equal(t, int32(1), attempts.Load())
		require.Less(t, elapsed, 100*time.Millisecond)
	})
}

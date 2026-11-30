// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package ofac

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moov-io/base/log"
	"github.com/stretchr/testify/require"
)

func TestDownloader(t *testing.T) {
	if testing.Short() {
		return
	}

	files, err := Download(context.Background(), log.NewNopLogger(), "")
	require.NoError(t, err)
	require.Len(t, files, 4)

	for fn := range files {
		name := strings.ToLower(filepath.Base(fn))
		switch name {
		case "add.csv", "alt.csv", "sdn.csv", "sdn_comments.csv":
			continue
		default:
			t.Errorf("unknown file %s", name)
		}
	}
}

func TestDownloader__initialDir(t *testing.T) {
	dir := t.TempDir()

	mk := func(name, body string) {
		t.Helper()
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	}

	mk("add.csv", "file=add.csv")
	mk("alt.csv", "file=alt.csv")
	mk("sdn.csv", "file=sdn.csv")
	mk("sdn_comments.csv", "file=sdn_comments.csv")

	files, err := Download(context.Background(), log.NewNopLogger(), dir)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, files.Close()) })
	require.Len(t, files, 4)

	body, err := io.ReadAll(files["sdn.csv"])
	require.NoError(t, err)
	require.Equal(t, "file=sdn.csv", string(body))
}

func TestDownload_MissingSDNFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "sdn.csv") {
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte("not found"))
			return
		}
		w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	t.Setenv("OFAC_DOWNLOAD_TEMPLATE", server.URL+"/%s")

	files, err := Download(context.Background(), log.NewNopLogger(), "")
	require.Error(t, err)
	require.Contains(t, err.Error(), "sdn.csv")
	require.Empty(t, files)
	require.NoError(t, files.Close())
}

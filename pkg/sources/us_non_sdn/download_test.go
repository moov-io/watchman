// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package us_non_sdn

import (
	"context"
	"io"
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
		case "cons_prim.csv", "cons_add.csv", "cons_alt.csv", "cons_comments.csv":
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
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
	}

	mk("CONS_PRIM.CSV", "file=CONS_PRIM.CSV")
	mk("CONS_ADD.CSV", "file=CONS_ADD.CSV")
	mk("CONS_ALT.CSV", "file=CONS_ALT.CSV")
	mk("CONS_COMMENTS.CSV", "file=CONS_COMMENTS.CSV")

	files, err := Download(context.Background(), log.NewNopLogger(), dir)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, files.Close()) })
	require.Len(t, files, 4)

	body, err := io.ReadAll(files["CONS_PRIM.CSV"])
	require.NoError(t, err)
	require.Equal(t, "file=CONS_PRIM.CSV", string(body))
}

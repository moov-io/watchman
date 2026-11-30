package watchman

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMigrationsByDatabase(t *testing.T) {
	check := func(t *testing.T, fsys fs.FS, suffix string) {
		t.Helper()

		names, err := fs.Glob(fsys, "migrations/*")
		require.NoError(t, err)
		require.NotEmpty(t, names)

		for _, name := range names {
			require.True(t, strings.HasSuffix(name, suffix), "%s in the %s migrations", name, suffix)
		}
	}

	check(t, MySQLMigrations, ".up.mysql.sql")
	check(t, PostgresMigrations, ".up.postgres.sql")
}

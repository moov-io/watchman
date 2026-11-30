package db

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPing(t *testing.T) {
	ForEachDatabase(t, func(db DB) {
		err := db.Ping()
		require.NoError(t, err)
	})
}

func TestRebindOptions(t *testing.T) {
	query := "SELECT * FROM list_entity_versions WHERE list_name = ? AND source_id = ?"

	pg := &db{onQuery: func(q string) string { return q }}
	require.NoError(t, PostgresRebind()(pg))
	require.Equal(t, "SELECT * FROM list_entity_versions WHERE list_name = $1 AND source_id = $2", pg.onQuery(query))

	my := &db{onQuery: func(q string) string { return q }}
	require.NoError(t, MySQLRebind()(my))
	require.Equal(t, query, my.onQuery(query))
}

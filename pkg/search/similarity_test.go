package search_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/moov-io/watchman/internal/ofactest"
	"github.com/moov-io/watchman/pkg/search"

	"github.com/stretchr/testify/require"
)

func TestSimilarity_EmptyQuery(t *testing.T) {
	var query search.Entity[search.Value]
	index := ofactest.FindEntity(t, "47371")

	got := search.Similarity(query, index)
	require.InDelta(t, 0.0, got, 0.001)
}

func TestSimilarity_LeadingExPrefix(t *testing.T) {
	// Exact listed names that start with "EX-" used to score 0 because SplitExNames
	// treated the prefix as a former-name marker and emptied PreparedFields.Name.
	cases := []struct {
		name string
		typ  search.EntityType
	}{
		{"EX-CLE SOLUCIONES BIOMETRICAS C.A.", search.EntityBusiness},
		{"EX CLE SOLUCIONES BIOMETRICAS", search.EntityBusiness},
		{"EX-35011", search.EntityAircraft},
		{"EX 35011", search.EntityAircraft},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			index := search.Entity[search.Value]{Name: tc.name, Type: tc.typ}.Normalize()
			query := search.Entity[search.Value]{Name: tc.name, Type: tc.typ}.Normalize()
			require.NotEmpty(t, query.PreparedFields.Name)
			require.Equal(t, query.PreparedFields.Name, index.PreparedFields.Name)
			require.InDelta(t, 0.855, search.Similarity(query, index), 0.001)
		})
	}
}

func TestSimilarityDebug_FromJSON(t *testing.T) {
	query := readEntity(t, "1-query.json").Normalize()
	index := readEntity(t, "1-index.json").Normalize()

	var buf bytes.Buffer
	got := search.DebugSimilarity(&buf, query, index)
	t.Logf("%.2f - %v (%v)", got, query.Name, index.Name)
	text := buf.String()
	fmt.Println(text)

	// "Mohamed Salem" is an exact alternate of the indexed primary. It scores
	// like any other exact name-only match; the old 0.690 figure was that
	// score times the mistaken 0.85 close-enough penalty.
	require.InDelta(t, got, 0.812, 0.001)
	require.Contains(t, text, "match")
	require.Contains(t, text, "token-pairs")
	require.NotContains(t, text, "search.ScorePiece")
}

func TestSimilarity_ExactAltNameEqualsExactPrimary(t *testing.T) {
	// Issue 1227: an exact query on an alternate name must score the same as
	// an exact query on the primary. These names share no terms, so the
	// close-enough check used to penalize only the alternate.
	index := search.Entity[search.Value]{
		Type: search.EntityBusiness,
		Name: "Blue Mountain Trading Company",
		Business: &search.Business{
			Name:     "Blue Mountain Trading Company",
			AltNames: []string{"Red Harbor Shipping"},
		},
	}.Normalize()

	score := func(name string) float64 {
		t.Helper()
		query := search.Entity[search.Value]{
			Type:     search.EntityBusiness,
			Name:     name,
			Business: &search.Business{Name: name},
		}.Normalize()
		return search.Similarity(query, index)
	}

	primaryScore := score("Blue Mountain Trading Company")
	altScore := score("Red Harbor Shipping")
	require.InDelta(t, 0.812, primaryScore, 0.001)
	require.Equal(t, primaryScore, altScore)
}

func TestSimilarity_SourceID(t *testing.T) {
	query := search.Entity[search.Value]{
		SourceID: "abc",
	}
	index := readEntity(t, "1-index.json").Normalize()

	got := search.Similarity(query, index)
	require.InDelta(t, 0.0, got, 0.001)

	// make SourceID match
	query.SourceID = index.SourceID

	got = search.Similarity(query, index)
	require.InDelta(t, 1.0, got, 0.001)
}

func readEntity(tb testing.TB, name string) search.Entity[search.Value] {
	tb.Helper()

	bs, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(tb, err)

	var entity search.Entity[search.Value]
	err = json.Unmarshal(bs, &entity)
	require.NoError(tb, err)

	return entity
}

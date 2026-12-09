// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package search

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/moov-io/watchman/internal/api"
	"github.com/moov-io/watchman/pkg/search"

	"github.com/stretchr/testify/require"
)

// parseProbeQuery reads a /v2/search query through the API parser.
func parseProbeQuery(t *testing.T, rawQuery string) search.Entity[search.Value] {
	t.Helper()
	req := httptest.NewRequest("GET", "/v2/search?"+rawQuery, nil)
	q := &api.QueryParams{Values: req.URL.Query()}
	query, err := readSearchRequest(context.Background(), nil, q)
	require.NoError(t, err)
	require.NotNil(t, query.Person)
	return query.Normalize()
}

// TestGovernmentIDOrder_UniqueIDBoost checks that a query with a passport and a tax ID
// that both match exactly gets the same score for every letter case of the tax key.
func TestGovernmentIDOrder_UniqueIDBoost(t *testing.T) {
	index := search.Entity[search.Value]{
		Type: search.EntityPerson,
		Name: "IVAN PETROV",
		Person: &search.Person{
			Name: "IVAN PETROV",
			GovernmentIDs: []search.GovernmentID{
				{Type: search.GovernmentIDPassport, Country: "RU", Identifier: "1234567"},
				{Type: search.GovernmentIDTax, Country: "RU", Identifier: "7654321"},
			},
		},
	}.Normalize()

	for _, taxKey := range []string{"gov_tax-id", "gov_TAX-ID", "gov_Tax-Id", "gov_tax", "gov_TAX"} {
		for _, order := range []string{"passport-first", "tax-first"} {
			t.Run(taxKey+"/"+order, func(t *testing.T) {
				params := "type=person&name=ivan+petrov&gov_passport=RU:1234567&" + taxKey + "=RU:7654321"
				if order == "tax-first" {
					params = "type=person&name=ivan+petrov&" + taxKey + "=RU:7654321&gov_passport=RU:1234567"
				}
				query := parseProbeQuery(t, params)
				require.Equal(t, 1.0, search.Similarity(query, index))
			})
		}
	}
}

// TestGovernmentIDOrder_TaxIDNotUnique checks that a tax ID in any letter case
// does not get the unique-identity boost.
func TestGovernmentIDOrder_TaxIDNotUnique(t *testing.T) {
	index := search.Entity[search.Value]{
		Type: search.EntityPerson,
		Name: "IVAN PETROV",
		Person: &search.Person{
			Name: "IVAN PETROV",
			GovernmentIDs: []search.GovernmentID{
				{Type: search.GovernmentIDTax, Country: "RU", Identifier: "7654321"},
			},
		},
	}.Normalize()

	var scores []float64
	for _, taxKey := range []string{"gov_tax-id", "gov_TAX-ID", "gov_Tax-Id"} {
		query := parseProbeQuery(t, "type=person&name=ivan+petrov&"+taxKey+"=RU:7654321")
		score := search.Similarity(query, index)
		t.Logf("%s score=%.4f", taxKey, score)
		scores = append(scores, score)
	}
	for _, s := range scores {
		require.Equal(t, scores[0], s, fmt.Sprintf("scores: %v", scores))
		require.Less(t, s, 1.0)
	}
}

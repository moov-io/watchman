// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package mcp

import (
	"context"
	"encoding/json"
	"math"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/moov-io/base/log"
	"github.com/moov-io/watchman/internal/config"
	"github.com/moov-io/watchman/internal/index"
	"github.com/moov-io/watchman/internal/ofactest"
	"github.com/moov-io/watchman/internal/search"
	pubsearch "github.com/moov-io/watchman/pkg/search"
	"github.com/stretchr/testify/require"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	logger := log.NewTestLogger()
	indexedLists := index.NewLists(nil)
	searchConfig := search.DefaultConfig()
	svc, err := search.NewService(logger, searchConfig, nil, indexedLists)
	require.NoError(t, err)

	dl := ofactest.GetDownloader(t)
	stats, err := dl.RefreshAll(context.Background())
	require.NoError(t, err)
	indexedLists.Update(stats)

	srv, err := NewServer(logger, svc, config.MCPConfig{})
	require.NoError(t, err)
	return srv
}

func TestSearchEntities_ReturnsSearchResponse(t *testing.T) {
	srv := newTestServer(t)

	result, _, err := srv.HandleSearchEntities(context.Background(), &mcpsdk.CallToolRequest{}, SearchEntitiesRequest{
		Request: SearchEntityRequest{Name: "Logan", Type: pubsearch.EntityPerson},
	})
	require.NoError(t, err)
	require.Len(t, result.Content, 1)

	text := result.Content[0].(*mcpsdk.TextContent).Text
	var resp pubsearch.SearchResponse
	require.NoError(t, json.Unmarshal([]byte(text), &resp))

	require.NotNil(t, resp.Query)
}

func TestSearchEntities_IncludeDetails_PopulatesScorePieces(t *testing.T) {
	srv := newTestServer(t)

	includeDetails := true
	minMatch := 0.50

	result, _, err := srv.HandleSearchEntities(context.Background(), &mcpsdk.CallToolRequest{}, SearchEntitiesRequest{
		Request:        SearchEntityRequest{Name: "Logan", Type: pubsearch.EntityPerson},
		MinMatch:       &minMatch,
		IncludeDetails: &includeDetails,
	})
	require.NoError(t, err)
	require.Len(t, result.Content, 1)

	text := result.Content[0].(*mcpsdk.TextContent).Text
	var resp pubsearch.SearchResponse
	require.NoError(t, json.Unmarshal([]byte(text), &resp))

	require.NotEmpty(t, resp.Entities, "expected at least one match for 'Logan'")

	// When includeDetails=true, every returned entity must carry SimilarityScore pieces.
	for _, entity := range resp.Entities {
		require.NotEmpty(t, entity.Details.Pieces,
			"entity %s/%s should have Details.Pieces when includeDetails=true",
			entity.Source, entity.SourceID)
	}
}

func TestSearchEntities_IncludeDetails_FalseOmitsPieces(t *testing.T) {
	srv := newTestServer(t)

	includeDetails := false
	minMatch := 0.50

	result, _, err := srv.HandleSearchEntities(context.Background(), &mcpsdk.CallToolRequest{}, SearchEntitiesRequest{
		Request:        SearchEntityRequest{Name: "Logan", Type: pubsearch.EntityPerson},
		MinMatch:       &minMatch,
		IncludeDetails: &includeDetails,
	})
	require.NoError(t, err)

	text := result.Content[0].(*mcpsdk.TextContent).Text
	var resp pubsearch.SearchResponse
	require.NoError(t, json.Unmarshal([]byte(text), &resp))

	require.NotEmpty(t, resp.Entities)
	for _, entity := range resp.Entities {
		require.Empty(t, entity.Details.Pieces,
			"Details.Pieces should be empty when includeDetails=false")
	}
}

func TestSearchEntities_SwiftBIC(t *testing.T) {
	srv := newTestServer(t)

	minMatch := 0.80
	limit := 5
	result, _, err := srv.HandleSearchEntities(context.Background(), &mcpsdk.CallToolRequest{}, SearchEntitiesRequest{
		Request:  SearchEntityRequest{SwiftBICs: []string{"HNRBBY2X"}},
		Limit:    &limit,
		MinMatch: &minMatch,
	})
	require.NoError(t, err)
	require.Len(t, result.Content, 1)

	text := result.Content[0].(*mcpsdk.TextContent).Text
	var resp pubsearch.SearchResponse
	require.NoError(t, json.Unmarshal([]byte(text), &resp))
	require.NotEmpty(t, resp.Entities)
	require.Equal(t, "12028", resp.Entities[0].SourceID)
	require.InDelta(t, 1.0, resp.Entities[0].Match, 0.001)
	require.Contains(t, resp.Entities[0].SwiftBICs, "HNRBBY2X")
}

func TestSearchEntities_AlgorithmSoundex(t *testing.T) {
	srv := newTestServer(t)

	alg := "soundex"
	result, _, err := srv.HandleSearchEntities(context.Background(), &mcpsdk.CallToolRequest{}, SearchEntitiesRequest{
		Request:   SearchEntityRequest{Name: "Logan", Type: pubsearch.EntityPerson},
		Algorithm: &alg,
	})
	require.NoError(t, err)
	require.Len(t, result.Content, 1)
}

func TestSearchEntities_AlgorithmSoftBidist(t *testing.T) {
	srv := newTestServer(t)

	alg := "soft-bidist"
	result, _, err := srv.HandleSearchEntities(context.Background(), &mcpsdk.CallToolRequest{}, SearchEntitiesRequest{
		Request:   SearchEntityRequest{Name: "Logan", Type: pubsearch.EntityPerson},
		Algorithm: &alg,
	})
	require.NoError(t, err)
	require.Len(t, result.Content, 1)
}

func TestSearchEntities_AlgorithmInvalid(t *testing.T) {
	srv := newTestServer(t)

	alg := "levenshtein"
	_, _, err := srv.HandleSearchEntities(context.Background(), &mcpsdk.CallToolRequest{}, SearchEntitiesRequest{
		Request:   SearchEntityRequest{Name: "Logan", Type: pubsearch.EntityPerson},
		Algorithm: &alg,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "unknown algorithm")
}

func TestSearchEntities_MinMatchValidation(t *testing.T) {
	srv := newTestServer(t)

	cases := []struct {
		name        string
		minMatch    float64
		errContains string
	}{
		{name: "NaN", minMatch: math.NaN(), errContains: "invalid minMatch value"},
		{name: "PosInf", minMatch: math.Inf(1), errContains: "invalid minMatch value"},
		{name: "NegInf", minMatch: math.Inf(-1), errContains: "invalid minMatch value"},
		{name: "negative", minMatch: -0.1, errContains: "minMatch must be between"},
		{name: "above one", minMatch: 1.5, errContains: "minMatch must be between"},
		{name: "zero", minMatch: 0.0},
		{name: "one", minMatch: 1.0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := tc.minMatch
			_, _, err := srv.HandleSearchEntities(context.Background(), &mcpsdk.CallToolRequest{}, SearchEntitiesRequest{
				Request:  SearchEntityRequest{Name: "Logan", Type: pubsearch.EntityPerson},
				MinMatch: &m,
			})
			if tc.errContains != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), tc.errContains)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestSearchEntities_LimitValidationAndClamp(t *testing.T) {
	srv := newTestServer(t)

	for _, bad := range []int{0, -5} {
		limit := bad
		_, _, err := srv.HandleSearchEntities(context.Background(), &mcpsdk.CallToolRequest{}, SearchEntitiesRequest{
			Request: SearchEntityRequest{Name: "Logan", Type: pubsearch.EntityPerson},
			Limit:   &limit,
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "limit must be positive")
	}

	huge := 5000
	result, _, err := srv.HandleSearchEntities(context.Background(), &mcpsdk.CallToolRequest{}, SearchEntitiesRequest{
		Request: SearchEntityRequest{Name: "a", Type: pubsearch.EntityPerson},
		Limit:   &huge,
	})
	require.NoError(t, err)

	var resp pubsearch.SearchResponse
	require.NoError(t, json.Unmarshal([]byte(result.Content[0].(*mcpsdk.TextContent).Text), &resp))
	require.LessOrEqual(t, len(resp.Entities), maxSearchLimit)
}

func TestSearchEntities_DefaultsSubstructsForAllTypes(t *testing.T) {
	srv := newTestServer(t)

	cases := []struct {
		rawType pubsearch.EntityType
		check   func(t *testing.T, q pubsearch.Entity[pubsearch.Value])
	}{
		{
			rawType: " Person ",
			check: func(t *testing.T, q pubsearch.Entity[pubsearch.Value]) {
				require.Equal(t, pubsearch.EntityPerson, q.Type)
				require.NotNil(t, q.Person)
				require.Equal(t, "Test Name", q.Person.Name)
			},
		},
		{
			rawType: " Business ",
			check: func(t *testing.T, q pubsearch.Entity[pubsearch.Value]) {
				require.Equal(t, pubsearch.EntityBusiness, q.Type)
				require.NotNil(t, q.Business)
				require.Equal(t, "Test Name", q.Business.Name)
			},
		},
		{
			rawType: "organization",
			check: func(t *testing.T, q pubsearch.Entity[pubsearch.Value]) {
				require.Equal(t, pubsearch.EntityOrganization, q.Type)
				require.NotNil(t, q.Organization)
				require.Equal(t, "Test Name", q.Organization.Name)
			},
		},
		{
			rawType: "aircraft",
			check: func(t *testing.T, q pubsearch.Entity[pubsearch.Value]) {
				require.Equal(t, pubsearch.EntityAircraft, q.Type)
				require.NotNil(t, q.Aircraft)
				require.Equal(t, "Test Name", q.Aircraft.Name)
			},
		},
		{
			rawType: "vessel",
			check: func(t *testing.T, q pubsearch.Entity[pubsearch.Value]) {
				require.Equal(t, pubsearch.EntityVessel, q.Type)
				require.NotNil(t, q.Vessel)
				require.Equal(t, "Test Name", q.Vessel.Name)
			},
		},
	}

	for _, tc := range cases {
		t.Run(string(tc.rawType), func(t *testing.T) {
			result, _, err := srv.HandleSearchEntities(context.Background(), &mcpsdk.CallToolRequest{}, SearchEntitiesRequest{
				Request: SearchEntityRequest{Name: " Test Name ", Type: tc.rawType},
			})
			require.NoError(t, err)

			var resp pubsearch.SearchResponse
			require.NoError(t, json.Unmarshal([]byte(result.Content[0].(*mcpsdk.TextContent).Text), &resp))
			tc.check(t, resp.Query)
		})
	}
}

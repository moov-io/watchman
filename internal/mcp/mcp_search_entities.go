// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/moov-io/watchman/internal/search"
	pubsearch "github.com/moov-io/watchman/pkg/search"
)

const (
	defaultSearchLimit = 10
	maxSearchLimit     = 100
)

type SearchEntityRequest struct {
	Name   string               `json:"name,omitempty" jsonschema:"Entity name"`
	Type   pubsearch.EntityType `json:"entityType,omitempty" jsonschema:"Entity type (person, business, organization, aircraft, vessel)"`
	Source pubsearch.SourceList `json:"sourceList,omitempty" jsonschema:"Source list"`

	SourceID string `json:"sourceID,omitempty" jsonschema:"Source data identifier"`

	Person       *pubsearch.Person       `json:"person,omitempty" jsonschema:"Person details"`
	Business     *pubsearch.Business     `json:"business,omitempty" jsonschema:"Business details"`
	Organization *pubsearch.Organization `json:"organization,omitempty" jsonschema:"Organization details"`
	Aircraft     *pubsearch.Aircraft     `json:"aircraft,omitempty" jsonschema:"Aircraft details"`
	Vessel       *pubsearch.Vessel       `json:"vessel,omitempty" jsonschema:"Vessel details"`

	Contact         pubsearch.ContactInfo     `json:"contact,omitempty" jsonschema:"Contact information"`
	Addresses       []pubsearch.Address       `json:"addresses,omitempty" jsonschema:"Addresses"`
	CryptoAddresses []pubsearch.CryptoAddress `json:"cryptoAddresses,omitempty" jsonschema:"Crypto addresses"`
	SwiftBICs       []string                  `json:"swiftBICs,omitempty" jsonschema:"ISO 9362 SWIFT/BIC codes"`

	Affiliations   []pubsearch.Affiliation    `json:"affiliations,omitempty" jsonschema:"Affiliations"`
	SanctionsInfo  *pubsearch.SanctionsInfo   `json:"sanctionsInfo,omitempty" jsonschema:"Sanctions information"`
	HistoricalInfo []pubsearch.HistoricalInfo `json:"historicalInfo,omitempty" jsonschema:"Historical information"`

	SourceData pubsearch.Value `json:"sourceData,omitempty" jsonschema:"Original source data"`
}

type SearchEntitiesRequest struct {
	Request SearchEntityRequest `json:"request" jsonschema:"Entity search request object"`

	Limit    *int     `json:"limit,omitempty" jsonschema:"Maximum number of results to return (default 10)"`
	MinMatch *float64 `json:"minMatch,omitempty" jsonschema:"Minimum match score threshold (default 0.0)"`

	IncludeDetails *bool `json:"includeDetails,omitempty" jsonschema:"Include typed score breakdown per result (name token pairs, step deltas, field pieces)"`

	Algorithm *string `json:"algorithm,omitempty" jsonschema:"String matching algorithm: jaro-winkler (default), soundex, soft-bidist, soft-bisim, editex, nsim, nsim-3, double-metaphone, or beider-morse"`
}

func (s *Server) HandleSearchEntities(ctx context.Context, req *mcp.CallToolRequest, args SearchEntitiesRequest) (*mcp.CallToolResult, any, error) {
	entityType := pubsearch.EntityType(strings.TrimSpace(strings.ToLower(string(args.Request.Type))))
	name := strings.TrimSpace(args.Request.Name)

	searchReq := pubsearch.Entity[pubsearch.Value]{
		Name:            name,
		Type:            entityType,
		Source:          args.Request.Source,
		SourceID:        args.Request.SourceID,
		Person:          args.Request.Person,
		Business:        args.Request.Business,
		Organization:    args.Request.Organization,
		Aircraft:        args.Request.Aircraft,
		Vessel:          args.Request.Vessel,
		Contact:         args.Request.Contact,
		Addresses:       args.Request.Addresses,
		CryptoAddresses: args.Request.CryptoAddresses,
		SwiftBICs:       args.Request.SwiftBICs,
		Affiliations:    args.Request.Affiliations,
		SanctionsInfo:   args.Request.SanctionsInfo,
		HistoricalInfo:  args.Request.HistoricalInfo,
		SourceData:      args.Request.SourceData,
	}

	// Set default entity details if not provided, matching /v2/search
	switch entityType {
	case pubsearch.EntityPerson:
		if searchReq.Person == nil {
			searchReq.Person = &pubsearch.Person{Name: name}
		}
	case pubsearch.EntityBusiness:
		if searchReq.Business == nil {
			searchReq.Business = &pubsearch.Business{Name: name}
		}
	case pubsearch.EntityOrganization:
		if searchReq.Organization == nil {
			searchReq.Organization = &pubsearch.Organization{Name: name}
		}
	case pubsearch.EntityAircraft:
		if searchReq.Aircraft == nil {
			searchReq.Aircraft = &pubsearch.Aircraft{Name: name}
		}
	case pubsearch.EntityVessel:
		if searchReq.Vessel == nil {
			searchReq.Vessel = &pubsearch.Vessel{Name: name}
		}
	}

	opts := search.SearchOpts{
		Limit:    defaultSearchLimit,
		MinMatch: 0.0,
	}

	if args.Limit != nil {
		if *args.Limit <= 0 {
			return nil, nil, errors.New("limit must be positive")
		}
		opts.Limit = min(*args.Limit, maxSearchLimit)
	}
	if args.MinMatch != nil {
		m := *args.MinMatch
		if math.IsNaN(m) || math.IsInf(m, 0) {
			return nil, nil, errors.New("invalid minMatch value")
		}
		if m < 0 || m > 1 {
			return nil, nil, errors.New("minMatch must be between 0.0 and 1.0")
		}
		opts.MinMatch = m
	}
	if args.IncludeDetails != nil && *args.IncludeDetails {
		opts.Debug = true
	}
	if args.Algorithm != nil {
		alg, err := pubsearch.ParseStringMatchAlgorithm(*args.Algorithm)
		if err != nil {
			return nil, nil, err
		}
		opts.Algorithm = alg
	}

	// Normalize the request
	searchReq = searchReq.Normalize()

	// Perform the search
	entities, err := s.service.Search(ctx, searchReq, opts)
	if err != nil {
		return nil, nil, fmt.Errorf("search failed: %w", err)
	}

	// Ensure entities is not nil for JSON marshaling
	if entities == nil {
		entities = []pubsearch.SearchedEntity[pubsearch.Value]{}
	}

	resp := pubsearch.SearchResponse{
		Query:    searchReq,
		Entities: entities,
	}

	responseJSON, err := json.Marshal(resp)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal response: %w", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(responseJSON)},
		},
	}, nil, nil
}

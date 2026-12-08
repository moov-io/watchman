// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package search

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsUniqueIdentityType_LetterCase(t *testing.T) {
	for _, typ := range []GovernmentIDType{"tax-id", "TAX-ID", "Tax-Id", "business-registration", "BUSINESS-REGISTRATION", "commercial-registry", "COMMERCIAL-REGISTRY"} {
		require.False(t, isUniqueIdentityType(typ), string(typ))
	}
	for _, typ := range []GovernmentIDType{GovernmentIDPassport, "PASSPORT", GovernmentIDNational, "NATIONAL-ID"} {
		require.True(t, isUniqueIdentityType(typ), string(typ))
	}
}

func TestExactIDs_PreferUniqueIDMatch(t *testing.T) {
	tax := GovernmentID{Type: GovernmentIDTax, Country: "RU", Identifier: "2"}
	taxUpper := GovernmentID{Type: "TAX-ID", Country: "RU", Identifier: "2"}
	passport := GovernmentID{Type: GovernmentIDPassport, Country: "RU", Identifier: "1"}

	t.Run("person", func(t *testing.T) {
		index := &Person{GovernmentIDs: []GovernmentID{passport, tax}}
		for _, q := range []*Person{
			{GovernmentIDs: []GovernmentID{tax, passport}},
			{GovernmentIDs: []GovernmentID{passport, tax}},
			{GovernmentIDs: []GovernmentID{taxUpper, passport}},
			{GovernmentIDs: []GovernmentID{passport, taxUpper}},
		} {
			got := comparePersonExactIDs(nil, q, index, 1.0)
			require.True(t, got.UniqueIdentity)
		}
		got := comparePersonExactIDs(nil, &Person{GovernmentIDs: []GovernmentID{taxUpper}}, index, 1.0)
		require.True(t, got.Matched)
		require.False(t, got.UniqueIdentity)
	})

	t.Run("business", func(t *testing.T) {
		index := &Business{GovernmentIDs: []GovernmentID{passport, tax}}
		for _, q := range []*Business{
			{GovernmentIDs: []GovernmentID{tax, passport}},
			{GovernmentIDs: []GovernmentID{taxUpper, passport}},
		} {
			got := compareBusinessExactIDs(nil, q, index, 1.0)
			require.True(t, got.UniqueIdentity)
		}
	})

	t.Run("organization", func(t *testing.T) {
		index := &Organization{GovernmentIDs: []GovernmentID{passport, tax}}
		for _, q := range []*Organization{
			{GovernmentIDs: []GovernmentID{tax, passport}},
			{GovernmentIDs: []GovernmentID{taxUpper, passport}},
		} {
			got := compareOrgExactIDs(nil, q, index, 1.0)
			require.True(t, got.UniqueIdentity)
		}
	})
}

// TestConflictingGovernmentIDs_LetterCase checks that a known government ID type
// gives the same conflict result in any letter case. An index record can store
// the type in upper case (for example "TAX-ID" from a Senzing file). Custom type
// names keep case-sensitive matching.
func TestConflictingGovernmentIDs_LetterCase(t *testing.T) {
	id := func(typ GovernmentIDType, num string) GovernmentID {
		return GovernmentID{Type: typ, Identifier: num}
	}

	for _, queryType := range []GovernmentIDType{"tax-id", "TAX-ID"} {
		for _, indexType := range []GovernmentIDType{"tax-id", "TAX-ID"} {
			require.True(t, conflictingGovernmentIDs([]GovernmentID{id(queryType, "1")}, []GovernmentID{id(indexType, "2")}),
				"query %s, index %s: different numbers must conflict", queryType, indexType)
			require.False(t, conflictingGovernmentIDs([]GovernmentID{id(queryType, "1")}, []GovernmentID{id(indexType, "1")}),
				"query %s, index %s: the same number must not conflict", queryType, indexType)
		}
	}

	// A query with two spellings of the same known type: one number matches.
	require.False(t, conflictingGovernmentIDs([]GovernmentID{id("TAX-ID", "1"), id("tax-id", "2")}, []GovernmentID{id("tax-id", "2")}))
	// The matching number has the other spelling than the index.
	require.False(t, conflictingGovernmentIDs([]GovernmentID{id("tax-id", "2"), id("TAX-ID", "1")}, []GovernmentID{id("tax-id", "1")}))
	require.True(t, conflictingGovernmentIDs([]GovernmentID{id("tax-id", "2"), id("TAX-ID", "3")}, []GovernmentID{id("tax-id", "1")}))

	// Custom type names keep their letter case.
	require.False(t, conflictingGovernmentIDs([]GovernmentID{id("Custom", "1")}, []GovernmentID{id("custom", "2")}))
}

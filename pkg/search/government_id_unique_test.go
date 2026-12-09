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

// TestEmptyGovernmentID_NoUniqueBoost checks that a government ID with an empty
// identifier (for example "", "-", or " - ") does not give the unique-identity
// boost. Two entities with different names must not get a score of 1.0 from an
// empty ID, in any order of the IDs and for person, business, and organization.
func TestEmptyGovernmentID_NoUniqueBoost(t *testing.T) {
	tax := GovernmentID{Type: GovernmentIDTax, Country: "RU", Identifier: "2"}

	person := func(name string, ids ...GovernmentID) Entity[Value] {
		return Entity[Value]{Type: EntityPerson, Person: &Person{Name: name, GovernmentIDs: ids}}.Normalize()
	}
	business := func(name string, ids ...GovernmentID) Entity[Value] {
		return Entity[Value]{Type: EntityBusiness, Business: &Business{Name: name, GovernmentIDs: ids}}.Normalize()
	}
	org := func(name string, ids ...GovernmentID) Entity[Value] {
		return Entity[Value]{Type: EntityOrganization, Organization: &Organization{Name: name, GovernmentIDs: ids}}.Normalize()
	}

	for _, empty := range []string{"", "-", " - "} {
		pass := GovernmentID{Type: GovernmentIDPassport, Country: "RU", Identifier: empty}
		cases := []struct {
			name   string
			q, idx []GovernmentID
		}{
			{"passport only", []GovernmentID{pass}, []GovernmentID{pass}},
			{"passport before tax", []GovernmentID{pass, tax}, []GovernmentID{pass, tax}},
			{"tax before passport", []GovernmentID{tax, pass}, []GovernmentID{tax, pass}},
		}
		for _, tc := range cases {
			for _, et := range []struct {
				name string
				mk   func(string, ...GovernmentID) Entity[Value]
			}{{"person", person}, {"business", business}, {"organization", org}} {
				score := Similarity(et.mk("ALICE SMITH", tc.q...), et.mk("BORIS SIDOROV", tc.idx...))
				require.Less(t, score, 1.0, "%s, %s, empty %q", et.name, tc.name, empty)
			}
		}
	}

	// A real passport number that both entities have still gives the boost.
	realPass := GovernmentID{Type: GovernmentIDPassport, Country: "RU", Identifier: "1234567"}
	require.Equal(t, 1.0, Similarity(person("ALICE SMITH", tax, realPass), person("BORIS SIDOROV", tax, realPass)))
}

// TestEmptyGovernmentID_SameAsNoID checks that an entity whose government IDs
// all have an empty identifier scores like an entity with no government IDs.
// The empty IDs must not count as compared fields.
func TestEmptyGovernmentID_SameAsNoID(t *testing.T) {
	mk := func(ids ...GovernmentID) Entity[Value] {
		// Source is set because every list record has a source. The coverage
		// calculation counts it, so an empty ID that counts as a field can move
		// the coverage ratio below the threshold.
		return Entity[Value]{Type: EntityPerson, Name: "ALICE SMITH", Source: SourceUSOFAC, Person: &Person{Name: "ALICE SMITH", GovernmentIDs: ids}}.Normalize()
	}
	noIDs := Similarity(mk(), mk())
	require.Greater(t, noIDs, 0.5)

	for _, empty := range []string{"", "-", " - "} {
		pass := GovernmentID{Type: GovernmentIDPassport, Country: "RU", Identifier: empty}
		real := GovernmentID{Type: GovernmentIDPassport, Country: "RU", Identifier: "1234567"}
		require.InDelta(t, noIDs, Similarity(mk(pass), mk(pass)), 1e-9, "both empty %q", empty)
		require.InDelta(t, noIDs, Similarity(mk(pass), mk()), 1e-9, "query empty %q", empty)
		require.InDelta(t, noIDs, Similarity(mk(), mk(pass)), 1e-9, "index empty %q", empty)
		// The index has a real ID and the query has no ID with a value. The
		// index ID counts as a field that is not compared.
		require.Less(t, Similarity(mk(pass), mk(real)), noIDs, "query empty %q, index real", empty)
	}
}

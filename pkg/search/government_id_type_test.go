// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package search

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func govID(typ, country, id string) GovernmentID {
	return GovernmentID{Type: GovernmentIDType(typ), Country: country, Identifier: id}
}

type entityMaker func(name string, ids ...GovernmentID) Entity[Value]

var entityMakers = []struct {
	name string
	mk   entityMaker
}{
	{"person", func(name string, ids ...GovernmentID) Entity[Value] {
		return Entity[Value]{Type: EntityPerson, Name: name, Person: &Person{Name: name, GovernmentIDs: ids}}.Normalize()
	}},
	{"business", func(name string, ids ...GovernmentID) Entity[Value] {
		return Entity[Value]{Type: EntityBusiness, Name: name, Business: &Business{Name: name, GovernmentIDs: ids}}.Normalize()
	}},
	{"organization", func(name string, ids ...GovernmentID) Entity[Value] {
		return Entity[Value]{Type: EntityOrganization, Name: name, Organization: &Organization{Name: name, GovernmentIDs: ids}}.Normalize()
	}},
}

// TestGovernmentIDTypesCompatible checks the type compatibility rule.
func TestGovernmentIDTypesCompatible(t *testing.T) {
	cases := []struct {
		a, b GovernmentIDType
		want bool
	}{
		{"passport", "passport", true},
		{"PASSPORT", "passport", true},
		{"tax-id", "TAX-ID", true},
		{"passport", "national-id", false},
		{"tax-id", "passport", false},
		{"", "passport", true},
		{"passport", "", true},
		{"", "", true},
		{"Custom", "Custom", true},
		{"Custom", "custom", false},
		{"Wikidata", "passport", false},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, governmentIDTypesCompatible(tc.a, tc.b), "%q vs %q", tc.a, tc.b)
	}
}

// TestGovIDsExact_TypeCompatibility checks that the gov-ids-exact piece matches
// only government IDs with compatible types, and gives the unique-identity boost
// only when both sides have a unique type.
func TestGovIDsExact_TypeCompatibility(t *testing.T) {
	type tc struct {
		name       string
		q, idx     GovernmentID
		wantMatch  bool
		wantUnique bool
	}
	cases := []tc{
		{"same type passport", govID("passport", "RU", "222"), govID("passport", "RU", "222"), true, true},
		{"same type, different letter case", govID("PASSPORT", "RU", "222"), govID("passport", "RU", "222"), true, true},
		{"passport vs national-id", govID("passport", "RU", "222"), govID("national-id", "RU", "222"), false, false},
		{"national-id vs passport", govID("national-id", "RU", "222"), govID("passport", "RU", "222"), false, false},
		{"same type tax-id is not unique", govID("tax-id", "RU", "222"), govID("TAX-ID", "RU", "222"), true, false},
		{"query type empty", govID("", "RU", "222"), govID("passport", "RU", "222"), true, false},
		{"index type empty", govID("passport", "RU", "222"), govID("", "RU", "222"), true, false},
		{"both types empty", govID("", "RU", "222"), govID("", "RU", "222"), true, false},
		{"custom types, same letter case", govID("Custom", "RU", "222"), govID("Custom", "RU", "222"), true, true},
		{"custom types, different letter case", govID("Custom", "RU", "222"), govID("custom", "RU", "222"), false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := comparePersonGovernmentIDs(&Person{GovernmentIDs: []GovernmentID{c.q}}, &Person{GovernmentIDs: []GovernmentID{c.idx}}, 1.0)
			require.Equal(t, c.wantMatch, p.Exact, "person")
			require.Equal(t, c.wantUnique, p.UniqueIdentity, "person unique")

			b := compareBusinessGovernmentIDs(&Business{GovernmentIDs: []GovernmentID{c.q}}, &Business{GovernmentIDs: []GovernmentID{c.idx}}, 1.0)
			require.Equal(t, c.wantMatch, b.Exact, "business")
			require.Equal(t, c.wantUnique, b.UniqueIdentity, "business unique")

			o := compareOrgGovernmentIDs(&Organization{GovernmentIDs: []GovernmentID{c.q}}, &Organization{GovernmentIDs: []GovernmentID{c.idx}}, 1.0)
			require.Equal(t, c.wantMatch, o.Exact, "organization")
			require.Equal(t, c.wantUnique, o.UniqueIdentity, "organization unique")
		})
	}
}

// TestSimilarity_CrossTypeGovernmentID checks that two entities with different
// names do not get a score of 1.0 from the same number under different ID types,
// in any order of the IDs.
func TestSimilarity_CrossTypeGovernmentID(t *testing.T) {
	blankTax := govID("tax-id", "RU", "-")
	for _, et := range entityMakers {
		t.Run(et.name, func(t *testing.T) {
			q := et.mk("ALICE SMITH", govID("passport", "RU", "222"))
			idx := et.mk("BORIS SIDOROV", govID("national-id", "RU", "222"))
			require.Less(t, Similarity(q, idx), 1.0, "passport vs national-id")
			require.Less(t, Similarity(idx, q), 1.0, "national-id vs passport")

			// With a blank tax ID before the unique ID on both sides.
			q2 := et.mk("ALICE SMITH", blankTax, govID("passport", "RU", "222"))
			idx2 := et.mk("BORIS SIDOROV", blankTax, govID("national-id", "RU", "222"))
			require.Less(t, Similarity(q2, idx2), 1.0, "blank tax first")

			// The same type still gives the boost.
			same := et.mk("BORIS SIDOROV", govID("passport", "RU", "222"))
			require.Equal(t, 1.0, Similarity(q, same), "same type passport")
		})
	}
}

// TestGovIDsExact_OrderIndependent checks that the unique-identity flag of the
// gov-ids-exact piece does not depend on the order of the IDs.
func TestGovIDsExact_OrderIndependent(t *testing.T) {
	tax := govID("tax-id", "RU", "111")
	passport := govID("passport", "RU", "222")
	taxFirst := comparePersonGovernmentIDs(&Person{GovernmentIDs: []GovernmentID{tax, passport}}, &Person{GovernmentIDs: []GovernmentID{tax, passport}}, 1.0)
	passportFirst := comparePersonGovernmentIDs(&Person{GovernmentIDs: []GovernmentID{passport, tax}}, &Person{GovernmentIDs: []GovernmentID{passport, tax}}, 1.0)
	require.True(t, taxFirst.UniqueIdentity)
	require.Equal(t, taxFirst, passportFirst)
}

// TestExactIDs_CustomTypeLetterCase checks that the typed identifiers piece
// compares custom type names with their letter case, and known types without.
func TestExactIDs_CustomTypeLetterCase(t *testing.T) {
	got := comparePersonExactIDs(nil, &Person{GovernmentIDs: []GovernmentID{govID("Custom", "RU", "1")}}, &Person{GovernmentIDs: []GovernmentID{govID("custom", "RU", "1")}}, 1.0)
	require.False(t, got.Matched, "custom types with a different letter case")

	got = comparePersonExactIDs(nil, &Person{GovernmentIDs: []GovernmentID{govID("Custom", "RU", "1")}}, &Person{GovernmentIDs: []GovernmentID{govID("Custom", "RU", "1")}}, 1.0)
	require.True(t, got.Matched, "custom types with the same letter case")

	got = comparePersonExactIDs(nil, &Person{GovernmentIDs: []GovernmentID{govID("PASSPORT", "RU", "1")}}, &Person{GovernmentIDs: []GovernmentID{govID("passport", "RU", "1")}}, 1.0)
	require.True(t, got.Matched, "known types with a different letter case")
}

// TestSimilarity_EmptyTypeAndCustomType checks the full score for an empty type
// against a passport, and for custom types with a different letter case. Two
// entities with different names must not get a score of 1.0.
func TestSimilarity_EmptyTypeAndCustomType(t *testing.T) {
	for _, et := range entityMakers {
		t.Run(et.name, func(t *testing.T) {
			q := et.mk("ALICE SMITH", govID("", "RU", "222"))
			idx := et.mk("BORIS SIDOROV", govID("passport", "RU", "222"))
			require.Less(t, Similarity(q, idx), 1.0, "empty type vs passport")
			require.Less(t, Similarity(idx, q), 1.0, "passport vs empty type")

			q = et.mk("ALICE SMITH", govID("Custom", "RU", "222"))
			idx = et.mk("BORIS SIDOROV", govID("custom", "RU", "222"))
			require.Less(t, Similarity(q, idx), 1.0, "custom types, different letter case")

			idx = et.mk("BORIS SIDOROV", govID("Custom", "RU", "222"))
			require.Equal(t, 1.0, Similarity(q, idx), "custom types, same letter case")
		})
	}
}

// TestGovIDsExact_MixedMatchStrength checks that a non-exact match before an
// exact match does not hide the unique-identity flag, for person, business, and
// organization.
func TestGovIDsExact_MixedMatchStrength(t *testing.T) {
	// Different countries: a non-exact match with a lower score.
	partial := []GovernmentID{govID("passport", "US", "222")}
	exact := []GovernmentID{govID("passport", "RU", "222")}
	q := []GovernmentID{govID("passport", "US", "222"), govID("passport", "RU", "222")}

	p1 := comparePersonGovernmentIDs(&Person{GovernmentIDs: q}, &Person{GovernmentIDs: append(partial, exact...)}, 1.0)
	p2 := comparePersonGovernmentIDs(&Person{GovernmentIDs: q}, &Person{GovernmentIDs: append(exact, partial...)}, 1.0)
	require.True(t, p1.Exact && p1.UniqueIdentity)
	require.Equal(t, p1, p2)

	b1 := compareBusinessGovernmentIDs(&Business{GovernmentIDs: q}, &Business{GovernmentIDs: append(partial, exact...)}, 1.0)
	b2 := compareBusinessGovernmentIDs(&Business{GovernmentIDs: q}, &Business{GovernmentIDs: append(exact, partial...)}, 1.0)
	require.True(t, b1.Exact && b1.UniqueIdentity)
	require.Equal(t, b1, b2)

	o1 := compareOrgGovernmentIDs(&Organization{GovernmentIDs: q}, &Organization{GovernmentIDs: append(partial, exact...)}, 1.0)
	o2 := compareOrgGovernmentIDs(&Organization{GovernmentIDs: q}, &Organization{GovernmentIDs: append(exact, partial...)}, 1.0)
	require.True(t, o1.Exact && o1.UniqueIdentity)
	require.Equal(t, o1, o2)
}

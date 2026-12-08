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

package search

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompareBusinessExactIDs(t *testing.T) {
	cases := []struct {
		query, index Business
		expected     ScorePiece
	}{
		{
			query: Business{
				GovernmentIDs: []GovernmentID{
					{Type: GovernmentIDTax, Country: "United States", Identifier: "522083095"},
				},
			},
			index: Business{
				GovernmentIDs: []GovernmentID{
					{Type: GovernmentIDTax, Country: "United States", Identifier: "52-2083095"},
				},
			},
			expected: ScorePiece{
				Score:          1.0,
				Weight:         50,
				Matched:        true,
				Required:       true,
				Exact:          true,
				FieldsCompared: 1,
				PieceType:      "identifiers",
				UniqueIdentity: false,
			},
		},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%#v", tc.query.GovernmentIDs), func(t *testing.T) {
			got := compareBusinessExactIDs(nil, &tc.query, &tc.index, criticalIdWeight)
			require.Equal(t, tc.expected, got)
		})
	}
}

func TestCompareExactCryptoAddresses_NoCurrencyUppercaseBC1AgainstSOL(t *testing.T) {
	query := Entity[Value]{
		CryptoAddresses: []CryptoAddress{
			{Currency: "", Address: "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z"},
		},
	}
	index := Entity[Value]{
		CryptoAddresses: []CryptoAddress{
			{Currency: "SOL", Address: "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z"},
		},
	}

	piece := compareExactCryptoAddresses(nil, query, index, 1.0)
	require.True(t, piece.Matched)
	require.Equal(t, 1.0, piece.Score)
}

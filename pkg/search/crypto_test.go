// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package search

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeCryptoAddress(t *testing.T) {
	tests := []struct {
		name         string
		currency     string
		address      string
		wantCurrency string
		wantAddress  string
	}{
		{
			name:         "EVM EIP-55 mixed case lowercased",
			currency:     "eth",
			address:      "0x098B716B8Aaf21512996dC57EB0615e2383E2f96",
			wantCurrency: "ETH",
			wantAddress:  "0x098b716b8aaf21512996dc57eb0615e2383e2f96",
		},
		{
			name:         "EVM uppercase 0X prefix lowercased",
			currency:     "USDT",
			address:      " 0X098B716B8AAF21512996DC57EB0615E2383E2F96 ",
			wantCurrency: "USDT",
			wantAddress:  "0x098b716b8aaf21512996dc57eb0615e2383e2f96",
		},
		{
			name:         "XBT alias normalized to BTC and Bech32 lowercased",
			currency:     "xbt",
			address:      "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z",
			wantCurrency: "BTC",
			wantAddress:  "bc1qvhnfknw852ephxyc5hm4q520zmvf9maphetc9z",
		},
		{
			name:         "BTC Bech32 lowercased",
			currency:     "btc",
			address:      "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z",
			wantCurrency: "BTC",
			wantAddress:  "bc1qvhnfknw852ephxyc5hm4q520zmvf9maphetc9z",
		},
		{
			name:         "Litecoin Bech32 lowercased",
			currency:     "LTC",
			address:      "LTC1Q3M7X6Z8K9P2R4T6V8W0Y2Z4A6C8E0G2J4L6N8P",
			wantCurrency: "LTC",
			wantAddress:  "ltc1q3m7x6z8k9p2r4t6v8w0y2z4a6c8e0g2j4l6n8p",
		},
		{
			name:         "Base58 Legacy BTC preserves case",
			currency:     "XBT",
			address:      "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa",
			wantCurrency: "BTC",
			wantAddress:  "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa",
		},
		{
			name:         "Base58 TRON preserves case",
			currency:     "TRX",
			address:      "TNPeeaaFB7K9cmo4uQpcU32zGK8G1NYqeL",
			wantCurrency: "TRX",
			wantAddress:  "TNPeeaaFB7K9cmo4uQpcU32zGK8G1NYqeL",
		},
		{
			name:         "Nano legacy xrb_ prefix rewritten to nano_",
			currency:     "xno",
			address:      "xrb_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3",
			wantCurrency: "XNO",
			wantAddress:  "nano_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3",
		},
		{
			name:         "NANO ticker normalized to XNO and uppercase address lowercased",
			currency:     "NANO",
			address:      " NANO_3T6K35GI95XU6TERGT6P69CK76OGMITSA8MNIJTPXM9FKCM736XTONCUOHR3 ",
			wantCurrency: "XNO",
			wantAddress:  "nano_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3",
		},
		{
			name:         "Nano address with unspecified currency normalized",
			currency:     "",
			address:      "xrb_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3",
			wantCurrency: "",
			wantAddress:  "nano_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3",
		},
		{
			name:         "Nano hyphen separator rewritten to nano_",
			currency:     "XNO",
			address:      "nano-3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3",
			wantCurrency: "XNO",
			wantAddress:  "nano_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3",
		},
		{
			name:         "XRB ticker and xrb- prefix normalized",
			currency:     "XRB",
			address:      "XRB-3T6K35GI95XU6TERGT6P69CK76OGMITSA8MNIJTPXM9FKCM736XTONCUOHR3",
			wantCurrency: "XNO",
			wantAddress:  "nano_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3",
		},
		{
			name:         "Nano prefix with another separator preserves case",
			currency:     "XNO",
			address:      "NANO.3T6K35GI95XU6TERGT6P69CK76OGMITSA8MNIJTPXM9FKCM736XTONCUOHR3",
			wantCurrency: "XNO",
			wantAddress:  "NANO.3T6K35GI95XU6TERGT6P69CK76OGMITSA8MNIJTPXM9FKCM736XTONCUOHR3",
		},
		{
			name:         "Nano-shaped address on another currency preserves case",
			currency:     "SOL",
			address:      "XRB_3T6K35GI95XU6TERGT6P69CK76OGMITSA8MNIJTPXM9FKCM736XTONCUOHR3",
			wantCurrency: "SOL",
			wantAddress:  "XRB_3T6K35GI95XU6TERGT6P69CK76OGMITSA8MNIJTPXM9FKCM736XTONCUOHR3",
		},
		{
			name:         "Nano prefix with wrong length preserves case",
			currency:     "XNO",
			address:      "XRB_3T6K35GI95XU6",
			wantCurrency: "XNO",
			wantAddress:  "XRB_3T6K35GI95XU6",
		},
		{
			name:         "Empty address",
			currency:     "ETH",
			address:      "   ",
			wantCurrency: "ETH",
			wantAddress:  "",
		},
		{
			name:         "Base58 address starting with bc1 on non-Bech32 currency preserves case",
			currency:     "SOL",
			address:      "bc1qpzry9x8gf2tvdw0s3jn54khce6mua7l",
			wantCurrency: "SOL",
			wantAddress:  "bc1qpzry9x8gf2tvdw0s3jn54khce6mua7l",
		},
		{
			name:         "Base58 address starting with bc1 with invalid Bech32 chars preserves case",
			currency:     "",
			address:      "bc1Base58AddrWith1biOChars123456",
			wantCurrency: "",
			wantAddress:  "bc1Base58AddrWith1biOChars123456",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotCurrency, gotAddress := NormalizeCryptoAddress(tc.currency, tc.address)
			require.Equal(t, tc.wantCurrency, gotCurrency)
			require.Equal(t, tc.wantAddress, gotAddress)
		})
	}
}

func TestCompareExactCryptoAddresses(t *testing.T) {
	tests := []struct {
		name      string
		query     []CryptoAddress
		index     []CryptoAddress
		wantMatch bool
		wantScore float64
	}{
		{
			name:      "EVM EIP-55 matches lowercase",
			query:     []CryptoAddress{{Currency: "ETH", Address: "0x098b716b8aaf21512996dc57eb0615e2383e2f96"}},
			index:     []CryptoAddress{{Currency: "ETH", Address: "0x098B716B8Aaf21512996dC57EB0615e2383E2f96"}},
			wantMatch: true,
			wantScore: 1.0,
		},
		{
			name:      "BTC uppercase Bech32 matches XBT lowercase Bech32",
			query:     []CryptoAddress{{Currency: "BTC", Address: "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z"}},
			index:     []CryptoAddress{{Currency: "XBT", Address: "bc1qvhnfknw852ephxyc5hm4q520zmvf9maphetc9z"}},
			wantMatch: true,
			wantScore: 1.0,
		},
		{
			name:      "XBT query matches BTC indexed Bech32",
			query:     []CryptoAddress{{Currency: "XBT", Address: "bc1qvhnfknw852ephxyc5hm4q520zmvf9maphetc9z"}},
			index:     []CryptoAddress{{Currency: "BTC", Address: "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z"}},
			wantMatch: true,
			wantScore: 1.0,
		},
		{
			name:      "Nano xrb_ query matches nano_ indexed address",
			query:     []CryptoAddress{{Currency: "NANO", Address: "xrb_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3"}},
			index:     []CryptoAddress{{Currency: "XNO", Address: "nano_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3"}},
			wantMatch: true,
			wantScore: 1.0,
		},
		{
			name:      "Nano hyphenated query matches nano_ indexed address",
			query:     []CryptoAddress{{Currency: "XNO", Address: "nano-3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3"}},
			index:     []CryptoAddress{{Currency: "XNO", Address: "nano_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3"}},
			wantMatch: true,
			wantScore: 1.0,
		},
		{
			name:      "Nano xrb- query matches nano_ indexed address",
			query:     []CryptoAddress{{Currency: "XNO", Address: "xrb-3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3"}},
			index:     []CryptoAddress{{Currency: "XNO", Address: "nano_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3"}},
			wantMatch: true,
			wantScore: 1.0,
		},
		{
			name:      "XRB ticker query matches XNO indexed address",
			query:     []CryptoAddress{{Currency: "XRB", Address: "xrb_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3"}},
			index:     []CryptoAddress{{Currency: "XNO", Address: "nano_3t6k35gi95xu6tergt6p69ck76ogmitsa8mnijtpxm9fkcm736xtoncuohr3"}},
			wantMatch: true,
			wantScore: 1.0,
		},
		{
			name:      "Base58 TRON case mismatch does not match",
			query:     []CryptoAddress{{Currency: "TRX", Address: "tnpeeaaFB7K9cmo4uQpcU32zGK8G1NYqeL"}},
			index:     []CryptoAddress{{Currency: "TRX", Address: "TNPeeaaFB7K9cmo4uQpcU32zGK8G1NYqeL"}},
			wantMatch: false,
			wantScore: 0.0,
		},
		{
			name:      "Empty query currency matches indexed address",
			query:     []CryptoAddress{{Currency: "", Address: "0x098b716b8aaf21512996dc57eb0615e2383e2f96"}},
			index:     []CryptoAddress{{Currency: "ETH", Address: "0x098B716B8Aaf21512996dC57EB0615e2383E2f96"}},
			wantMatch: true,
			wantScore: 1.0,
		},
		{
			name:      "SOL query matches empty-currency uppercase BC1 as typed",
			query:     []CryptoAddress{{Currency: "SOL", Address: "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z"}},
			index:     []CryptoAddress{{Currency: "", Address: "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z"}},
			wantMatch: true,
			wantScore: 1.0,
		},
		{
			name:      "Mismatched currencies do not match",
			query:     []CryptoAddress{{Currency: "ETH", Address: "0x098b716b8aaf21512996dc57eb0615e2383e2f96"}},
			index:     []CryptoAddress{{Currency: "XBT", Address: "0x098b716b8aaf21512996dc57eb0615e2383e2f96"}},
			wantMatch: false,
			wantScore: 0.0,
		},
		{
			name:      "EVM cross-chain ETH indexed matches USDT query",
			query:     []CryptoAddress{{Currency: "USDT", Address: "0x098b716b8aaf21512996dc57eb0615e2383e2f96"}},
			index:     []CryptoAddress{{Currency: "ETH", Address: "0x098B716B8Aaf21512996dC57EB0615e2383E2f96"}},
			wantMatch: true,
			wantScore: 1.0,
		},
		{
			name:      "EVM cross-chain ARB query matches USDC indexed",
			query:     []CryptoAddress{{Currency: "ARB", Address: "0x098B716B8Aaf21512996dC57EB0615e2383E2f96"}},
			index:     []CryptoAddress{{Currency: "USDC", Address: "0x098b716b8aaf21512996dc57eb0615e2383e2f96"}},
			wantMatch: true,
			wantScore: 1.0,
		},
		{
			name:      "Multi-chain USDT EVM does not match USDT TRON",
			query:     []CryptoAddress{{Currency: "USDT", Address: "0x098b716b8aaf21512996dc57eb0615e2383e2f96"}},
			index:     []CryptoAddress{{Currency: "USDT", Address: "TNPeeaaFB7K9cmo4uQpcU32zGK8G1NYqeL"}},
			wantMatch: false,
			wantScore: 0.0,
		},
		{
			name:      "Non-EVM currencies with identical address do not cross-match",
			query:     []CryptoAddress{{Currency: "BTC", Address: "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa"}},
			index:     []CryptoAddress{{Currency: "LTC", Address: "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa"}},
			wantMatch: false,
			wantScore: 0.0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := Entity[Value]{CryptoAddresses: tc.query}
			idx := Entity[Value]{CryptoAddresses: tc.index}

			got := compareExactCryptoAddresses(nil, q, idx, 100.0)
			require.Equal(t, tc.wantMatch, got.Matched)
			require.InDelta(t, tc.wantScore, got.Score, 0.001)
		})
	}
}

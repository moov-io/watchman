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
            name:         "BTC alias normalized to XBT and Bech32 lowercased",
            currency:     "btc",
            address:      "BC1QVHNFKNW852EPHXYC5HM4Q520ZMVF9MAPHETC9Z",
            wantCurrency: "XBT",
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
            currency:     "BTC",
            address:      "1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa",
            wantCurrency: "XBT",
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
            name:         "Empty address",
            currency:     "ETH",
            address:      "   ",
            wantCurrency: "ETH",
            wantAddress:  "",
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
            name:      "Mismatched currencies do not match",
            query:     []CryptoAddress{{Currency: "ETH", Address: "0x098b716b8aaf21512996dc57eb0615e2383e2f96"}},
            index:     []CryptoAddress{{Currency: "XBT", Address: "0x098b716b8aaf21512996dc57eb0615e2383e2f96"}},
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


package search

import "strings"

// NormalizeCryptoCurrency canonicalizes a cryptocurrency ticker symbol.
// OFAC SDN lists Bitcoin addresses under "XBT", so "BTC" is mapped to "XBT".
func NormalizeCryptoCurrency(currency string) string {
    c := strings.ToUpper(strings.TrimSpace(currency))
    switch c {
    case "BTC":
        return "XBT"
    default:
        return c
    }
}

// NormalizeCryptoAddress returns a canonical (currency, address) pair for
// indexing and exact comparison:
//   - Trims leading/trailing whitespace on both fields.
//   - Canonicalizes currency aliases (e.g., BTC -> XBT).
//   - Lowercases case-insensitive address formats: EVM hex (0x + 40 hex chars)
//     and Bech32/Bech32m (bc1..., ltc1...).
//   - Preserves exact casing for case-sensitive formats (Base58 / Base58Check
//     such as Legacy BTC, TRON, Solana, XRP).
func NormalizeCryptoAddress(currency, address string) (string, string) {
    normCurrency := NormalizeCryptoCurrency(currency)
    addr := strings.TrimSpace(address)
    if addr == "" {
        return normCurrency, ""
    }

    if isEVMAddress(addr) || isBech32Address(addr) {
        addr = strings.ToLower(addr)
    }

    return normCurrency, addr
}

func isEVMAddress(addr string) bool {
    if len(addr) != 42 {
        return false
    }
    if addr[0] != '0' || (addr[1] != 'x' && addr[1] != 'X') {
        return false
    }
    for i := 2; i < len(addr); i++ {
        c := addr[i]
        isDigit := c >= '0' && c <= '9'
        isLowerHex := c >= 'a' && c <= 'f'
        isUpperHex := c >= 'A' && c <= 'F'
        if !isDigit && !isLowerHex && !isUpperHex {
            return false
        }
    }
    return true
}

func isBech32Address(addr string) bool {
    if len(addr) < 14 || len(addr) > 90 {
        return false
    }
    lower := strings.ToLower(addr)
    return strings.HasPrefix(lower, "bc1") || strings.HasPrefix(lower, "ltc1")
}


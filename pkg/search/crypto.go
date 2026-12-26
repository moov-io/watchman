// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package search

import "strings"

const bech32Charset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

// nanoCharset is the base32 alphabet of Nano (XNO) account addresses.
const nanoCharset = "13456789abcdefghijkmnopqrstuwxyz"

// NormalizeCryptoCurrency canonicalizes a cryptocurrency ticker symbol.
// OFAC SDN lists Bitcoin addresses under "XBT"; that alias is mapped to "BTC".
// Nano's former ticker "NANO" is mapped to its current ticker "XNO".
func NormalizeCryptoCurrency(currency string) string {
	c := strings.ToUpper(strings.TrimSpace(currency))
	switch c {
	case "XBT":
		return "BTC"
	case "NANO":
		return "XNO"
	default:
		return c
	}
}

// NormalizeCryptoAddress returns a canonical (currency, address) pair for
// indexing and exact comparison:
//   - Trims leading/trailing whitespace on both fields.
//   - Canonicalizes currency aliases (e.g., XBT -> BTC).
//   - Lowercases case-insensitive address formats: EVM hex (0x + 40 hex chars)
//     and valid Bech32/Bech32m (bc1..., ltc1...).
//   - Lowercases Nano (XNO) account addresses and rewrites the legacy "xrb_"
//     prefix to "nano_"; both prefixes encode the same account.
//   - Preserves exact casing for case-sensitive formats (Base58 / Base58Check
//     such as Legacy BTC, TRON, Solana, XRP).
func NormalizeCryptoAddress(currency, address string) (string, string) {
	normCurrency := NormalizeCryptoCurrency(currency)
	addr := strings.TrimSpace(address)
	if addr == "" {
		return normCurrency, ""
	}

	if isEVMAddress(addr) || isBech32Address(normCurrency, addr) {
		addr = strings.ToLower(addr)
	} else if isNanoAddress(normCurrency, addr) {
		addr = strings.ToLower(addr)
		if strings.HasPrefix(addr, "xrb_") {
			addr = "nano_" + strings.TrimPrefix(addr, "xrb_")
		}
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

func isBech32Address(normCurrency, addr string) bool {
	if len(addr) < 14 || len(addr) > 90 {
		return false
	}

	// BIP-173 forbids mixed-case Bech32 strings; rejecting mixed case also
	// prevents Base58 addresses from being misclassified as Bech32.
	var hasLower, hasUpper bool
	for i := 0; i < len(addr); i++ {
		c := addr[i]
		if c >= 'a' && c <= 'z' {
			hasLower = true
		} else if c >= 'A' && c <= 'Z' {
			hasUpper = true
		}
	}
	if hasLower && hasUpper {
		return false
	}

	sep := strings.LastIndexByte(addr, '1')
	if sep < 1 || len(addr)-sep-1 < 6 {
		return false
	}

	hrp := strings.ToLower(addr[:sep])
	switch normCurrency {
	case "BTC":
		if hrp != "bc" {
			return false
		}
	case "LTC":
		if hrp != "ltc" {
			return false
		}
	case "":
		if hrp != "bc" && hrp != "ltc" {
			return false
		}
	default:
		return false
	}

	data := strings.ToLower(addr[sep+1:])
	for i := 0; i < len(data); i++ {
		if strings.IndexByte(bech32Charset, data[i]) == -1 {
			return false
		}
	}
	return true
}

// isNanoAddress reports whether addr is shaped like a Nano (XNO) account
// address: a "nano_" or legacy "xrb_" prefix followed by 60 base32 characters
// (52 for the public key, 8 for the checksum), the first being '1' or '3'.
// Base58 addresses cannot contain '_', so an unspecified currency is safe.
func isNanoAddress(normCurrency, addr string) bool {
	if normCurrency != "XNO" && normCurrency != "" {
		return false
	}
	lower := strings.ToLower(addr)
	var body string
	switch {
	case strings.HasPrefix(lower, "nano_"):
		body = lower[len("nano_"):]
	case strings.HasPrefix(lower, "xrb_"):
		body = lower[len("xrb_"):]
	default:
		return false
	}
	if len(body) != 60 || (body[0] != '1' && body[0] != '3') {
		return false
	}
	for i := 0; i < len(body); i++ {
		if strings.IndexByte(nanoCharset, body[i]) == -1 {
			return false
		}
	}
	return true
}

var evmCurrencies = map[string]struct{}{
	// Major EVM chains and standards
	"ETH":   {},
	"ERC20": {},
	"ARB":   {},
	"OP":    {},
	"BASE":  {},
	"MATIC": {},
	"POL":   {},
	"BSC":   {},
	"BNB":   {},
	"AVAX":  {},
	"FTM":   {},
	"ETC":   {},
	// Major multi-chain tokens commonly screened on EVM networks
	"USDT":  {},
	"USDC":  {},
	"DAI":   {},
	"WBTC":  {},
	"WETH":  {},
	"PYUSD": {},
}

func isEVMCurrency(normCurrency string) bool {
	_, ok := evmCurrencies[normCurrency]
	return ok
}

// cryptoCurrenciesCompatible reports whether two normalized currencies can match
// for the given normalized addresses. Besides exact or unspecified currencies,
// two distinct EVM-compatible currencies match when both addresses are valid
// 42-character 0x EVM hex addresses (e.g., OFAC ETH vs. query USDT/USDC/ARB).
func cryptoCurrenciesCompatible(qCurrency, iCurrency, qAddr, iAddr string) bool {
	if qCurrency == "" || iCurrency == "" || qCurrency == iCurrency {
		return true
	}
	return isEVMAddress(qAddr) && isEVMAddress(iAddr) &&
		isEVMCurrency(qCurrency) && isEVMCurrency(iCurrency)
}

// IsEVMCryptoAddress reports whether currency is a known EVM-compatible
// currency/token and address is a valid 42-character 0x EVM hex address.
func IsEVMCryptoAddress(currency, address string) bool {
	normCurrency, normAddr := NormalizeCryptoAddress(currency, address)
	return isEVMCurrency(normCurrency) && isEVMAddress(normAddr)
}

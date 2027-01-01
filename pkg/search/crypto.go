// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package search

import (
	"crypto/sha256"
	"encoding/hex"
	"math/big"
	"strings"
)

const (
	bech32Charset  = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"
	base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
)

// NormalizeCryptoCurrency canonicalizes a cryptocurrency ticker symbol.
// OFAC SDN lists Bitcoin addresses under "XBT"; that alias is mapped to "BTC".
func NormalizeCryptoCurrency(currency string) string {
	c := strings.ToUpper(strings.TrimSpace(currency))
	switch c {
	case "XBT":
		return "BTC"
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
//   - Canonicalizes 42-character TRON hex addresses (41 + 40 hex chars) to
//     their 34-character Base58Check (T...) form for TRON-compatible or
//     unspecified currencies.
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
	} else if (normCurrency == "" || isTRONCurrency(normCurrency)) && isTRONHexAddress(addr) {
		if b58, ok := tronHexToBase58Check(addr); ok {
			addr = b58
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
		if !isHexByte(addr[i]) {
			return false
		}
	}
	return true
}

func isHexByte(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func isTRONHexAddress(addr string) bool {
	if len(addr) != 42 || addr[0] != '4' || addr[1] != '1' {
		return false
	}
	for i := 2; i < len(addr); i++ {
		if !isHexByte(addr[i]) {
			return false
		}
	}
	return true
}

func tronHexToBase58Check(hexAddr string) (string, bool) {
	payload, err := hex.DecodeString(hexAddr)
	if err != nil || len(payload) != 21 || payload[0] != 0x41 {
		return "", false
	}
	first := sha256.Sum256(payload)
	second := sha256.Sum256(first[:])

	full := make([]byte, 25)
	copy(full[:21], payload)
	copy(full[21:], second[:4])

	return base58Encode(full), true
}

func isTRONBase58Address(addr string) bool {
	if len(addr) != 34 || addr[0] != 'T' {
		return false
	}
	raw, ok := base58Decode(addr)
	if !ok || len(raw) != 25 || raw[0] != 0x41 {
		return false
	}
	first := sha256.Sum256(raw[:21])
	second := sha256.Sum256(first[:])
	return raw[21] == second[0] && raw[22] == second[1] && raw[23] == second[2] && raw[24] == second[3]
}

func base58Encode(input []byte) string {
	x := new(big.Int).SetBytes(input)
	base := big.NewInt(58)
	mod := new(big.Int)

	var encoded []byte
	for x.Sign() > 0 {
		x.QuoRem(x, base, mod)
		encoded = append(encoded, base58Alphabet[mod.Int64()])
	}
	for _, b := range input {
		if b != 0 {
			break
		}
		encoded = append(encoded, base58Alphabet[0])
	}
	for i, j := 0, len(encoded)-1; i < j; i, j = i+1, j-1 {
		encoded[i], encoded[j] = encoded[j], encoded[i]
	}
	return string(encoded)
}

func base58Decode(input string) ([]byte, bool) {
	result := big.NewInt(0)
	base := big.NewInt(58)
	for i := 0; i < len(input); i++ {
		idx := strings.IndexByte(base58Alphabet, input[i])
		if idx < 0 {
			return nil, false
		}
		result.Mul(result, base)
		result.Add(result, big.NewInt(int64(idx)))
	}
	decoded := result.Bytes()
	leadingZeros := 0
	for i := 0; i < len(input) && input[i] == base58Alphabet[0]; i++ {
		leadingZeros++
	}
	out := make([]byte, leadingZeros+len(decoded))
	copy(out[leadingZeros:], decoded)
	return out, true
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

var tronCurrencies = map[string]struct{}{
	// TRON native currency and token standards
	"TRX":   {},
	"TRC20": {},
	"TRC10": {},
	// Major tokens commonly screened on TRON
	"USDT": {},
	"USDC": {},
	"TUSD": {},
	"USDD": {},
	"SUN":  {},
	"BTT":  {},
	"JST":  {},
	"WIN":  {},
}

func isEVMCurrency(normCurrency string) bool {
	_, ok := evmCurrencies[normCurrency]
	return ok
}

func isTRONCurrency(normCurrency string) bool {
	_, ok := tronCurrencies[normCurrency]
	return ok
}

// cryptoCurrenciesCompatible reports whether two normalized currencies can match
// for the given normalized addresses. Besides exact or unspecified currencies,
// two distinct EVM-compatible currencies match when both addresses are valid
// 42-character 0x EVM hex addresses, and two distinct TRON-compatible currencies
// match when both addresses are valid Base58Check TRON addresses (e.g., OFAC TRX
// vs. query USDT/USDC/TRC20).
func cryptoCurrenciesCompatible(qCurrency, iCurrency, qAddr, iAddr string) bool {
	if qCurrency == "" || iCurrency == "" || qCurrency == iCurrency {
		return true
	}
	if isEVMAddress(qAddr) && isEVMAddress(iAddr) &&
		isEVMCurrency(qCurrency) && isEVMCurrency(iCurrency) {
		return true
	}
	return isTRONBase58Address(qAddr) && isTRONBase58Address(iAddr) &&
		isTRONCurrency(qCurrency) && isTRONCurrency(iCurrency)
}

// IsEVMCryptoAddress reports whether currency is a known EVM-compatible
// currency/token and address is a valid 42-character 0x EVM hex address.
func IsEVMCryptoAddress(currency, address string) bool {
	normCurrency, normAddr := NormalizeCryptoAddress(currency, address)
	return isEVMCurrency(normCurrency) && isEVMAddress(normAddr)
}

// IsTRONCryptoAddress reports whether currency is a known TRON-compatible
// currency/token and address is a valid TRON address (Base58Check T... or
// 42-character 41... hex).
func IsTRONCryptoAddress(currency, address string) bool {
	normCurrency, normAddr := NormalizeCryptoAddress(currency, address)
	return isTRONCurrency(normCurrency) && isTRONBase58Address(normAddr)
}

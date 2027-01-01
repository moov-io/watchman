// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package index

import (
	"slices"
	"strings"

	"github.com/moov-io/watchman/internal/linksim"
	"github.com/moov-io/watchman/pkg/search"
)

func (c *corpus) indexBlockingKeys(e search.Entity[search.Value], idx int) {
	seen := make(map[string]struct{})
	for _, key := range linksim.Keys(e) {
		for _, p := range linksim.Prefixes(key) {
			if _, dup := seen[p]; dup {
				continue
			}
			seen[p] = struct{}{}
			c.blockKeys[p] = append(c.blockKeys[p], idx)
		}
	}
}

func (c *corpus) lookupBlockKey(key string, partition []int) []int {
	return intersectSorted(c.blockKeys[key], partition)
}

func (c *corpus) cryptoHits(query search.Entity[search.Value], partition []int) []int {
	var hits []int
	for _, addr := range query.CryptoAddresses {
		if strings.TrimSpace(addr.Currency) == "" {
			rawAddr := strings.TrimSpace(addr.Address)
			addrKey := cryptoAddressKey("", rawAddr)
			if addrKey != "" {
				hits = append(hits, intersectSorted(c.cryptoAddrKeys[addrKey], partition)...)
			}
			if rawAddr != "" && rawAddr != addrKey {
				hits = append(hits, intersectSorted(c.cryptoAddrKeys[rawAddr], partition)...)
			}
			continue
		}

		rawAddr := strings.TrimSpace(addr.Address)
		key := cryptoKey(addr.Currency, rawAddr)
		if key != "" {
			hits = append(hits, intersectSorted(c.cryptoKeys[key], partition)...)
		}
		qCurrency, qAddr := search.NormalizeCryptoAddress(addr.Currency, rawAddr)
		if qAddr != "" {
			hits = append(hits, intersectSorted(c.cryptoNoCurrencyKeys[qAddr], partition)...)
			if search.IsEVMCryptoAddress(qCurrency, qAddr) {
				hits = append(hits, intersectSorted(c.cryptoEVMAddrKeys[qAddr], partition)...)
			}
			if search.IsTRONCryptoAddress(qCurrency, qAddr) {
				hits = append(hits, intersectSorted(c.cryptoTRONAddrKeys[qAddr], partition)...)
			}
		}
	}
	return hits
}

// identifierHits returns crypto, government-ID, IMO, MMSI, aircraft serial,
// contact (email/phone/website), and SWIFT/BIC hits in the partition. Government IDs and crypto
// are exact. IMO/MMSI/serial/email/phone/website/SWIFT also match prefixes and single
// QWERTY-adjacent typos.
func (c *corpus) identifierHits(query search.Entity[search.Value], partition []int) []int {
	var hits []int
	if len(query.CryptoAddresses) > 0 {
		hits = append(hits, c.cryptoHits(query, partition)...)
	}
	keys := linksim.Keys(query)
	hits = append(hits, c.hitsForKind(keys, partition, linksim.KindGovID)...)
	hits = append(hits, intersectSorted(c.plainIdentifierHits(query), partition)...)
	if len(hits) == 0 {
		return nil
	}
	slices.Sort(hits)
	return slices.Compact(hits)
}

func (c *corpus) hitsForKind(keys []string, partition []int, kind string) []int {
	prefix := kind + ":"
	var hits []int
	for _, key := range keys {
		if strings.HasPrefix(key, prefix) {
			hits = append(hits, c.lookupBlockKey(key, partition)...)
		}
	}
	return hits
}

func (c *corpus) addressHits(query search.Entity[search.Value], partition []int, opts CandidateOpts) []int {
	maxCount := int(float64(len(partition)) * opts.MaxFraction)
	if maxCount < 1 {
		maxCount = 1
	}

	var all []int
	found := false
	for _, key := range linksim.Keys(query) {
		if !strings.HasPrefix(key, linksim.KindAddr+":") {
			continue
		}
		prefixes := linksim.Prefixes(key)
		for i := len(prefixes) - 1; i >= 0; i-- {
			hits := c.lookupBlockKey(prefixes[i], partition)
			if len(hits) == 0 {
				continue
			}
			if len(hits) > maxCount {
				// Coarser prefixes are larger; stop widening this key.
				break
			}
			all = append(all, hits...)
			found = true
			break
		}
	}
	if !found {
		return nil
	}
	slices.Sort(all)
	return slices.Compact(all)
}

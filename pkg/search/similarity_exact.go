package search

import (
	"io"
	"strings"
	"unicode"

	"github.com/moov-io/watchman/internal/norm"
)

// compareExactIdentifiers covers exact matches for identifiers across all entity types.
// SWIFT/BIC is scored here (not as a tenth piece) so DebugSimilarity still sees 9 pieces.
func compareExactIdentifiers[Q any, I any](w io.Writer, query Entity[Q], index Entity[I], weight float64) ScorePiece {
	swift := compareExactSwiftBICs(query, index)
	if uniqueIdentityExact(swift) {
		swift.Weight = weight
		return swift
	}

	var typed ScorePiece
	switch query.Type {
	case EntityPerson:
		typed = comparePersonExactIDs(w, query.Person, index.Person, weight)
	case EntityBusiness:
		typed = compareBusinessExactIDs(w, query.Business, index.Business, weight)
	case EntityOrganization:
		typed = compareOrgExactIDs(w, query.Organization, index.Organization, weight)
	case EntityVessel:
		typed = compareVesselExactIDs(w, query.Vessel, index.Vessel, weight)
	case EntityAircraft:
		typed = compareAircraftExactIDs(w, query.Aircraft, index.Aircraft, weight)
	default:
		typed = ScorePiece{Score: 0, Weight: 0, FieldsCompared: 0, PieceType: "identifiers"}
	}
	if uniqueIdentityExact(typed) {
		return typed
	}
	return mergeIdentifierPieces(swift, typed, weight)
}

func compareExactSwiftBICs[Q any, I any](query Entity[Q], index Entity[I]) ScorePiece {
	q := swiftBICsOf(query)
	i := swiftBICsOf(index)
	if len(q) == 0 || len(i) == 0 {
		return ScorePiece{PieceType: "identifiers"}
	}

	matched := false
	for _, qb := range q {
		for _, ib := range i {
			if norm.EqualSwiftBIC(qb, ib) {
				matched = true
				break
			}
		}
		if matched {
			break
		}
	}

	return ScorePiece{
		Score:          boolScore(matched),
		Matched:        matched,
		Required:       true,
		Exact:          matched,
		FieldsCompared: 1,
		PieceType:      "identifiers",
		UniqueIdentity: matched,
	}
}

func boolScore(ok bool) float64 {
	if ok {
		return 1.0
	}
	return 0
}

func swiftBICsOf[T any](e Entity[T]) []string {
	if len(e.PreparedFields.SwiftBICs) > 0 {
		return e.PreparedFields.SwiftBICs
	}
	return e.SwiftBICs
}

func mergeIdentifierPieces(swift, typed ScorePiece, weight float64) ScorePiece {
	fields := swift.FieldsCompared + typed.FieldsCompared
	if fields == 0 {
		return ScorePiece{PieceType: "identifiers"}
	}

	score := 0.0
	if swift.FieldsCompared > 0 {
		score += swift.Score * float64(swift.FieldsCompared)
	}
	if typed.FieldsCompared > 0 {
		score += typed.Score * float64(typed.FieldsCompared)
	}
	score /= float64(fields)

	return ScorePiece{
		Score:          score,
		Weight:         weight,
		Matched:        swift.Matched || typed.Matched,
		Required:       true,
		Exact:          score > 0.99,
		FieldsCompared: fields,
		PieceType:      "identifiers",
		UniqueIdentity: swift.UniqueIdentity || typed.UniqueIdentity,
	}
}

func normalizeIdentifier(id string) string {
	return strings.ReplaceAll(id, "-", "")
}

// isEmptyIdentifier reports whether a government ID identifier has no value.
// Hyphens and ASCII spaces do not count as a value. For example "", "-", and
// " - " are empty. It does not allocate.
func isEmptyIdentifier(id string) bool {
	for _, r := range id {
		if r != '-' && !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// hasNonEmptyGovernmentID reports whether the list has a government ID with an
// identifier. It does not allocate.
func hasNonEmptyGovernmentID(ids []GovernmentID) bool {
	for _, id := range ids {
		if !isEmptyIdentifier(id.Identifier) {
			return true
		}
	}
	return false
}

// comparePersonExactIDs checks exact matches for Person-specific identifiers
func comparePersonExactIDs(w io.Writer, query *Person, index *Person, weight float64) ScorePiece {
	if query == nil || index == nil {
		return ScorePiece{Score: 0, Weight: 0, FieldsCompared: 0, PieceType: "identifiers"}
	}

	fieldsCompared := 0
	totalWeight := 0.0
	score := 0.0
	hasMatch := false
	uniqueIdentity := false

	// Government IDs (extremely high weight for exact matches)
	queryIDs := query.GovernmentIDs
	indexIDs := index.GovernmentIDs
	if hasNonEmptyGovernmentID(queryIDs) && hasNonEmptyGovernmentID(indexIDs) {
		fieldsCompared++
		totalWeight += 15.0
		for _, qID := range queryIDs {
			if isEmptyIdentifier(qID.Identifier) {
				continue
			}
			for _, iID := range indexIDs {
				if isEmptyIdentifier(iID.Identifier) {
					continue
				}
				if governmentIDTypeKey(qID.Type) == governmentIDTypeKey(iID.Type) &&
					countriesEqual(qID.Country, iID.Country) &&
					strings.EqualFold(normalizeIdentifier(qID.Identifier), normalizeIdentifier(iID.Identifier)) {
					score = 15.0
					hasMatch = true
					// Check every exact match. A unique ID type (for example passport)
					// gives the unique-identity boost, also when a non-unique type
					// (for example tax-id) comes first in the query.
					uniqueIdentity = uniqueIdentity || isUniqueIdentityType(qID.Type)
				}
			}
		}
	}

	finalScore := 0.0
	if totalWeight > 0 {
		finalScore = score / totalWeight
	}

	return ScorePiece{
		Score:          finalScore,
		Weight:         weight,
		Matched:        hasMatch,
		Required:       fieldsCompared > 0,
		Exact:          finalScore > 0.99,
		FieldsCompared: fieldsCompared,
		PieceType:      "identifiers",
		UniqueIdentity: uniqueIdentity,
	}
}

// compareBusinessExactIDs checks exact matches for Business-specific identifiers
func compareBusinessExactIDs(w io.Writer, query *Business, index *Business, weight float64) ScorePiece {
	if query == nil || index == nil {
		return ScorePiece{Score: 0, Weight: 0, FieldsCompared: 0, PieceType: "identifiers"}
	}

	fieldsCompared := 0
	totalWeight := 0.0
	score := 0.0
	hasMatch := false
	uniqueIdentity := false

	// Business Registration/Tax IDs
	queryIDs := query.GovernmentIDs
	indexIDs := index.GovernmentIDs
	if hasNonEmptyGovernmentID(queryIDs) && hasNonEmptyGovernmentID(indexIDs) {
		fieldsCompared++
		totalWeight += 15.0
		for _, qID := range queryIDs {
			if isEmptyIdentifier(qID.Identifier) {
				continue
			}
			for _, iID := range indexIDs {
				if isEmptyIdentifier(iID.Identifier) {
					continue
				}
				// Exact match on all identifier fields
				if governmentIDTypeKey(qID.Type) == governmentIDTypeKey(iID.Type) &&
					countriesEqual(qID.Country, iID.Country) &&
					strings.EqualFold(normalizeIdentifier(qID.Identifier), normalizeIdentifier(iID.Identifier)) {
					score = 15.0
					hasMatch = true
					// Check every exact match. A unique ID type gives the
					// unique-identity boost, also when a non-unique type comes first.
					uniqueIdentity = uniqueIdentity || isUniqueIdentityType(qID.Type)
				}
			}
		}
	}

	finalScore := 0.0
	if totalWeight > 0 {
		finalScore = score / totalWeight
	}

	return ScorePiece{
		Score:          finalScore,
		Weight:         weight,
		Matched:        hasMatch,
		Required:       fieldsCompared > 0,
		Exact:          finalScore > 0.99,
		FieldsCompared: fieldsCompared,
		PieceType:      "identifiers",
		UniqueIdentity: uniqueIdentity,
	}
}

// compareOrgExactIDs checks exact matches for Organization-specific identifiers
func compareOrgExactIDs(w io.Writer, query *Organization, index *Organization, weight float64) ScorePiece {
	if query == nil || index == nil {
		return ScorePiece{Score: 0, Weight: 0, FieldsCompared: 0, PieceType: "identifiers"}
	}

	fieldsCompared := 0
	totalWeight := 0.0
	score := 0.0
	hasMatch := false
	uniqueIdentity := false

	// Organization Registration/Tax IDs
	queryIDs := query.GovernmentIDs
	indexIDs := index.GovernmentIDs
	if hasNonEmptyGovernmentID(queryIDs) && hasNonEmptyGovernmentID(indexIDs) {
		fieldsCompared++
		totalWeight += 15.0
		for _, qID := range queryIDs {
			if isEmptyIdentifier(qID.Identifier) {
				continue
			}
			for _, iID := range indexIDs {
				if isEmptyIdentifier(iID.Identifier) {
					continue
				}
				// Exact match on all identifier fields
				if governmentIDTypeKey(qID.Type) == governmentIDTypeKey(iID.Type) &&
					countriesEqual(qID.Country, iID.Country) &&
					strings.EqualFold(normalizeIdentifier(qID.Identifier), normalizeIdentifier(iID.Identifier)) {
					score = 15.0
					hasMatch = true
					// Check every exact match. A unique ID type gives the
					// unique-identity boost, also when a non-unique type comes first.
					uniqueIdentity = uniqueIdentity || isUniqueIdentityType(qID.Type)
				}
			}
		}
	}

	finalScore := 0.0
	if totalWeight > 0 {
		finalScore = score / totalWeight
	}

	return ScorePiece{
		Score:          finalScore,
		Weight:         weight,
		Matched:        hasMatch,
		Required:       fieldsCompared > 0,
		Exact:          finalScore > 0.99,
		FieldsCompared: fieldsCompared,
		PieceType:      "identifiers",
		UniqueIdentity: uniqueIdentity,
	}
}

// compareVesselExactIDs checks exact matches for Vessel-specific identifiers
func compareVesselExactIDs(w io.Writer, query *Vessel, index *Vessel, weight float64) ScorePiece {
	if query == nil || index == nil {
		return ScorePiece{Score: 0, Weight: 0, FieldsCompared: 0, PieceType: "identifiers"}
	}

	fieldsCompared := 0
	totalWeight := 0.0
	score := 0.0
	hasMatch := false
	uniqueIdentity := false

	// IMO Number (highest weight)
	if query.IMONumber != "" {
		fieldsCompared++
		totalWeight += 15.0
		if strings.EqualFold(query.IMONumber, index.IMONumber) {
			score += 15.0
			hasMatch = true
			uniqueIdentity = true
		}
	}

	// Call Sign
	if query.CallSign != "" {
		fieldsCompared++
		totalWeight += 12.0
		if strings.EqualFold(query.CallSign, index.CallSign) {
			score += 12.0
			hasMatch = true
		}
	}

	// MMSI (Maritime Mobile Service Identity)
	if query.MMSI != "" {
		fieldsCompared++
		totalWeight += 12.0
		if strings.EqualFold(query.MMSI, index.MMSI) {
			score += 12.0
			hasMatch = true
			uniqueIdentity = true
		}
	}

	finalScore := 0.0
	if totalWeight > 0 {
		finalScore = score / totalWeight
	}

	return ScorePiece{
		Score:          finalScore,
		Weight:         weight,
		Matched:        hasMatch,
		Required:       fieldsCompared > 0,
		Exact:          finalScore > 0.99,
		FieldsCompared: fieldsCompared,
		PieceType:      "identifiers",
		UniqueIdentity: uniqueIdentity,
	}
}

// compareAircraftExactIDs checks exact matches for Aircraft-specific identifiers
func compareAircraftExactIDs(w io.Writer, query *Aircraft, index *Aircraft, weight float64) ScorePiece {
	if query == nil || index == nil {
		return ScorePiece{Score: 0, Weight: 0, FieldsCompared: 0, PieceType: "identifiers"}
	}

	fieldsCompared := 0
	totalWeight := 0.0
	score := 0.0
	hasMatch := false
	uniqueIdentity := false

	// Serial Number (highest weight)
	if query.SerialNumber != "" {
		fieldsCompared++
		totalWeight += 15.0
		if strings.EqualFold(query.SerialNumber, index.SerialNumber) {
			score += 15.0
			hasMatch = true
			uniqueIdentity = true
		}
	}

	// ICAO Code
	if query.ICAOCode != "" {
		fieldsCompared++
		totalWeight += 12.0
		if strings.EqualFold(query.ICAOCode, index.ICAOCode) {
			score += 12.0
			hasMatch = true
		}
	}

	finalScore := 0.0
	if totalWeight > 0 {
		finalScore = score / totalWeight
	}

	return ScorePiece{
		Score:          finalScore,
		Weight:         weight,
		Matched:        hasMatch,
		Required:       fieldsCompared > 0,
		Exact:          finalScore > 0.99,
		FieldsCompared: fieldsCompared,
		PieceType:      "identifiers",
		UniqueIdentity: uniqueIdentity,
	}
}

func compareExactCryptoAddresses[Q any, I any](w io.Writer, query Entity[Q], index Entity[I], weight float64) ScorePiece {
	fieldsCompared := 0
	hasMatch := false
	score := 0.0

	// Early return if either list is empty
	if len(query.CryptoAddresses) == 0 || len(index.CryptoAddresses) == 0 {
		return ScorePiece{
			Score:          0,
			Weight:         weight,
			Matched:        false,
			Required:       false,
			Exact:          false,
			FieldsCompared: 0,
			PieceType:      "crypto-exact",
		}
	}

	fieldsCompared++

	// First try exact matches (both currency and address)
	for q := range query.CryptoAddresses {
		if query.CryptoAddresses[q].Address == "" {
			continue // Skip empty addresses
		}

		for i := range index.CryptoAddresses {
			// both have currency specified - need both to match
			if query.CryptoAddresses[q].Currency != "" && index.CryptoAddresses[i].Currency != "" {
				// Check currency
				if strings.EqualFold(query.CryptoAddresses[q].Currency, index.CryptoAddresses[i].Currency) {
					goto checkAddresses
				} else {
					continue
				}
			}
			// Check addresses
		checkAddresses:
			if strings.EqualFold(query.CryptoAddresses[q].Address, index.CryptoAddresses[i].Address) {
				score = 1.0
				hasMatch = true
				goto Done
			}
		}
	}

Done:
	return ScorePiece{
		Score:          score,
		Weight:         weight,
		Matched:        hasMatch,
		Required:       false,
		Exact:          score > 0.99,
		FieldsCompared: fieldsCompared,
		PieceType:      "crypto-exact",
		UniqueIdentity: hasMatch,
	}
}

// isUniqueIdentityType reports whether an exact match on this government ID type
// is a unique-identity match. The comparison ignores letter case, so "TAX-ID" and
// "tax-id" give the same result.
func isUniqueIdentityType(t GovernmentIDType) bool {
	switch GovernmentIDType(strings.ToLower(string(t))) {
	case GovernmentIDTax, GovernmentIDBusinessRegisration, GovernmentIDCommercialRegistry:
		return false
	default:
		return t != ""
	}
}

func hasIdentifierConflict[Q any, I any](query Entity[Q], index Entity[I]) bool {
	if conflictingGovernmentIDs(governmentIDsOf(query), governmentIDsOf(index)) {
		return true
	}
	if query.Vessel != nil && index.Vessel != nil && conflictingVesselIDs(query.Vessel, index.Vessel) {
		return true
	}
	if query.Aircraft != nil && index.Aircraft != nil && conflictingAircraftIDs(query.Aircraft, index.Aircraft) {
		return true
	}
	if conflictingSwiftBICs(swiftBICsOf(query), swiftBICsOf(index)) {
		return true
	}
	return false
}

func conflictingSwiftBICs(query, index []string) bool {
	if len(query) == 0 || len(index) == 0 {
		return false
	}
	for _, qb := range query {
		for _, ib := range index {
			if norm.EqualSwiftBIC(qb, ib) {
				return false
			}
		}
	}
	return true
}

func governmentIDsOf[T any](e Entity[T]) []GovernmentID {
	if e.Person != nil && len(e.Person.GovernmentIDs) > 0 {
		return e.Person.GovernmentIDs
	}
	if e.Business != nil && len(e.Business.GovernmentIDs) > 0 {
		return e.Business.GovernmentIDs
	}
	if e.Organization != nil && len(e.Organization.GovernmentIDs) > 0 {
		return e.Organization.GovernmentIDs
	}
	return nil
}

// governmentIDTypeKey returns the key that groups government IDs by type for
// conflict detection. A known type gives the same key in any letter case, so
// "TAX-ID" and "tax-id" are the same type. Other type names keep their letter
// case.
func governmentIDTypeKey(t GovernmentIDType) GovernmentIDType {
	lower := GovernmentIDType(strings.ToLower(string(t)))
	switch lower {
	case GovernmentIDPassport, GovernmentIDDriversLicense, GovernmentIDNational,
		GovernmentIDTax, GovernmentIDSSN, GovernmentIDCedula, GovernmentIDCURP,
		GovernmentIDCUIT, GovernmentIDElectoral, GovernmentIDBusinessRegisration,
		GovernmentIDCommercialRegistry, GovernmentIDBirthCert, GovernmentIDRefugee,
		GovernmentIDDiplomaticPass, GovernmentIDPersonalID, GovernmentIDCitizenship,
		GovernmentIDNationality:
		return lower
	default:
		return t
	}
}

// governmentIDTypesCompatible reports whether two government ID types can refer
// to the same kind of ID. Known types are compared without letter case. Custom
// type names keep their letter case. An empty type is unknown, so it is
// compatible with every type.
func governmentIDTypesCompatible(a, b GovernmentIDType) bool {
	if a == "" || b == "" {
		return true
	}
	return governmentIDTypeKey(a) == governmentIDTypeKey(b)
}

func conflictingGovernmentIDs(queryIDs, indexIDs []GovernmentID) bool {
	if len(queryIDs) == 0 || len(indexIDs) == 0 {
		return false
	}
	indexByType := make(map[GovernmentIDType][]GovernmentID)
	for _, id := range indexIDs {
		if id.Type == "" || isEmptyIdentifier(id.Identifier) {
			continue
		}
		indexByType[governmentIDTypeKey(id.Type)] = append(indexByType[governmentIDTypeKey(id.Type)], id)
	}
	seen := make(map[GovernmentIDType]struct{})
	for _, qID := range queryIDs {
		if qID.Type == "" || isEmptyIdentifier(qID.Identifier) {
			continue
		}
		if _, dup := seen[governmentIDTypeKey(qID.Type)]; dup {
			continue
		}
		iIDs := indexByType[governmentIDTypeKey(qID.Type)]
		if len(iIDs) == 0 {
			continue
		}
		seen[governmentIDTypeKey(qID.Type)] = struct{}{}
		if !sameTypeIdentifierMatch(governmentIDTypeKey(qID.Type), queryIDs, iIDs) {
			return true
		}
	}
	return false
}

func sameTypeIdentifierMatch(idType GovernmentIDType, queryIDs, indexIDs []GovernmentID) bool {
	for _, qID := range queryIDs {
		if governmentIDTypeKey(qID.Type) != idType {
			continue
		}
		for _, iID := range indexIDs {
			if !countryCompatible(qID.Country, iID.Country) {
				continue
			}
			if strings.EqualFold(normalizeIdentifier(qID.Identifier), normalizeIdentifier(iID.Identifier)) {
				return true
			}
		}
	}
	return false
}

// countriesEqual reports whether two country values refer to the same country
// after normalizing ISO 3166 codes and official names via norm.Country
// (for example "RU" and "Russia"). Empty strings are equal only to each other.
func countriesEqual(a, b string) bool {
	return strings.EqualFold(norm.Country(a), norm.Country(b))
}

func countryCompatible(a, b string) bool {
	if a == "" || b == "" {
		return true
	}
	return countriesEqual(a, b)
}

func conflictingVesselIDs(query, index *Vessel) bool {
	if query.IMONumber != "" && index.IMONumber != "" && !strings.EqualFold(query.IMONumber, index.IMONumber) {
		return true
	}
	if query.MMSI != "" && index.MMSI != "" && !strings.EqualFold(query.MMSI, index.MMSI) {
		return true
	}
	return false
}

func conflictingAircraftIDs(query, index *Aircraft) bool {
	if query.SerialNumber != "" && index.SerialNumber != "" && !strings.EqualFold(query.SerialNumber, index.SerialNumber) {
		return true
	}
	return false
}

// compareExactGovernmentIDs compares government IDs across entity types
func compareExactGovernmentIDs[Q any, I any](w io.Writer, query Entity[Q], index Entity[I], weight float64) ScorePiece {
	switch query.Type {
	case EntityPerson:
		return comparePersonGovernmentIDs(query.Person, index.Person, weight)
	case EntityBusiness:
		return compareBusinessGovernmentIDs(query.Business, index.Business, weight)
	case EntityOrganization:
		return compareOrgGovernmentIDs(query.Organization, index.Organization, weight)
	default:
		return ScorePiece{
			Score:          0,
			Weight:         weight,
			Matched:        false,
			Required:       false,
			Exact:          false,
			FieldsCompared: 0,
			PieceType:      "gov-ids-exact",
		}
	}
}

// idMatch represents the result of comparing two identifiers
type idMatch struct {
	score      float64
	found      bool
	exact      bool
	hasCountry bool
	unique     bool
}

// compareIdentifiers handles the core logic of comparing two identifier values
func compareIdentifiers(queryID, indexID string, queryCountry, indexCountry string) idMatch {
	// Early return if identifiers don't match
	if !strings.EqualFold(queryID, indexID) {
		return idMatch{score: 0, found: false, exact: false}
	}

	// If neither has country, it's an exact match but flag no country
	if queryCountry == "" && indexCountry == "" {
		return idMatch{score: 1.0, found: true, exact: true, hasCountry: false}
	}

	// If only one has country, slight penalty
	if (queryCountry == "" && indexCountry != "") || (queryCountry != "" && indexCountry == "") {
		return idMatch{score: 0.9, found: true, exact: false, hasCountry: true}
	}

	// Both have country - check if they match (ISO codes vs official names)
	if countriesEqual(queryCountry, indexCountry) {
		return idMatch{score: 1.0, found: true, exact: true, hasCountry: true}
	}

	// Countries don't match - significant penalty but still count as a match
	return idMatch{score: 0.7, found: true, exact: false, hasCountry: true}
}

func comparePersonGovernmentIDs(query *Person, index *Person, weight float64) ScorePiece {
	if query == nil || index == nil {
		return ScorePiece{Score: 0, Weight: weight, FieldsCompared: 0, PieceType: "gov-ids-exact"}
	}

	qIDs := query.GovernmentIDs
	iIDs := index.GovernmentIDs

	if !hasNonEmptyGovernmentID(qIDs) || !hasNonEmptyGovernmentID(iIDs) {
		return ScorePiece{Score: 0, Weight: weight, FieldsCompared: 0, PieceType: "gov-ids-exact"}
	}

	fieldsCompared := 1
	bestMatch := idMatch{score: 0}

	for _, qID := range qIDs {
		if isEmptyIdentifier(qID.Identifier) {
			continue
		}
		for _, iID := range iIDs {
			if isEmptyIdentifier(iID.Identifier) || !governmentIDTypesCompatible(qID.Type, iID.Type) {
				continue
			}
			match := compareIdentifiers(qID.Identifier, iID.Identifier, qID.Country, iID.Country)
			if !match.found {
				continue
			}
			// Both sides must have a unique ID type. An empty type is not unique.
			match.unique = isUniqueIdentityType(qID.Type) && isUniqueIdentityType(iID.Type)
			// Check every match. Keep the best score, and set the unique-identity
			// flag if one exact match has a unique ID type on both sides. So the
			// result does not depend on the order of the IDs.
			bestMatch.score = max(bestMatch.score, match.score)
			bestMatch.found = true
			if match.exact {
				bestMatch.exact = true
				bestMatch.unique = bestMatch.unique || match.unique
			}
		}
	}

	return ScorePiece{
		Score:          bestMatch.score,
		Weight:         weight,
		Matched:        bestMatch.found,
		Required:       false,
		Exact:          bestMatch.exact,
		FieldsCompared: fieldsCompared,
		PieceType:      "gov-ids-exact",
		UniqueIdentity: bestMatch.unique,
	}
}

func compareBusinessGovernmentIDs(query *Business, index *Business, weight float64) ScorePiece {
	if query == nil || index == nil {
		return ScorePiece{Score: 0, Weight: weight, FieldsCompared: 0, PieceType: "gov-ids-exact"}
	}

	qIDs := query.GovernmentIDs
	iIDs := index.GovernmentIDs

	if !hasNonEmptyGovernmentID(qIDs) || !hasNonEmptyGovernmentID(iIDs) {
		return ScorePiece{Score: 0, Weight: weight, FieldsCompared: 0, PieceType: "gov-ids-exact"}
	}

	fieldsCompared := 1
	bestMatch := idMatch{score: 0}

	for _, qID := range qIDs {
		if isEmptyIdentifier(qID.Identifier) {
			continue
		}
		for _, iID := range iIDs {
			if isEmptyIdentifier(iID.Identifier) || !governmentIDTypesCompatible(qID.Type, iID.Type) {
				continue
			}
			// For business, we'll check the identifier and country, ignoring name for now
			match := compareIdentifiers(qID.Identifier, iID.Identifier, qID.Country, iID.Country)
			if !match.found {
				continue
			}
			// Both sides must have a unique ID type. An empty type is not unique.
			match.unique = isUniqueIdentityType(qID.Type) && isUniqueIdentityType(iID.Type)
			// Check every match. Keep the best score, and set the unique-identity
			// flag if one exact match has a unique ID type on both sides. So the
			// result does not depend on the order of the IDs.
			bestMatch.score = max(bestMatch.score, match.score)
			bestMatch.found = true
			if match.exact {
				bestMatch.exact = true
				bestMatch.unique = bestMatch.unique || match.unique
			}
		}
	}

	return ScorePiece{
		Score:          bestMatch.score,
		Weight:         weight,
		Matched:        bestMatch.found,
		Required:       false,
		Exact:          bestMatch.exact,
		FieldsCompared: fieldsCompared,
		PieceType:      "gov-ids-exact",
		UniqueIdentity: bestMatch.unique,
	}
}

func compareOrgGovernmentIDs(query *Organization, index *Organization, weight float64) ScorePiece {
	if query == nil || index == nil {
		return ScorePiece{Score: 0, Weight: weight, FieldsCompared: 0, PieceType: "gov-ids-exact"}
	}

	qIDs := query.GovernmentIDs
	iIDs := index.GovernmentIDs

	if !hasNonEmptyGovernmentID(qIDs) || !hasNonEmptyGovernmentID(iIDs) {
		return ScorePiece{Score: 0, Weight: weight, FieldsCompared: 0, PieceType: "gov-ids-exact"}
	}

	fieldsCompared := 1
	bestMatch := idMatch{score: 0}

	for _, qID := range qIDs {
		if isEmptyIdentifier(qID.Identifier) {
			continue
		}
		for _, iID := range iIDs {
			if isEmptyIdentifier(iID.Identifier) || !governmentIDTypesCompatible(qID.Type, iID.Type) {
				continue
			}
			// For orgs, we'll check the identifier and country, ignoring name for now
			match := compareIdentifiers(qID.Identifier, iID.Identifier, qID.Country, iID.Country)
			if !match.found {
				continue
			}
			// Both sides must have a unique ID type. An empty type is not unique.
			match.unique = isUniqueIdentityType(qID.Type) && isUniqueIdentityType(iID.Type)
			// Check every match. Keep the best score, and set the unique-identity
			// flag if one exact match has a unique ID type on both sides. So the
			// result does not depend on the order of the IDs.
			bestMatch.score = max(bestMatch.score, match.score)
			bestMatch.found = true
			if match.exact {
				bestMatch.exact = true
				bestMatch.unique = bestMatch.unique || match.unique
			}
		}
	}

	return ScorePiece{
		Score:          bestMatch.score,
		Weight:         weight,
		Matched:        bestMatch.found,
		Required:       false,
		Exact:          bestMatch.exact,
		FieldsCompared: fieldsCompared,
		PieceType:      "gov-ids-exact",
		UniqueIdentity: bestMatch.unique,
	}
}

func compareExactSourceList[Q any, I any](w io.Writer, query Entity[Q], index Entity[I], weight float64) ScorePiece {
	// Early return if query has no source
	if query.Source == "" {
		return ScorePiece{
			Score:          0,
			Weight:         weight,
			Matched:        false,
			Required:       false,
			Exact:          false,
			FieldsCompared: 0,
			PieceType:      "source-list",
		}
	}

	// Always count as field compared if query has a source
	fieldsCompared := 1

	// Handle case where index has no source
	if index.Source == "" {
		return ScorePiece{
			Score:          0,
			Weight:         weight,
			Matched:        false,
			Required:       false,
			Exact:          false,
			FieldsCompared: fieldsCompared,
			PieceType:      "source-list",
		}
	}

	// Compare normalized sources
	hasMatch := strings.EqualFold(string(query.Source), string(index.Source))

	return ScorePiece{
		Score:          boolToScore(hasMatch),
		Weight:         weight,
		Matched:        hasMatch,
		Required:       false,
		Exact:          hasMatch, // If matched, it's exact by definition
		FieldsCompared: fieldsCompared,
		PieceType:      "source-list",
	}
}

// contactFieldMatch handles matching logic for a single contact field type (email, phone, fax, website, domain)
type contactFieldMatch struct {
	matches    int
	totalQuery int
	score      float64
}

func compareExactContactInfo[Q any, I any](w io.Writer, query Entity[Q], index Entity[I], weight float64) ScorePiece {
	fieldsCompared := 0
	var matches []contactFieldMatch

	// Compare emails (exact match)
	if len(query.Contact.EmailAddresses) > 0 && len(index.Contact.EmailAddresses) > 0 {
		fieldsCompared++
		matches = append(matches, compareContactField(
			query.Contact.EmailAddresses,
			index.Contact.EmailAddresses,
		))
	}

	// Compare phone numbers
	if len(query.PreparedFields.Contact.PhoneNumbers) > 0 && len(index.PreparedFields.Contact.PhoneNumbers) > 0 {
		fieldsCompared++
		matches = append(matches, compareContactField(query.PreparedFields.Contact.PhoneNumbers, index.PreparedFields.Contact.PhoneNumbers))
	}

	// Compare fax numbers
	if len(query.PreparedFields.Contact.FaxNumbers) > 0 && len(index.PreparedFields.Contact.FaxNumbers) > 0 {
		fieldsCompared++
		matches = append(matches, compareContactField(query.PreparedFields.Contact.FaxNumbers, index.PreparedFields.Contact.FaxNumbers))
	}

	queryWebsites := contactWebsites(query)
	indexWebsites := contactWebsites(index)
	if len(queryWebsites) > 0 && len(indexWebsites) > 0 {
		fieldsCompared++
		matches = append(matches, compareContactField(queryWebsites, indexWebsites))
	}

	if len(query.PreparedFields.Domains) > 0 && len(index.PreparedFields.Domains) > 0 {
		fieldsCompared++
		matches = append(matches, compareDomainField(query.PreparedFields.Domains, index.PreparedFields.Domains))
	}

	if fieldsCompared == 0 {
		return ScorePiece{
			Score:          0,
			Weight:         weight,
			Matched:        false,
			Required:       false,
			Exact:          false,
			FieldsCompared: 0,
			PieceType:      "contact-exact",
		}
	}

	// Calculate final scores
	totalScore := 0.0
	totalMatches := 0
	totalQueryItems := 0

	for _, m := range matches {
		totalScore += m.score
		totalMatches += m.matches
		totalQueryItems += m.totalQuery
	}

	finalScore := totalScore / float64(len(matches))

	return ScorePiece{
		Score:          finalScore,
		Weight:         weight,
		Matched:        totalMatches > 0,
		Required:       false,
		Exact:          finalScore > 0.99,
		FieldsCompared: fieldsCompared,
		PieceType:      "contact-exact",
	}
}

// compareContactField handles the comparison logic for a single type of contact field
func compareContactField(queryValues, indexValues []string) contactFieldMatch {
	matches := 0

	for q := range queryValues {
		for i := range indexValues {
			if strings.EqualFold(queryValues[q], indexValues[i]) {
				matches++
			}
		}
	}

	score := float64(matches) / float64(len(queryValues))

	return contactFieldMatch{
		matches:    matches,
		totalQuery: len(queryValues),
		score:      score,
	}
}

func contactWebsites[T any](e Entity[T]) []string {
	if len(e.PreparedFields.Contact.Websites) > 0 {
		return e.PreparedFields.Contact.Websites
	}
	return e.Contact.Websites
}

// compareDomainField scores PSL-walked keys. Any shared name is a full match
// for this field so a more specific query (mail.suex.io) is not penalized
// against a listed eTLD+1 (suex.io).
func compareDomainField(queryValues, indexValues []string) contactFieldMatch {
	indexSet := make(map[string]struct{}, len(indexValues))
	for _, v := range indexValues {
		indexSet[v] = struct{}{}
	}
	for _, q := range queryValues {
		if _, ok := indexSet[q]; ok {
			return contactFieldMatch{
				matches:    1,
				totalQuery: len(queryValues),
				score:      1.0,
			}
		}
	}
	return contactFieldMatch{
		matches:    0,
		totalQuery: len(queryValues),
		score:      0,
	}
}

package senzing

import (
	"bufio"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/moov-io/watchman/pkg/search"
)

// ReadEntities reads Senzing-formatted records and converts them to Watchman entities.
// Supports both JSON Lines (.jsonl) and JSON Array (.json) formats.
// The format is auto-detected based on the first non-whitespace character.
// Uses streaming to handle large files without loading everything into memory.
func ReadEntities(r io.Reader, sourceList search.SourceList) ([]search.Entity[search.Value], error) {
	br := bufio.NewReader(r)

	// Find the first non-whitespace character to detect format
	var firstChar byte
	var err error
	for {
		firstChar, err = br.ReadByte()
		if err != nil {
			if err == io.EOF {
				return nil, nil // Empty input
			}
			return nil, fmt.Errorf("reading senzing input: %w", err)
		}
		if firstChar != ' ' && firstChar != '\n' && firstChar != '\r' && firstChar != '\t' {
			break
		}
	}

	// Put the character back into the stream
	if err := br.UnreadByte(); err != nil {
		return nil, fmt.Errorf("unreading byte: %w", err)
	}

	// Detect format: JSON Array starts with '[', JSON Lines starts with '{'
	if firstChar == '[' {
		return readJSONArray(br, sourceList)
	}
	return readJSONLines(br, sourceList)
}

func readJSONArray(r io.Reader, sourceList search.SourceList) ([]search.Entity[search.Value], error) {
	var entities []search.Entity[search.Value]
	decoder := json.NewDecoder(r)

	// Read opening bracket
	token, err := decoder.Token()
	if err != nil {
		return nil, fmt.Errorf("parsing senzing json array: %w", err)
	}
	if delim, ok := token.(json.Delim); !ok || delim != '[' {
		return nil, fmt.Errorf("expected JSON array, got %v", token)
	}

	// Read array elements
	for decoder.More() {
		var rec SenzingRecord
		if err := decoder.Decode(&rec); err != nil {
			return nil, fmt.Errorf("parsing senzing record: %w", err)
		}

		entity, err := ToWatchmanEntity(rec, sourceList)
		if err != nil {
			return nil, fmt.Errorf("converting record %s: %w", rec.RecordID, err)
		}
		entities = append(entities, entity)
	}

	// Read closing bracket
	if _, err := decoder.Token(); err != nil {
		return nil, fmt.Errorf("parsing senzing json array end: %w", err)
	}

	return entities, nil
}

func readJSONLines(r io.Reader, sourceList search.SourceList) ([]search.Entity[search.Value], error) {
	var entities []search.Entity[search.Value]
	scanner := bufio.NewScanner(r)

	// Increase buffer size for large records (1MB max)
	const maxScanTokenSize = 1024 * 1024
	scanner.Buffer(make([]byte, 0, maxScanTokenSize), maxScanTokenSize)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var rec SenzingRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			if scanErr := scanner.Err(); scanErr != nil {
				return nil, fmt.Errorf("scanning senzing jsonl: %w", scanErr)
			}
			return nil, fmt.Errorf("parsing line %d: %w", lineNum, err)
		}

		entity, err := ToWatchmanEntity(rec, sourceList)
		if err != nil {
			return nil, fmt.Errorf("converting record at line %d: %w", lineNum, err)
		}
		entities = append(entities, entity)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanning senzing jsonl: %w", err)
	}

	return entities, nil
}

// ToWatchmanEntity converts a SenzingRecord to a Watchman Entity.
// Handles both FEATURES array format and flat field format.
func ToWatchmanEntity(rec SenzingRecord, sourceList search.SourceList) (search.Entity[search.Value], error) {
	// Normalize the record (flatten FEATURES and arrays if present)
	normalized := normalizeRecord(rec)

	var entity search.Entity[search.Value]

	// Set basic fields
	entity.Source = sourceList
	entity.SourceID = normalized.RecordID
	entity.SourceData = normalized

	// Determine entity type based on RECORD_TYPE
	recordType := strings.ToUpper(normalized.RecordType)

	switch recordType {
	case RecordTypePerson, "INDIVIDUAL":
		populatePersonEntity(&entity, normalized)

	case RecordTypeOrganization, "BUSINESS", "COMPANY":
		populateBusinessEntity(&entity, normalized)

	default:
		// Default: if NAME_ORG is set, treat as business; otherwise as person
		if normalized.NameOrg != "" {
			populateBusinessEntity(&entity, normalized)
		} else {
			populatePersonEntity(&entity, normalized)
		}
	}

	// Keep the non-primary names (NAME_TYPE ALIAS, AKA, ...) as alt names
	altNames := extractAltNames(rec, entity.Name)

	// Extract government IDs, addresses and contact info. These can repeat in FEATURES, so
	// each entry is read on its own: the normalized record holds one value per field.
	var governmentIDs []search.GovernmentID
	for _, part := range splitFeatures(rec) {
		governmentIDs = appendUnique(governmentIDs, extractGovernmentIDs(part)...)
		entity.Addresses = appendUnique(entity.Addresses, extractAddresses(part)...)

		contact := extractContactInfo(part)
		entity.Contact.PhoneNumbers = appendUnique(entity.Contact.PhoneNumbers, contact.PhoneNumbers...)
		entity.Contact.EmailAddresses = appendUnique(entity.Contact.EmailAddresses, contact.EmailAddresses...)
		entity.Contact.Websites = appendUnique(entity.Contact.Websites, contact.Websites...)
	}
	if rec.URL != "" {
		entity.Contact.Websites = append(entity.Contact.Websites, rec.URL)
	}

	switch {
	case entity.Person != nil:
		entity.Person.AltNames = altNames
		entity.Person.GovernmentIDs = governmentIDs
	case entity.Business != nil:
		entity.Business.AltNames = altNames
		entity.Business.GovernmentIDs = governmentIDs
	}

	return entity.Normalize(), nil
}

func populatePersonEntity(entity *search.Entity[search.Value], rec SenzingRecord) {
	entity.Type = search.EntityPerson
	entity.Name = buildPersonName(rec)
	entity.Person = &search.Person{
		Name:      entity.Name,
		Gender:    parseGender(rec.Gender),
		BirthDate: parseDate(rec.DateOfBirth),
		DeathDate: parseDate(rec.DateOfDeath),
	}
}

func populateBusinessEntity(entity *search.Entity[search.Value], rec SenzingRecord) {
	entity.Type = search.EntityBusiness
	entity.Name = cmp.Or(rec.NameOrg, rec.NameFull, buildPersonName(rec))
	entity.Business = &search.Business{
		Name: entity.Name,
	}
}

// normalizeRecord flattens FEATURES array and other array formats into direct fields on the record
func normalizeRecord(rec SenzingRecord) SenzingRecord {
	out := rec

	// Flatten FEATURES if present. Name features typed as something other than
	// PRIMARY are aliases: they are read by extractAltNames and must not overwrite
	// the primary name. The first alias only stands in when a record has no other name.
	var features, aliases []map[string]any
	for _, feature := range rec.Features {
		if isAliasFeature(feature) {
			aliases = append(aliases, feature)
		} else {
			features = append(features, feature)
		}
	}
	if len(aliases) > 0 && !hasNameFeature(features) {
		features = append(features, aliases[0])
	}
	for _, feature := range features {
		for key, val := range feature {
			strVal, ok := val.(string)
			if !ok {
				// Skip non-string values gracefully
				continue
			}

			switch strings.ToUpper(key) {
			case FieldRecordType:
				out.RecordType = strVal
			case FieldNameFirst:
				out.NameFirst = strVal
			case FieldNameMiddle:
				out.NameMiddle = strVal
			case FieldNameLast:
				out.NameLast = strVal
			case FieldNameFull:
				out.NameFull = strVal
			case FieldNamePrefix:
				out.NamePrefix = strVal
			case FieldNameSuffix:
				out.NameSuffix = strVal
			case FieldNameOrg:
				out.NameOrg = strVal
			case FieldAddrLine1:
				out.AddrLine1 = strVal
			case FieldAddrLine2:
				out.AddrLine2 = strVal
			case FieldAddrLine3:
				out.AddrLine3 = strVal
			case FieldAddrCity:
				out.AddrCity = strVal
			case FieldAddrState:
				out.AddrState = strVal
			case FieldAddrPostalCode:
				out.AddrPostalCode = strVal
			case FieldAddrCountry:
				out.AddrCountry = strVal
			case FieldAddrFull:
				out.AddrFull = strVal
			case FieldSSN:
				out.SSN = strVal
			case FieldPassportNumber:
				out.PassportNumber = strVal
			case FieldPassportCountry:
				out.PassportCountry = strVal
			case FieldTaxIDNumber:
				out.TaxID = strVal
			case FieldTaxIDCountry:
				out.TaxIDCountry = strVal
			case FieldNationalIDNumber:
				out.NationalID = strVal
			case FieldNationalIDCountry:
				out.NationalIDCountry = strVal
			case FieldDriversLicNumber:
				out.DriversLicenseNumber = strVal
			case FieldDriversLicState:
				out.DriversLicenseState = strVal
			case FieldPhoneNumber:
				out.PhoneNumber = strVal
			case FieldPhoneType:
				out.PhoneType = strVal
			case FieldEmail:
				out.Email = strVal
			case FieldWebsite:
				out.Website = strVal
			case FieldDateOfBirth:
				out.DateOfBirth = strVal
			case FieldDateOfDeath:
				out.DateOfDeath = strVal
			case FieldGender:
				out.Gender = strVal
			case FieldNationality:
				out.Nationality = strVal
			case FieldRelAnchorDomain:
				out.RelAnchorDomain = strVal
			case FieldRelAnchorKey:
				out.RelAnchorKey = strVal
			case FieldRelPointerDomain:
				out.RelPointerDomain = strVal
			case FieldRelPointerKey:
				out.RelPointerKey = strVal
			case FieldRelPointerRole:
				out.RelPointerRole = strVal
			}
		}
	}

	// Flatten array formats if flat fields are empty
	if out.NameFull == "" && len(rec.Names) > 0 {
		// Fallback to first name if no primary
		primary := rec.Names[0]
		for _, name := range rec.Names {
			if strings.ToUpper(name.NameType) == "PRIMARY" {
				primary = name
				break
			}
		}
		out.NameFull = primary.NameFull
		if out.NameOrg == "" {
			out.NameOrg = primary.NameOrg
		}
	}

	if out.DateOfBirth == "" && len(rec.Dates) > 0 {
		for _, date := range rec.Dates {
			if birth, ok := date["DATE_OF_BIRTH"]; ok && birth != "" {
				out.DateOfBirth = birth
				break
			}
		}
	}

	if out.Nationality == "" && len(rec.Countries) > 0 {
		for _, country := range rec.Countries {
			if nat, ok := country["NATIONALITY"]; ok && nat != "" {
				out.Nationality = nat
				break
			}
		}
	}

	if out.RelPointerRole == "" && len(rec.Relationships) > 0 {
		// Take first relationship
		rel := rec.Relationships[0]
		out.RelPointerRole = rel["REL_POINTER_ROLE"]
		out.RelPointerDomain = rel["REL_POINTER_DOMAIN"]
		out.RelPointerKey = rel["REL_POINTER_KEY"]
		// Add more if needed
	}

	return out
}

// splitFeatures returns the flat fields of the record followed by one record per FEATURES
// entry. An entry is a complete feature, so a number never picks up another entry's country.
func splitFeatures(rec SenzingRecord) []SenzingRecord {
	flat := rec
	flat.Features = nil

	parts := []SenzingRecord{flat}
	for _, feature := range rec.Features {
		parts = append(parts, normalizeRecord(SenzingRecord{Features: []map[string]any{feature}}))
	}
	return parts
}

// appendUnique appends the values which are not already in list.
func appendUnique[T comparable](list []T, values ...T) []T {
	for _, value := range values {
		if !slices.Contains(list, value) {
			list = append(list, value)
		}
	}
	return list
}

// isAliasFeature reports whether a FEATURES entry is a name whose NAME_TYPE is set to
// something other than PRIMARY (ALIAS, AKA, ...).
func isAliasFeature(feature map[string]any) bool {
	for key, val := range feature {
		if strings.ToUpper(key) == "NAME_TYPE" {
			nameType, _ := val.(string)
			return nameType != "" && strings.ToUpper(nameType) != "PRIMARY"
		}
	}
	return false
}

// hasNameFeature reports whether any FEATURES entry carries a name field.
func hasNameFeature(features []map[string]any) bool {
	for _, feature := range features {
		if featureName(feature) != "" {
			return true
		}
	}
	return false
}

// featureName returns the name held by one FEATURES entry, if any.
func featureName(feature map[string]any) string {
	var rec SenzingRecord
	for key, val := range feature {
		strVal, _ := val.(string)
		switch strings.ToUpper(key) {
		case FieldNameOrg:
			rec.NameOrg = strVal
		case FieldNameFull:
			rec.NameFull = strVal
		case FieldNameFirst:
			rec.NameFirst = strVal
		case FieldNameMiddle:
			rec.NameMiddle = strVal
		case FieldNameLast:
			rec.NameLast = strVal
		}
	}
	return cmp.Or(rec.NameOrg, buildPersonName(rec))
}

// extractAltNames returns every name on the record other than primary, from the
// NAMES array and from FEATURES entries typed as aliases, without duplicates.
func extractAltNames(rec SenzingRecord, primary string) []string {
	var out []string
	seen := map[string]bool{strings.ToLower(strings.TrimSpace(primary)): true}
	add := func(name string) {
		name = strings.TrimSpace(name)
		key := strings.ToLower(name)
		if name == "" || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, name)
	}
	for _, name := range rec.Names {
		add(cmp.Or(name.NameOrg, name.NameFull))
	}
	for _, feature := range rec.Features {
		if isAliasFeature(feature) {
			add(featureName(feature))
		}
	}
	return out
}

func buildPersonName(rec SenzingRecord) string {
	if rec.NameFull != "" {
		return rec.NameFull
	}

	var sb strings.Builder
	if rec.NamePrefix != "" {
		sb.WriteString(rec.NamePrefix)
		sb.WriteRune(' ')
	}
	if rec.NameFirst != "" {
		sb.WriteString(rec.NameFirst)
		sb.WriteRune(' ')
	}
	if rec.NameMiddle != "" {
		sb.WriteString(rec.NameMiddle)
		sb.WriteRune(' ')
	}
	if rec.NameLast != "" {
		sb.WriteString(rec.NameLast)
		sb.WriteRune(' ')
	}
	if rec.NameSuffix != "" {
		sb.WriteString(rec.NameSuffix)
	}
	return strings.TrimSpace(sb.String())
}

func parseDate(dateStr string) *time.Time {
	if dateStr == "" {
		return nil
	}

	// Senzing typically uses YYYY-MM-DD, YYYYMMDD, or various date formats
	// Also handle partial dates like "1980"
	formats := []string{
		"2006-01-02",
		"20060102",
		"2006/01/02",
		"01/02/2006",
		"1/2/2006",
		"Jan 2, 2006",
		"January 2, 2006",
		"2006", // year only
	}

	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return &t
		}
	}
	return nil
}

func parseGender(g string) search.Gender {
	switch strings.ToUpper(g) {
	case "M", "MALE":
		return search.GenderMale
	case "F", "FEMALE":
		return search.GenderFemale
	default:
		return search.GenderUnknown
	}
}

func extractGovernmentIDs(rec SenzingRecord) []search.GovernmentID {
	var ids []search.GovernmentID

	if rec.SSN != "" {
		ids = append(ids, search.GovernmentID{
			Type:       search.GovernmentIDSSN,
			Identifier: rec.SSN,
		})
	}
	if rec.PassportNumber != "" {
		ids = append(ids, search.GovernmentID{
			Type:       search.GovernmentIDPassport,
			Country:    rec.PassportCountry,
			Identifier: rec.PassportNumber,
		})
	}
	if rec.TaxID != "" {
		ids = append(ids, search.GovernmentID{
			Type:       search.GovernmentIDTax,
			Country:    rec.TaxIDCountry,
			Identifier: rec.TaxID,
		})
	}
	if rec.NationalID != "" {
		ids = append(ids, search.GovernmentID{
			Type:       search.GovernmentIDNational,
			Country:    rec.NationalIDCountry,
			Identifier: rec.NationalID,
		})
	}
	if rec.DriversLicenseNumber != "" {
		ids = append(ids, search.GovernmentID{
			Type:       search.GovernmentIDDriversLicense,
			Country:    rec.DriversLicenseState,
			Identifier: rec.DriversLicenseNumber,
		})
	}

	// Add from Identifiers array
	for _, idEntry := range rec.Identifiers {
		idType, ok := idEntry["TRUSTED_ID_TYPE"]
		if !ok {
			continue
		}
		idNum, ok := idEntry["TRUSTED_ID_NUMBER"]
		if !ok || idNum == "" {
			continue
		}
		// Map to GovernmentID type; use string as is or map to existing
		var mappedType string
		switch strings.ToUpper(idType) {
		case "WIKIDATA":
			mappedType = "WIKIDATA" // Assume search.GovernmentIDType is string; add custom if needed
		default:
			mappedType = idType
		}
		ids = append(ids, search.GovernmentID{
			Type:       search.GovernmentIDType(mappedType),
			Identifier: idNum,
		})
	}

	return ids
}

func extractAddresses(rec SenzingRecord) []search.Address {
	// Handle ADDR_FULL separately - it's a single unparsed address string
	if rec.AddrFull != "" && rec.AddrLine1 == "" {
		return []search.Address{
			{Line1: rec.AddrFull},
		}
	}

	// Check if any parsed address fields are populated
	if rec.AddrLine1 == "" && rec.AddrCity == "" && rec.AddrCountry == "" {
		return nil
	}

	// Combine Line2 and Line3 if both exist
	line2 := rec.AddrLine2
	if rec.AddrLine3 != "" {
		if line2 != "" {
			line2 = line2 + ", " + rec.AddrLine3
		} else {
			line2 = rec.AddrLine3
		}
	}

	addr := search.Address{
		Line1:      rec.AddrLine1,
		Line2:      line2,
		City:       rec.AddrCity,
		State:      rec.AddrState,
		PostalCode: rec.AddrPostalCode,
		Country:    rec.AddrCountry,
	}

	return []search.Address{addr}
}

func extractContactInfo(rec SenzingRecord) search.ContactInfo {
	var info search.ContactInfo

	if rec.PhoneNumber != "" {
		info.PhoneNumbers = []string{rec.PhoneNumber}
	}
	if rec.Email != "" {
		info.EmailAddresses = []string{rec.Email}
	}
	if rec.Website != "" {
		info.Websites = []string{rec.Website}
	}

	return info
}

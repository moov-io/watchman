package search

import (
	"fmt"
	"strings"
	"time"

	"github.com/moov-io/watchman/internal/norm"
	"github.com/moov-io/watchman/internal/prepare"
)

type Value interface{}

type Entity[T Value] struct {
	Name   string     `json:"name"`
	Type   EntityType `json:"entityType"`
	Source SourceList `json:"sourceList"`

	// SourceID is the source data's identifier.
	SourceID string `json:"sourceID"`

	// TODO(adam): What has opensanctions done to normalize and join this data
	// Review https://www.opensanctions.org/reference/

	Person       *Person       `json:"person"`
	Business     *Business     `json:"business"`
	Organization *Organization `json:"organization"`
	Aircraft     *Aircraft     `json:"aircraft"`
	Vessel       *Vessel       `json:"vessel"`

	Contact   ContactInfo `json:"contact"`
	Addresses []Address   `json:"addresses"`

	CryptoAddresses []CryptoAddress `json:"cryptoAddresses"`

	// SwiftBICs are ISO 9362 SWIFT/BIC codes (8 or 11 characters).
	SwiftBICs []string `json:"swiftBICs,omitempty"`

	Affiliations   []Affiliation    `json:"affiliations"`
	SanctionsInfo  *SanctionsInfo   `json:"sanctionsInfo"`
	HistoricalInfo []HistoricalInfo `json:"historicalInfo"`

	PreparedFields PreparedFields `json:"-"`

	SourceData T `json:"sourceData"` // Contains all original list data with source list naming
}

type EntityType string

var (
	EntityUnknown      EntityType = "unknown"
	EntityPerson       EntityType = "person"
	EntityBusiness     EntityType = "business"
	EntityOrganization EntityType = "organization"
	EntityAircraft     EntityType = "aircraft"
	EntityVessel       EntityType = "vessel"
)

type SourceList string

func (sl SourceList) IsRequestType() bool {
	return sl == SourceAPIRequest || sl == SourceMCPRequest
}

var (
	SourceAPIRequest  SourceList = "api-request"
	SourceMCPRequest  SourceList = "mcp-request"
	SourceUSTEL       SourceList = "us_tel"
	SourceEUCSL       SourceList = "eu_csl"
	SourceUKCSL       SourceList = "uk_csl"
	SourceUSCSL       SourceList = "us_csl"
	SourceUSOFAC      SourceList = "us_ofac"
	SourceUSNonSDN    SourceList = "us_non_sdn"
	SourceUSFinCEN311 SourceList = "us_fincen_311"
	SourceUNCSL       SourceList = "un_csl"

	sourceEmpty SourceList = ""
)

type Person struct {
	Name     string   `json:"name"`
	AltNames []string `json:"altNames"`

	Gender Gender `json:"gender"`

	BirthDate    *time.Time `json:"birthDate"`
	PlaceOfBirth string     `json:"placeOfBirth"`
	DeathDate    *time.Time `json:"deathDate"`

	Titles []string `json:"titles"`

	GovernmentIDs []GovernmentID `json:"governmentIDs"`
}

type Gender string

var (
	GenderUnknown Gender = "unknown"
	GenderMale    Gender = "male"
	GenderFemale  Gender = "female"
)

type ContactInfo struct {
	EmailAddresses []string `json:"emailAddresses"`
	PhoneNumbers   []string `json:"phoneNumbers"`
	FaxNumbers     []string `json:"faxNumbers"`
	Websites       []string `json:"websites"`
	// Domains is a query-only field (?domain=). List records leave it empty.
	// Prepared domain keys live on PreparedFields.Domains.
	Domains []string `json:"domains,omitempty"`
}

// TODO(adam):
//
// Website www.tidewaterco.com;
// Email Address info@tidewaterco.com;    alt. Email Address info@tidewaterco.ir;
// Telephone: 982188553321; Alt. Telephone: 982188554432;
// Fax: 982188717367; Alt. Fax: 982188708761;
//
// 12803,"TIDEWATER MIDDLE EAST CO.",-0- ,"SDGT] [NPWMD] [IRGC] [IFSR] [IFCA",-0- ,-0- ,-0- ,-0- ,-0- ,-0- ,-0- ,"  alt. Email Address info@tidewaterco.ir; IFCA Determination - Port Operator; Additional Sanctions Information - Subject to Secondary Sanctions; Business Registration Document # 18745 (Iran);   Alt. Fax: 982188708911."

type GovernmentID struct {
	Name       string           `json:"name"`
	Type       GovernmentIDType `json:"type"`
	Country    string           `json:"country"` // ISO-3166
	Identifier string           `json:"identifier"`
}

type GovernmentIDType string

var (
	GovernmentIDPassport            GovernmentIDType = "passport"
	GovernmentIDDriversLicense      GovernmentIDType = "drivers-license"
	GovernmentIDNational            GovernmentIDType = "national-id"
	GovernmentIDTax                 GovernmentIDType = "tax-id"
	GovernmentIDSSN                 GovernmentIDType = "ssn"
	GovernmentIDCedula              GovernmentIDType = "cedula"
	GovernmentIDCURP                GovernmentIDType = "curp"
	GovernmentIDCUIT                GovernmentIDType = "cuit"
	GovernmentIDElectoral           GovernmentIDType = "electoral"
	GovernmentIDBusinessRegisration GovernmentIDType = "business-registration"
	GovernmentIDCommercialRegistry  GovernmentIDType = "commercial-registry"
	GovernmentIDBirthCert           GovernmentIDType = "birth-certificate"
	GovernmentIDRefugee             GovernmentIDType = "refugee-id"
	GovernmentIDDiplomaticPass      GovernmentIDType = "diplomatic-passport"
	GovernmentIDPersonalID          GovernmentIDType = "personal-id"
	GovernmentIDCitizenship         GovernmentIDType = "citizenship"
	GovernmentIDNationality         GovernmentIDType = "nationality"
)

type Business struct {
	Name          string         `json:"name"`
	AltNames      []string       `json:"altNames"`
	Created       *time.Time     `json:"created"`
	Dissolved     *time.Time     `json:"dissolved"`
	GovernmentIDs []GovernmentID `json:"governmentIDs"`
}

// Organization
//
// TODO(adam): https://www.opensanctions.org/reference/#schema.Organization
type Organization struct {
	Name          string         `json:"name"`
	AltNames      []string       `json:"altNames"`
	Created       *time.Time     `json:"created"`
	Dissolved     *time.Time     `json:"dissolved"`
	GovernmentIDs []GovernmentID `json:"governmentIDs"`
}

type Aircraft struct {
	Name         string       `json:"name"`
	AltNames     []string     `json:"altNames"`
	Type         AircraftType `json:"type"`
	Flag         string       `json:"flag"` // ISO-3166 // TODO(adam):
	Built        *time.Time   `json:"built"`
	ICAOCode     string       `json:"icaoCode"` // ICAO aircraft type designator
	Model        string       `json:"model"`
	SerialNumber string       `json:"serialNumber"`
}

type AircraftType string

var (
	AircraftTypeUnknown AircraftType = "unknown"
	AircraftCargo       AircraftType = "cargo"
)

// Vessel
//
// TODO(adam): https://www.opensanctions.org/reference/#schema.Vessel
type Vessel struct {
	Name                   string     `json:"name"`
	AltNames               []string   `json:"altNames"`
	IMONumber              string     `json:"imoNumber"`
	Type                   VesselType `json:"type"`
	Flag                   string     `json:"flag"` // ISO-3166 // TODO(adam):
	Built                  *time.Time `json:"built"`
	Model                  string     `json:"model"`
	Tonnage                int        `json:"tonnage"`
	MMSI                   string     `json:"mmsi"` // Maritime Mobile Service Identity
	CallSign               string     `json:"callSign"`
	GrossRegisteredTonnage int        `json:"grossRegisteredTonnage"`
	Owner                  string     `json:"owner"`
}

type VesselType string

var (
	VesselTypeUnknown VesselType = "unknown"
	VesselTypeCargo   VesselType = "cargo"
)

// CryptoAddress
//
// &cryptoAddress=XBT:x123456
type CryptoAddress struct {
	Currency string `json:"currency"`
	Address  string `json:"address"`
}

// Address is a struct which represents any physical location
//
// TODO(adam): Should probably adopt something like libpostal's naming
// https://github.com/openvenues/libpostal?tab=readme-ov-file#parser-labels
//
// Or OpenSanctions
// https://www.opensanctions.org/reference/#schema.Address
type Address struct {
	Line1      string `json:"line1"`
	Line2      string `json:"line2"`
	City       string `json:"city"`
	PostalCode string `json:"postalCode"`
	State      string `json:"state"`
	Country    string `json:"country"` // ISO-3166 code

	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

func (a Address) Format() string {
	out := fmt.Sprintf("%s %s %s %s %s %s", a.Line1, a.Line2, a.City, a.PostalCode, a.State, a.Country)
	return strings.ReplaceAll(strings.TrimSpace(out), "  ", " ")
}

type Affiliation struct {
	EntityName string `json:"entityName"`
	Type       string `json:"type"` // e.g., "Linked To", "Subsidiary Of", "Owned By"
	Details    string `json:"details,omitempty"`
}

type SanctionsInfo struct {
	Programs    []string `json:"programs"`    // e.g., "SDGT", "IRGC"
	Secondary   bool     `json:"secondary"`   // Subject to secondary sanctions
	Description string   `json:"description"` // Additional details

	// FederalRegisterNotice string `json:"federalRegisterNotice"`
	// StandardOrder         string `json:"standardOrder"`
	// LicenseRequirement    string `json:"licenseRequirement"`
	// LicensePolicy         string `json:"licensePolicy"`
	// SourceListURL         string `json:"sourceListURL"`
	// SourceInformationURL  string `json:"sourceInformationURL"`
}

type HistoricalInfo struct {
	Type  string    `json:"type"`  // e.g., "Former Name", "Previous Flag"
	Value string    `json:"value"` // The historical value
	Date  time.Time `json:"date,omitempty"`
}

type PreparedFields struct {
	Name     string
	AltNames []string

	// NameFields and AltNameFields are precomputed slices of significant terms
	NameFields    []string
	AltNameFields [][]string

	// HistoricalNames / HistoricalNameFields are precomputed "Former Name" values
	// so search does not re-normalize them on every comparison.
	HistoricalNames      []string
	HistoricalNameFields [][]string

	// Optional TF-IDF term weights aligned with NameFields / AltNameFields /
	// HistoricalNameFields. Populated at index build time when TF-IDF is enabled;
	// for query entities, NameWeights is set once per search.
	NameWeights           []float64
	AltNameWeights        [][]float64
	HistoricalNameWeights [][]float64

	Contact   ContactInfo
	Addresses []PreparedAddress

	// SwiftBICs are canonical ISO 9362 codes (XXX branch stripped).
	SwiftBICs []string

	// Domains are DNS names extracted from websites, email hosts (skipping
	// public mail providers), and query domain= values, each walked from the
	// FQDN down to eTLD+1 (publicsuffix).
	Domains []string
}

type PreparedAddress struct {
	Line1       string   `json:"line1"`
	Line1Fields []string `json:"line1Fields"`

	Line2       string   `json:"line2"`
	Line2Fields []string `json:"line2Fields"`

	City       string   `json:"city"`
	CityFields []string `json:"cityFields"`

	PostalCode string `json:"postalCode"`
	State      string `json:"state"`
	Country    string `json:"country"` // ISO-3166 code
}

func (e Entity[T]) Normalize() Entity[T] {
	// Type is the screening identity. Drop off-type sub-structs so prepared
	// aliases, JSON, and older binaries that last-write AltNames do not see
	// a co-present Business/Person/etc. block. Known type names are
	// lowercased so "Person" matches EntityPerson.
	e = clearOffTypeDetails(e)

	// Name
	e.PreparedFields.Name = prepareEntityName(e.Name, e.Type)
	e.PreparedFields.NameFields = removeStopwords(e.PreparedFields.Name)
	extraFormer := prepare.ExNames(e.Name)

	e.PreparedFields.AltNames = normalizeNames(altNamesOf(e), e.Type)

	// Alt Names
	if len(e.PreparedFields.AltNames) > 0 {
		e.PreparedFields.AltNameFields = make([][]string, len(e.PreparedFields.AltNames))
		for idx := range e.PreparedFields.AltNames {
			e.PreparedFields.AltNameFields[idx] = removeStopwords(e.PreparedFields.AltNames[idx])
		}
	}

	// Historical former names (precompute for search hot path), plus "(ex-…)" from the primary name.
	var names []string
	var fields [][]string
	for _, hist := range e.HistoricalInfo {
		if !strings.EqualFold(hist.Type, "Former Name") || hist.Value == "" {
			continue
		}
		prepared := prepareEntityName(hist.Value, e.Type)
		names = append(names, prepared)
		fields = append(fields, removeStopwords(prepared))
	}
	for _, former := range extraFormer {
		prepared := prepareEntityName(former, e.Type)
		if prepared == "" {
			continue
		}
		names = append(names, prepared)
		fields = append(fields, removeStopwords(prepared))
	}
	e.PreparedFields.HistoricalNames = names
	e.PreparedFields.HistoricalNameFields = fields

	// Contact
	e.PreparedFields.Contact.PhoneNumbers = normalizePhoneNumbers(e.Contact.PhoneNumbers)
	e.PreparedFields.Contact.FaxNumbers = normalizePhoneNumbers(e.Contact.FaxNumbers)
	e.PreparedFields.Contact.Websites = normalizeWebsites(e.Contact.Websites)
	e.PreparedFields.SwiftBICs = normalizeSwiftBICs(e.SwiftBICs)
	e.PreparedFields.Domains = normalizeDomains(e.Contact.Domains, e.Contact.Websites, e.Contact.EmailAddresses)

	// Addresses
	e.PreparedFields.Addresses = normalizeAddresses(e.Addresses)

	return e
}

func removeStopwords(input string) []string {
	if input == "" {
		return nil
	}
	return strings.Fields(prepare.RemoveStopwords(input))
}

// canonicalEntityType trims and lowercases known entity types so "Person"
// and " person " match EntityPerson. Other values keep their trimmed form.
func canonicalEntityType(t EntityType) EntityType {
	trimmed := strings.TrimSpace(string(t))
	lower := EntityType(strings.ToLower(trimmed))
	switch lower {
	case EntityPerson, EntityBusiness, EntityOrganization, EntityAircraft, EntityVessel, EntityUnknown:
		return lower
	default:
		return EntityType(trimmed)
	}
}

// altNamesOf returns aliases for the entity's Type. Unknown or empty Type
// concatenates every typed block so untyped records keep their aliases.
func altNamesOf[T any](e Entity[T]) []string {
	switch canonicalEntityType(e.Type) {
	case EntityPerson:
		if e.Person != nil {
			return e.Person.AltNames
		}
		return nil
	case EntityBusiness:
		if e.Business != nil {
			return e.Business.AltNames
		}
		return nil
	case EntityOrganization:
		if e.Organization != nil {
			return e.Organization.AltNames
		}
		return nil
	case EntityAircraft:
		if e.Aircraft != nil {
			return e.Aircraft.AltNames
		}
		return nil
	case EntityVessel:
		if e.Vessel != nil {
			return e.Vessel.AltNames
		}
		return nil
	default:
		return allTypedAltNames(e)
	}
}

func allTypedAltNames[T any](e Entity[T]) []string {
	var alts []string
	if e.Person != nil {
		alts = append(alts, e.Person.AltNames...)
	}
	if e.Business != nil {
		alts = append(alts, e.Business.AltNames...)
	}
	if e.Organization != nil {
		alts = append(alts, e.Organization.AltNames...)
	}
	if e.Aircraft != nil {
		alts = append(alts, e.Aircraft.AltNames...)
	}
	if e.Vessel != nil {
		alts = append(alts, e.Vessel.AltNames...)
	}
	return alts
}

func clearOffTypeDetails[T any](e Entity[T]) Entity[T] {
	e.Type = canonicalEntityType(e.Type)
	switch e.Type {
	case EntityPerson:
		e.Business = nil
		e.Organization = nil
		e.Aircraft = nil
		e.Vessel = nil
	case EntityBusiness:
		e.Person = nil
		e.Organization = nil
		e.Aircraft = nil
		e.Vessel = nil
	case EntityOrganization:
		e.Person = nil
		e.Business = nil
		e.Aircraft = nil
		e.Vessel = nil
	case EntityAircraft:
		e.Person = nil
		e.Business = nil
		e.Organization = nil
		e.Vessel = nil
	case EntityVessel:
		e.Person = nil
		e.Business = nil
		e.Organization = nil
		e.Aircraft = nil
	}
	return e
}

func normalizeNames(altNames []string, typ EntityType) []string {
	if len(altNames) == 0 {
		return nil
	}

	out := make([]string, len(altNames))
	for idx := range altNames {
		out[idx] = prepareEntityName(altNames[idx], typ)
	}
	return out
}

func prepareEntityName(name string, typ EntityType) string {
	name = prepare.StripLeadingPartyLabels(name)
	name, _ = prepare.SplitExNames(name)
	if typ == EntityVessel {
		name = prepare.StripTrailingVesselPlace(name)
	}
	out := prepare.LowerAndRemovePunctuation(name)
	if typ == EntityVessel {
		out = prepare.StripVesselNamePrefixes(out)
	}
	if typ == EntityBusiness || typ == EntityOrganization {
		out = prepare.CanonicalizeEnglishLegalForms(out)
	}
	return out
}

func normalizePhoneNumbers(numbers []string) []string {
	if len(numbers) == 0 {
		return nil
	}

	out := make([]string, len(numbers))
	for idx := range numbers {
		// TODO(adam): pass in Country codes to help normalize phone numbers
		out[idx] = norm.PhoneNumber(numbers[idx])
	}
	return out
}

func normalizeSwiftBICs(codes []string) []string {
	return norm.ParseSwiftBICs(codes...)
}

func normalizeWebsites(sites []string) []string {
	if len(sites) == 0 {
		return nil
	}

	out := make([]string, 0, len(sites))
	seen := make(map[string]struct{}, len(sites))
	for _, site := range sites {
		n := norm.Website(site)
		if n == "" {
			continue
		}
		if _, dup := seen[n]; dup {
			continue
		}
		seen[n] = struct{}{}
		out = append(out, n)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func normalizeDomains(domains, websites, emails []string) []string {
	var out []string
	seen := make(map[string]struct{})
	add := func(keys []string) {
		for _, key := range keys {
			if key == "" {
				continue
			}
			if _, dup := seen[key]; dup {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, key)
		}
	}
	for _, d := range domains {
		add(norm.DomainKeys(d))
	}
	for _, site := range websites {
		add(norm.DomainKeys(site))
	}
	for _, email := range emails {
		add(norm.DomainKeysFromEmail(email))
	}
	return out
}

var (
	addressCleaner = strings.NewReplacer(",", "")
)

func normalizeAddresses(addresses []Address) []PreparedAddress {
	if len(addresses) == 0 {
		return nil
	}

	out := make([]PreparedAddress, len(addresses))
	for idx := range addresses {
		out[idx] = normalizeAddress(addresses[idx])
	}
	return out
}

func normalizeAddress(addr Address) PreparedAddress {
	out := PreparedAddress{
		Line1:      addressCleaner.Replace(strings.ToLower(addr.Line1)),
		Line2:      addressCleaner.Replace(strings.ToLower(addr.Line2)),
		City:       strings.ToLower(addr.City),
		PostalCode: strings.ToLower(addr.PostalCode),
		State:      strings.ToLower(addr.State),
		Country:    strings.ToLower(norm.Country(addr.Country)),
	}

	if out.Line1 != "" {
		out.Line1Fields = strings.Fields(out.Line1)
	}
	if out.Line2 != "" {
		out.Line2Fields = strings.Fields(out.Line2)
	}
	if out.City != "" {
		out.CityFields = strings.Fields(out.City)
	}

	return out
}

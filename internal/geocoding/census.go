package geocoding

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/moov-io/iso3166"
	"github.com/moov-io/watchman"
	"github.com/moov-io/watchman/pkg/search"
)

const (
	censusBaseURL          = "https://geocoding.geo.census.gov/geocoder"
	censusDefaultBenchmark = "Public_AR_Current"
)

// censusCoverage lists the ISO 3166 codes the Census Geocoder covers:
// the United States, Puerto Rico and the U.S. Island Areas.
//
// "VG" (British Virgin Islands) is deliberately absent. norm.Country maps both
// "VG" and "VI" to "Virgin Islands", so an address whose country has already
// been normalized to that name is ambiguous and treated as out of coverage.
var censusCoverage = map[string]bool{
	"US":  true,
	"USA": true,
	"PR":  true,
	"PRI": true,
	"GU":  true,
	"GUM": true,
	"AS":  true,
	"ASM": true,
	"MP":  true,
	"MNP": true,
	"VI":  true,
	"VIR": true,
}

// CensusGeocoder implements the Geocoder interface using the U.S. Census Bureau
// Geocoding Services API. It needs no API key. Results are interpolated along
// public MAF/TIGER address ranges, so accuracy is street level, never rooftop.
//
// See https://geocoding.geo.census.gov/geocoder/Geocoding_Services_API.html
type CensusGeocoder struct {
	baseURL   string
	benchmark string
	client    *http.Client
}

type censusResponse struct {
	Result struct {
		AddressMatches []censusAddressMatch `json:"addressMatches"`
	} `json:"result"`
}

type censusAddressMatch struct {
	MatchedAddress string `json:"matchedAddress"`
	Coordinates    struct {
		X float64 `json:"x"` // longitude
		Y float64 `json:"y"` // latitude
	} `json:"coordinates"`
}

// NewCensusGeocoder creates a new Census geocoder. APIKey is not used.
func NewCensusGeocoder(conf ProviderConfig) (*CensusGeocoder, error) {
	baseURL := strings.TrimSuffix(conf.BaseURL, "/")
	if baseURL == "" {
		baseURL = censusBaseURL
	}

	benchmark := conf.Benchmark
	if benchmark == "" {
		benchmark = censusDefaultBenchmark
	}

	timeout := conf.Timeout
	if timeout == 0 {
		timeout = 10 * time.Second
	}

	return &CensusGeocoder{
		baseURL:   baseURL,
		benchmark: benchmark,
		client: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

// Name returns the provider name.
func (g *CensusGeocoder) Name() string {
	return "census"
}

// Benchmark returns the MAF/TIGER snapshot used for lookups. It is part of the
// cache key so a benchmark change never reuses another snapshot's coordinates.
func (g *CensusGeocoder) Benchmark() string {
	return g.benchmark
}

// Eligible reports whether the Census Geocoder can answer for this address.
// The Service checks it before the rate limiter, so ineligible addresses
// (outside U.S. coverage, or missing a street or locality) cost no request.
func (g *CensusGeocoder) Eligible(addr search.Address) bool {
	if strings.TrimSpace(addr.Line1) == "" {
		return false
	}
	hasZip := strings.TrimSpace(addr.PostalCode) != ""
	hasCityState := strings.TrimSpace(addr.City) != "" && strings.TrimSpace(addr.State) != ""
	if !hasZip && !hasCityState {
		return false
	}
	return censusCovers(addr.Country)
}

// censusCovers reports whether a country value is in Census coverage. An empty
// country is accepted. Codes and names are both resolved through iso3166.
func censusCovers(country string) bool {
	country = strings.TrimSpace(country)
	if country == "" {
		return true
	}
	code := strings.ToUpper(country)
	if iso3166.GetName(code) == "" {
		code = iso3166.LookupCode(country)
	}
	return censusCoverage[code]
}

// Geocode converts an address to coordinates using the Census
// /locations/address endpoint with parsed address fields.
func (g *CensusGeocoder) Geocode(ctx context.Context, addr search.Address) (*Coordinates, error) {
	if !g.Eligible(addr) {
		return nil, nil
	}

	u, err := url.Parse(g.baseURL + "/locations/address")
	if err != nil {
		return nil, fmt.Errorf("parsing base url: %w", err)
	}

	// Unit numbers (Line2) do not change Census results and can hurt the
	// match, so only Line1 is sent as the street. Empty fields are omitted.
	q := u.Query()
	q.Set("street", strings.TrimSpace(addr.Line1))
	setIfPresent(q, "city", addr.City)
	setIfPresent(q, "state", addr.State)
	setIfPresent(q, "zip", addr.PostalCode)
	q.Set("benchmark", g.benchmark)
	q.Set("format", "json")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", fmt.Sprintf("moov-io/watchman:%s", watchman.Version))

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("census returned status %d", resp.StatusCode)
	}

	var result censusResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	matches := result.Result.AddressMatches
	if len(matches) == 0 {
		// A no-match is not proof the address is absent: Census may suppress
		// sparse areas for Title 13 disclosure avoidance.
		return nil, nil
	}

	accuracy := "street"
	if len(matches) > 1 {
		accuracy = "approximate" // tie: several ranges matched
	}

	return &Coordinates{
		Latitude:  matches[0].Coordinates.Y,
		Longitude: matches[0].Coordinates.X,
		Accuracy:  accuracy,
	}, nil
}

func setIfPresent(q url.Values, key, value string) {
	if value = strings.TrimSpace(value); value != "" {
		q.Set(key, value)
	}
}

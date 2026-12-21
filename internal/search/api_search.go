package search

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/moov-io/base/log"
	"github.com/moov-io/base/strx"
	"github.com/moov-io/base/telemetry"
	"github.com/moov-io/watchman/internal/api"
	"github.com/moov-io/watchman/internal/norm"
	"github.com/moov-io/watchman/internal/prepare"
	"github.com/moov-io/watchman/pkg/address"
	"github.com/moov-io/watchman/pkg/search"
	"github.com/moov-io/watchman/pkg/sources/senzing"

	"github.com/gorilla/mux"
	"go.opentelemetry.io/otel/attribute"
)

type Controller interface {
	AppendRoutes(router *mux.Router) *mux.Router
}

func NewController(logger log.Logger, service Service, addressParser address.Parser) Controller {
	return &controller{
		logger:        logger,
		service:       service,
		addressParser: addressParser,
	}
}

type controller struct {
	logger        log.Logger
	service       Service
	addressParser address.Parser
}

func (c *controller) AppendRoutes(router *mux.Router) *mux.Router {
	router.
		Name("Search.v2").
		Methods("GET").
		Path("/v2/search").
		HandlerFunc(c.search)

	router.
		Name("ListInfo.v2").
		Methods("GET").
		Path("/v2/listinfo").
		HandlerFunc(c.listinfo)

	return router
}

func (c *controller) listinfo(w http.ResponseWriter, r *http.Request) {
	stats := c.service.LatestStats()

	api.JsonResponse(w, stats)
}

func (c *controller) search(w http.ResponseWriter, r *http.Request) {
	ctx, span := telemetry.StartSpan(r.Context(), "api-search")
	defer span.End()

	queryParams := api.NewQueryParams(r.URL)

	req, err := readSearchRequest(ctx, c.addressParser, queryParams)
	if err != nil {
		err = c.logger.Error().LogErrorf("problem reading v2 search request: %w", err).Err()
		api.ErrorResponse(w, err)
		return
	}

	algorithm, err := extractAlgorithm(queryParams)
	if err != nil {
		err = c.logger.Error().LogErrorf("problem reading v2 search request: %w", err).Err()
		api.ErrorResponse(w, err)
		return
	}

	debug, debugMinMatch, err := extractSearchDebug(queryParams)
	if err != nil {
		err = c.logger.Error().LogErrorf("problem reading v2 search request: %w", err).Err()
		api.ErrorResponse(w, err)
		return
	}

	minMatch, err := extractSearchMinMatch(queryParams)
	if err != nil {
		err = c.logger.Error().LogErrorf("problem reading v2 search request: %w", err).Err()
		api.ErrorResponse(w, err)
		return
	}

	limit, err := extractSearchLimit(queryParams)
	if err != nil {
		err = c.logger.Error().LogErrorf("problem reading v2 search request: %w", err).Err()
		api.ErrorResponse(w, err)
		return
	}

	opts := SearchOpts{
		Limit:          limit,
		MinMatch:       minMatch,
		RequestID:      queryParams.Get("requestID"),
		Debug:          debug,
		DebugMinMatch:  debugMinMatch,
		DebugSourceIDs: strings.Split(queryParams.Get("debugSourceIDs"), ","),
		Algorithm:      algorithm,
	}

	outputFormat, subformat := api.ChooseEntityFormat(r.Header, queryParams.Get("format"))
	span.SetAttributes(
		attribute.String("request_id", opts.RequestID),
		attribute.String("output_format", string(outputFormat)),
	)

	// Check we don't have extra query params
	if extra := queryParams.UnusedQueryParams(); len(extra) > 0 {
		err = c.logger.Error().LogErrorf("extra/unused query parameters in request: %v", strings.Join(extra, ",")).Err()
		api.ErrorResponse(w, err)
		return
	}

	// Perform the search
	entities, err := c.service.Search(ctx, req, opts)
	if err != nil {
		err = c.logger.Error().LogErrorf("problem with v2 search: %v", err).Err()
		api.ErrorResponse(w, err)
		return
	}

	// Render the response
	switch outputFormat {
	case api.EntityWatchman:
		err = api.JsonResponse(w, search.SearchResponse{
			Query:    req,
			Entities: entities,
		})

	case api.EntitySenzing:
		// TODO(adam): api.JsonResponse sets these headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/x-ndjson")

		opts := senzing.ExportOptions{
			Format: subformat,
		}
		err = senzing.WriteSearchedEntities(w, entities, opts)
	}
	if err != nil {
		err = c.logger.Error().LogErrorf("problem rendering search response into %v", outputFormat).Err()
		span.RecordError(err)

		api.ErrorResponse(w, err)
		return
	}
}

var (
	softResultsLimit, hardResultsLimit = 10, 100
)

func extractSearchLimit(q *api.QueryParams) (int, error) {
	return parseSearchLimit(q.Get("limit"))
}

func parseSearchLimit(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return softResultsLimit, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		// Omit the raw value so HTTP error logs are not a log-injection source.
		return 0, fmt.Errorf("invalid limit value")
	}
	if n > hardResultsLimit {
		return hardResultsLimit, nil
	}
	return n, nil
}

func extractSearchMinMatch(q *api.QueryParams) (float64, error) {
	return parseSearchMinMatch(q.Get("minMatch"))
}

func parseSearchMinMatch(raw string) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0.00, nil
	}
	n, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		// Omit the raw value so HTTP error logs are not a log-injection source.
		return 0, fmt.Errorf("invalid minMatch value")
	}
	if n < 0 || n > 1 {
		return 0, fmt.Errorf("minMatch must be between 0.0 and 1.0")
	}
	return n, nil
}

func extractSearchDebug(q *api.QueryParams) (bool, float64, error) {
	return parseSearchDebug(q.Get("debug"))
}

// parseSearchDebug reads ?debug=.
//
// Boolean true/yes/1 attaches field-level debug to every returned hit.
// A value with a decimal point (0.80, 1.0) is a match threshold: debug is
// attached only when match is at least that score. debug=1 stays boolean so
// existing clients keep the old "all returned hits" behavior.
func parseSearchDebug(raw string) (bool, float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false, 0, nil
	}

	if strings.Contains(raw, ".") {
		n, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			// Omit the raw value so HTTP error logs are not a log-injection source.
			return false, 0, fmt.Errorf("invalid debug threshold")
		}
		if n < 0 || n > 1 {
			return false, 0, fmt.Errorf("debug threshold must be between 0.0 and 1.0")
		}
		return true, n, nil
	}

	if strx.Yes(raw) {
		return true, 0, nil
	}
	if isSearchDebugOff(raw) {
		return false, 0, nil
	}
	// Omit the raw value so HTTP error logs are not a log-injection source.
	return false, 0, fmt.Errorf("invalid debug value")
}

func isSearchDebugOff(raw string) bool {
	switch strings.ToLower(raw) {
	case "0", "f", "false", "n", "no", "off":
		return true
	}
	return false
}

func extractAlgorithm(q *api.QueryParams) (search.StringMatchAlgorithm, error) {
	return search.ParseStringMatchAlgorithm(q.Get("algorithm"))
}

func readSearchRequest(ctx context.Context, addressParser address.Parser, q *api.QueryParams) (search.Entity[search.Value], error) {
	var err error
	var req search.Entity[search.Value]

	req.Name = strings.TrimSpace(q.Get("name"))
	req.Type = search.EntityType(strings.TrimSpace(strings.ToLower(q.Get("type"))))
	req.Source = cmp.Or(search.SourceList(q.Get("source")), search.SourceAPIRequest)
	req.SourceID = q.Get("sourceID")

	switch req.Type {
	case search.EntityPerson:
		req.Person = &search.Person{
			Name:          req.Name,
			AltNames:      q.GetAll("altNames"),
			Gender:        search.Gender(prepare.NormalizeGender(q.Get("gender"))),
			BirthDate:     readDate(q.Get("birthDate")),
			DeathDate:     readDate(q.Get("deathDate")),
			Titles:        q.GetAll("titles"),
			GovernmentIDs: readGovernmentIDs(q),
		}

	case search.EntityBusiness:
		req.Business = &search.Business{
			Name:          req.Name,
			AltNames:      q.GetAll("altNames"),
			Created:       readDate(q.Get("created")),
			Dissolved:     readDate(q.Get("dissolved")),
			GovernmentIDs: readGovernmentIDs(q),
		}

	case search.EntityOrganization:
		req.Organization = &search.Organization{
			Name:          req.Name,
			AltNames:      q.GetAll("altNames"),
			Created:       readDate(q.Get("created")),
			Dissolved:     readDate(q.Get("dissolved")),
			GovernmentIDs: readGovernmentIDs(q),
		}

	case search.EntityAircraft:
		req.Aircraft = &search.Aircraft{
			Name:         req.Name,
			AltNames:     q.GetAll("altNames"),
			Type:         search.AircraftType(q.Get("aircraftType")),
			Flag:         q.Get("flag"),
			Built:        readDate(q.Get("built")),
			ICAOCode:     q.Get("icaoCode"),
			Model:        q.Get("model"),
			SerialNumber: q.Get("serialNumber"),
		}

	case search.EntityVessel:
		req.Vessel = &search.Vessel{
			Name:      req.Name,
			AltNames:  q.GetAll("altNames"),
			IMONumber: q.Get("imoNumber"),
			Type:      search.VesselType(q.Get("vesselType")),
			Flag:      q.Get("flag"),
			Built:     readDate(q.Get("built")),
			Model:     q.Get("model"),
			MMSI:      q.Get("mmsi"),
			CallSign:  q.Get("callSign"),
			Owner:     q.Get("owner"),
		}
		if v := strings.TrimSpace(q.Get("tonnage")); v != "" {
			req.Vessel.Tonnage, err = readInt(v)
			if err != nil {
				return req, fmt.Errorf("reading vessel tonnage: %w", err)
			}
		}
		if v := strings.TrimSpace(q.Get("grossRegisteredTonnage")); v != "" {
			req.Vessel.GrossRegisteredTonnage, err = readInt(v)
			if err != nil {
				return req, fmt.Errorf("reading vessel GrossRegisteredTonnage: %w", err)
			}
		}
	}

	// Contact Info
	req.Contact.EmailAddresses = readStrings(q.GetAll("email"), q.GetAll("emailAddress"), q.GetAll("emailAddresses"))
	req.Contact.PhoneNumbers = readStrings(q.GetAll("phone"), q.GetAll("phoneNumber"), q.GetAll("phoneNumbers"))
	req.Contact.FaxNumbers = readStrings(q.GetAll("fax"), q.GetAll("faxNumber"), q.GetAll("faxNumbers"))
	req.Contact.Websites = readStrings(q.GetAll("website"), q.GetAll("websites"))
	req.Contact.Domains = readStrings(q.GetAll("domain"), q.GetAll("domains"))

	addresses := readStrings(q.GetAll("address"), q.GetAll("addresses"))
	req.Addresses = readAddresses(ctx, addressParser, addresses)

	cryptoAddresses := readStrings(q.GetAll("cryptoAddress"), q.GetAll("cryptoAddresses"))
	req.CryptoAddresses = readCryptoCurrencyAddresses(cryptoAddresses)

	req.SwiftBICs = readStrings(q.GetAll("swift"), q.GetAll("bic"))

	// TODO(adam):
	// Affiliations   []Affiliation    `json:"affiliations"`
	// SanctionsInfo  *SanctionsInfo   `json:"sanctionsInfo"`
	// HistoricalInfo []HistoricalInfo `json:"historicalInfo"`

	return req.Normalize(), nil
}

var (
	allowedDateFormats = []string{"2006-01-02", "2006-01", "2006"}
)

func readDate(input string) *time.Time {
	if input == "" {
		return nil
	}

	for _, format := range allowedDateFormats {
		tt, err := time.Parse(format, input)
		if err == nil {
			return &tt
		}
	}
	return nil
}

func readInt(input string) (int, error) {
	n, err := strconv.ParseInt(input, 10, 20) // -524,288 to 523,767
	if err != nil {
		return 0, err
	}
	return int(n), nil
}

func readStrings(inputs ...[]string) []string {
	var out []string
	for _, items := range inputs {
		for _, item := range items {
			out = append(out, strings.TrimSpace(item))
		}
	}
	return out
}

// governmentIDTypeAliases maps short query names to the government ID types
// that list entries use. Without an alias the type does not match the type on
// the list entry, because the scorer compares types by name.
var governmentIDTypeAliases = map[string]search.GovernmentIDType{
	"national": search.GovernmentIDNational,
	"tax":      search.GovernmentIDTax,
}

// knownGovernmentIDTypes are the types that Watchman defines. The scorer treats a
// known type by its exact lowercase name.
var knownGovernmentIDTypes = map[string]search.GovernmentIDType{}

func init() {
	for _, t := range []search.GovernmentIDType{
		search.GovernmentIDPassport, search.GovernmentIDDriversLicense, search.GovernmentIDNational,
		search.GovernmentIDTax, search.GovernmentIDSSN, search.GovernmentIDCedula, search.GovernmentIDCURP,
		search.GovernmentIDCUIT, search.GovernmentIDElectoral, search.GovernmentIDBusinessRegisration,
		search.GovernmentIDCommercialRegistry, search.GovernmentIDBirthCert, search.GovernmentIDRefugee,
		search.GovernmentIDDiplomaticPass, search.GovernmentIDPersonalID, search.GovernmentIDCitizenship,
		search.GovernmentIDNationality,
	} {
		knownGovernmentIDTypes[string(t)] = t
	}
}

// normalizeGovernmentIDType returns the government ID type for the name in a
// gov_<name> query parameter. An alias or a known type in any letter case maps to
// the lowercase type. Other names pass through unchanged.
func normalizeGovernmentIDType(name string) search.GovernmentIDType {
	lower := strings.ToLower(name)
	if t, ok := governmentIDTypeAliases[lower]; ok {
		return t
	}
	if t, ok := knownGovernmentIDTypes[lower]; ok {
		return t
	}
	return search.GovernmentIDType(name)
}

func readGovernmentIDs(q *api.QueryParams) []search.GovernmentID {
	queryKeys := q.WithPrefix("gov_")

	var out []search.GovernmentID
	for idx := range queryKeys {
		// A type can be repeated, e.g. two passports: gov_passport=US:1&gov_passport=GB:2
		for _, value := range q.GetAll(queryKeys[idx]) {
			country, identifier, ok := strings.Cut(value, ":")
			if !ok {
				continue
			}

			g := search.GovernmentID{
				Type:       normalizeGovernmentIDType(strings.TrimPrefix(queryKeys[idx], "gov_")),
				Country:    country,
				Identifier: identifier,
			}

			out = append(out, g)
		}
	}
	return out
}

func readAddresses(ctx context.Context, addressParser address.Parser, inputs []string) []search.Address {
	out := make([]search.Address, len(inputs))

	for idx, input := range inputs {
		out[idx] = address.Parse(ctx, addressParser, input)
		out[idx].Country = norm.Country(out[idx].Country)
	}

	return out
}

func readCryptoCurrencyAddresses(inputs []string) []search.CryptoAddress {
	var out []search.CryptoAddress
	for _, input := range inputs {
		// Query param looks like: cryptoAddress=XBT:x123456
		parts := strings.Split(input, ":")
		if len(parts) == 2 {
			out = append(out, search.CryptoAddress{
				Currency: strings.ToUpper(parts[0]),
				Address:  parts[1],
			})
		}
	}
	return out
}

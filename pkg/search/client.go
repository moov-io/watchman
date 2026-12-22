package search

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

// Client defines the interface for interacting with the Watchman service.
type Client interface {
	// ListInfo retrieves the available data lists from a Watchman service.
	ListInfo(ctx context.Context) (ListInfoResponse, error)

	// SearchByEntity performs a search for entities (e.g., individuals, businesses) based
	// on the provided query and search options.
	//
	// The query parameter specifies the entity fields to search for - populated fields are compared.
	//
	// The opts parameter allows customization of the search behavior, such as filters or limits.
	//
	// The method returns a SearchResponse containing the search results or an error if the
	// request fails.
	//
	// Example:
	//   ctx := context.Background()
	//   query := search.Entity[search.Value]{...}
	//   opts := SearchOpts{Limit: 10}
	//
	//   resp, err := client.SearchByEntity(ctx, query, opts)
	//   if err != nil {
	//       log.Fatal(err)
	//   }
	SearchByEntity(ctx context.Context, entity Entity[Value], opts SearchOpts) (SearchResponse, error)

	// IngestFile uploads a file to the Watchman service for updating a data set.
	//
	// The fileType parameter specifies the type (dataset name) of file being uploaded (e.g., fincen-person).
	// This aligns with a schema defined under Watchman.Ingest.Files in the yaml config.
	// Currently only CSV files are supported.
	//
	// The file parameter is an io.Reader containing the file data. The method returns an
	// IngestFileResponse with details about the ingestion process or an error if the request fails.
	//
	// Example:
	//   file, err := os.Open("sanctions.csv")
	//   if err != nil {
	//       log.Fatal(err)
	//   }
	//   defer file.Close()
	//
	//   resp, err := client.IngestFile(ctx, "fincen-person", file)
	//   if err != nil {
	//       log.Fatal(err)
	//   }
	IngestFile(ctx context.Context, fileType string, file io.Reader) (IngestFileResponse, error)

	// ExportFile retrieves a set of entities from Watchman that have been ingested.
	//
	// The fileType parameter specifies the dataset name (e.g., "fincen-person") as defined in the
	// Watchman.Ingest.Files YAML configuration.
	ExportFile(ctx context.Context, fileType string) ([]Entity[Value], error)

	// RefreshStatus retrieves the status of the current or most recent data refresh.
	RefreshStatus(ctx context.Context) (RefreshStatusResponse, error)

	// DataRefresh triggers an on-demand data refresh. The refresh runs in the
	// background; poll RefreshStatus to observe progress and completion.
	// It returns an error if a refresh is already running.
	DataRefresh(ctx context.Context) (RefreshStatusResponse, error)

	// Lists returns the latest stored snapshot of each downloaded list.
	// Requires a configured database (HTTP 501 without one). A configured
	// database with no snapshots returns an empty lists array.
	Lists(ctx context.Context) (ListsResponse, error)

	// ListRefs returns stored snapshots for one list, newest first.
	ListRefs(ctx context.Context, listName string) (ListRefsResponse, error)

	// ListEntities pages entities from a stored list snapshot (default ref is latest).
	ListEntities(ctx context.Context, listName string, opts ListEntitiesOpts) (ListEntitiesResponse, error)

	// ListEntity returns one entity from a stored list snapshot.
	ListEntity(ctx context.Context, listName, sourceID string, ref string) (ListEntityRecord, error)

	// ListDiff compares two stored snapshots of a list. An empty From uses the
	// previous snapshot of To (default latest).
	ListDiff(ctx context.Context, listName string, opts ListDiffOpts) (ListDiffResponse, error)
}

func NewClient(httpClient *http.Client, baseAddress string) Client {
	httpClient = cmp.Or(httpClient, &http.Client{
		Timeout: 20 * time.Second,
	})

	retryableclient := retryablehttp.NewClient()
	retryableclient.HTTPClient = httpClient
	retryableclient.Logger = nil // disable logging
	// Default retryablehttp errors embed method + full request URL (query string
	// included). Search queries often carry PII, so omit the URI entirely.
	retryableclient.ErrorHandler = func(resp *http.Response, err error, numTries int) (*http.Response, error) {
		if resp != nil && resp.Body != nil {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			resp.Body.Close()
		}
		if err != nil {
			return nil, fmt.Errorf("giving up after %d attempt(s): %w", numTries, withoutRequestURL(err))
		}
		if resp != nil {
			return nil, fmt.Errorf("giving up after %d attempt(s): %s", numTries, resp.Status)
		}
		return nil, fmt.Errorf("giving up after %d attempt(s)", numTries)
	}

	return &client{
		client:      retryableclient,
		baseAddress: baseAddress,
	}
}

// withoutRequestURL drops *url.Error's Op/URL (which include the request URI and
// query string) and returns the underlying cause. Other errors pass through.
func withoutRequestURL(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) && ue.Err != nil {
		return ue.Err
	}
	return err
}

type client struct {
	client      *retryablehttp.Client
	baseAddress string
}

type ListInfoResponse struct {
	Lists      map[string]int    `json:"lists"`
	ListHashes map[string]string `json:"listHashes"`

	StartedAt time.Time `json:"startedAt"`
	EndedAt   time.Time `json:"endedAt"`

	// Version is the version of Watchman that returned results.
	Version string `json:"version"`
}

func responseError(statusCode int, body io.Reader) error {
	var er struct {
		Error string `json:"error"`
	}
	err := json.NewDecoder(io.LimitReader(body, 64<<10)).Decode(&er)
	if er.Error != "" {
		return fmt.Errorf("status %d: %s", statusCode, er.Error)
	}
	if err != nil {
		var syntaxErr *json.SyntaxError
		var typeErr *json.UnmarshalTypeError
		if !errors.Is(err, io.EOF) && !errors.As(err, &syntaxErr) && !errors.As(err, &typeErr) {
			return fmt.Errorf("status %d: %w", statusCode, err)
		}
	}
	return fmt.Errorf("status %d", statusCode)
}

// ListInfo retrieves the available data lists from a Watchman service.
func (c *client) ListInfo(ctx context.Context) (ListInfoResponse, error) {
	addr := c.baseAddress + "/v2/listinfo"

	var out ListInfoResponse
	req, err := retryablehttp.NewRequestWithContext(ctx, "GET", addr, nil)
	if err != nil {
		return out, fmt.Errorf("creating listinfo request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return out, fmt.Errorf("listinfo GET: %w", withoutRequestURL(err))
	}
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}

	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("listinfo GET failed: %w", responseError(resp.StatusCode, resp.Body))
	}

	err = json.NewDecoder(resp.Body).Decode(&out)
	if err != nil {
		return out, fmt.Errorf("decoding listinfo response: %w", err)
	}
	return out, nil
}

// RefreshStatusResponse describes the current or most recent data refresh.
type RefreshStatusResponse struct {
	State   string `json:"state"`
	Trigger string `json:"trigger,omitempty"`

	StartedAt  *time.Time `json:"startedAt,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
	Duration   string     `json:"duration,omitempty"`

	LastError string `json:"lastError,omitempty"`
}

// RefreshStatus retrieves the status of the current or most recent data refresh.
func (c *client) RefreshStatus(ctx context.Context) (RefreshStatusResponse, error) {
	addr := c.baseAddress + "/v2/data/refresh"

	var out RefreshStatusResponse
	req, err := retryablehttp.NewRequestWithContext(ctx, "GET", addr, nil)
	if err != nil {
		return out, fmt.Errorf("creating refresh status request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return out, fmt.Errorf("refresh status GET: %w", withoutRequestURL(err))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("refresh status GET failed with status %d", resp.StatusCode)
	}

	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return out, fmt.Errorf("decoding refresh status response: %w", err)
	}
	return out, nil
}

// DataRefresh triggers an on-demand data refresh that runs in the background.
func (c *client) DataRefresh(ctx context.Context) (RefreshStatusResponse, error) {
	addr := c.baseAddress + "/v2/data/refresh"

	var out RefreshStatusResponse
	req, err := retryablehttp.NewRequestWithContext(ctx, "POST", addr, nil)
	if err != nil {
		return out, fmt.Errorf("creating data refresh request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return out, fmt.Errorf("data refresh POST: %w", withoutRequestURL(err))
	}
	defer resp.Body.Close()

	// The server returns a Status body for both accepted and conflict responses.
	switch resp.StatusCode {
	case http.StatusAccepted, http.StatusConflict:
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			return out, fmt.Errorf("decoding data refresh response: %w", err)
		}
	}

	switch resp.StatusCode {
	case http.StatusAccepted:
		return out, nil
	case http.StatusConflict:
		return out, fmt.Errorf("data refresh already running")
	default:
		return out, fmt.Errorf("data refresh failed with status %d", resp.StatusCode)
	}
}

type SearchResponse struct {
	Query Entity[Value] `json:"query"`

	Entities []SearchedEntity[Value] `json:"entities"`
}

func (s *SearchResponse) UnmarshalJSON(data []byte) error {
	var aux struct {
		Query    Entity[Value]           `json:"query"`
		Entities []SearchedEntity[Value] `json:"entities"`
		Error    string                  `json:"error"`
	}
	err := json.Unmarshal(data, &aux)
	if err != nil {
		return err
	}
	if aux.Error != "" {
		return errors.New(aux.Error)
	}

	s.Query = aux.Query
	s.Entities = aux.Entities

	return nil
}

type SearchOpts struct {
	Limit    int
	MinMatch float64
	// Debug attaches typed details and a plaintext debug trail to every returned hit (?debug=yes).
	Debug bool
	// DebugMinMatch attaches debug only to returned hits whose Match is at least
	// this value (?debug=0.80). When set, it takes precedence over Debug.
	DebugMinMatch float64
	Algorithm     StringMatchAlgorithm
}

// SearchByEntity searches for entities (e.g., individuals, businesses) using the provided query fields and
// search options via a GET request to /v2/search.
//
// The entity parameter specifies the fields to search for, where populated fields are matched against the Watchman instance.
// The opts parameter customizes the search with options like limit (result count), minimum match score (MinMatch), or debug mode.
//
// The method returns a SearchResponse containing the query and matching entities or an error if the request, URL construction, or JSON decoding fails.
func (c *client) SearchByEntity(ctx context.Context, entity Entity[Value], opts SearchOpts) (SearchResponse, error) {
	var out SearchResponse

	// Build the URL
	addr, err := url.Parse(c.baseAddress + "/v2/search")
	if err != nil {
		return out, fmt.Errorf("problem creating baseAddress: %w", err)
	}

	// Set query parameters
	addr.RawQuery = BuildQueryParameters(SetSearchOpts(addr.Query(), opts), entity).Encode()

	// Make the request
	req, err := retryablehttp.NewRequestWithContext(ctx, "GET", addr.String(), nil)
	if err != nil {
		return out, fmt.Errorf("creating search request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return out, fmt.Errorf("search by entity: %w", withoutRequestURL(err))
	}
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}

	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("search by entity failed: %w", responseError(resp.StatusCode, resp.Body))
	}

	err = json.NewDecoder(resp.Body).Decode(&out)
	if err != nil {
		return out, fmt.Errorf("decoding search by entity response: %w", err)
	}
	return out, nil
}

func SetSearchOpts(q url.Values, opts SearchOpts) url.Values {
	if opts.Limit > 0 {
		q.Set("limit", strconv.Itoa(opts.Limit))
	}
	if opts.MinMatch > 0.00 {
		q.Set("minMatch", fmt.Sprintf("%.2f", opts.MinMatch))
	}
	if opts.DebugMinMatch > 0 {
		q.Set("debug", formatDebugThreshold(opts.DebugMinMatch))
	} else if opts.Debug {
		q.Set("debug", "yes")
	}
	if opts.Algorithm != "" {
		q.Set("algorithm", string(opts.Algorithm))
	}

	return q
}

func formatDebugThreshold(n float64) string {
	s := strconv.FormatFloat(n, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

func BuildQueryParameters(q url.Values, entity Entity[Value]) url.Values {
	q.Set("type", string(entity.Type))

	if src := string(entity.Source); src != "" {
		q.Set("source", src)
	}

	if entity.Name != "" {
		q.Set("name", entity.Name)
	}

	// Person, Business, Organization, Aircraft, Vessel
	if entity.Person != nil {
		setPersonParameters(q, entity)
	}
	if entity.Business != nil {
		setBusinessParameters(q, entity)
	}
	if entity.Organization != nil {
		setOrganizationParameters(q, entity)
	}
	if entity.Aircraft != nil {
		setAircraftParameters(q, entity)
	}
	if entity.Vessel != nil {
		setVesselParameters(q, entity)
	}

	// ContactInfo, Addresses, CryptoAddresses, etc
	setContactInfo(q, entity.Contact)
	setAddresses(q, entity.Addresses)
	setCryptoAddresses(q, entity.CryptoAddresses)
	setSwiftBICs(q, entity.SwiftBICs)

	return q
}

const (
	yyyymmdd = "2006-01-02"
)

func setPersonParameters(q url.Values, entity Entity[Value]) {
	if entity.Person == nil {
		return
	}

	if entity.Person.Name != "" {
		q.Set("name", entity.Person.Name) // replaces what was set
	}
	for _, alt := range entity.Person.AltNames {
		q.Add("altNames", alt)
	}
	if g := string(entity.Person.Gender); g != "" {
		q.Set("gender", g)
	}
	if entity.Person.BirthDate != nil {
		q.Set("birthDate", entity.Person.BirthDate.Format(yyyymmdd))
	}
	if entity.Person.DeathDate != nil {
		q.Set("deathDate", entity.Person.DeathDate.Format(yyyymmdd))
	}
	for _, title := range entity.Person.Titles {
		q.Add("titles", title)
	}

	setGovernmentIDs(q, entity.Person.GovernmentIDs)
}

func setBusinessParameters(q url.Values, entity Entity[Value]) {
	if entity.Business == nil {
		return
	}

	if entity.Business.Name != "" {
		q.Set("name", entity.Business.Name) // replaces what was set
	}
	for _, alt := range entity.Business.AltNames {
		q.Add("altNames", alt)
	}
	if entity.Business.Created != nil {
		q.Set("created", entity.Business.Created.Format(yyyymmdd))
	}
	if entity.Business.Dissolved != nil {
		q.Set("dissolved", entity.Business.Dissolved.Format(yyyymmdd))
	}

	setGovernmentIDs(q, entity.Business.GovernmentIDs)
}

func setOrganizationParameters(q url.Values, entity Entity[Value]) {
	if entity.Organization == nil {
		return
	}

	if entity.Organization.Name != "" {
		q.Set("name", entity.Organization.Name) // replaces what was set
	}
	for _, alt := range entity.Organization.AltNames {
		q.Add("altNames", alt)
	}
	if entity.Organization.Created != nil {
		q.Set("created", entity.Organization.Created.Format(yyyymmdd))
	}
	if entity.Organization.Dissolved != nil {
		q.Set("dissolved", entity.Organization.Dissolved.Format(yyyymmdd))
	}

	setGovernmentIDs(q, entity.Organization.GovernmentIDs)
}

func setAircraftParameters(q url.Values, entity Entity[Value]) {
	if entity.Aircraft == nil {
		return
	}

	if entity.Aircraft.Name != "" {
		q.Set("name", entity.Aircraft.Name) // replaces what was set
	}
	for _, alt := range entity.Aircraft.AltNames {
		q.Add("altNames", alt)
	}
	if t := string(entity.Aircraft.Type); t != "" {
		q.Set("aircraftType", t)
	}
	if entity.Aircraft.Flag != "" {
		q.Set("flag", entity.Aircraft.Flag)
	}
	if entity.Aircraft.Built != nil {
		q.Set("built", entity.Aircraft.Built.Format(yyyymmdd))
	}
	if entity.Aircraft.ICAOCode != "" {
		q.Set("icaoCode", entity.Aircraft.ICAOCode)
	}
	if entity.Aircraft.Model != "" {
		q.Set("model", entity.Aircraft.Model)
	}
	if entity.Aircraft.SerialNumber != "" {
		q.Set("serialNumber", entity.Aircraft.SerialNumber)
	}
}

func setVesselParameters(q url.Values, entity Entity[Value]) {
	if entity.Vessel == nil {
		return
	}

	if entity.Vessel.Name != "" {
		q.Set("name", entity.Vessel.Name) // replaces what was set
	}
	for _, alt := range entity.Vessel.AltNames {
		q.Add("altNames", alt)
	}
	if entity.Vessel.IMONumber != "" {
		q.Set("imoNumber", entity.Vessel.IMONumber)
	}
	if t := string(entity.Vessel.Type); t != "" {
		q.Set("vesselType", t)
	}
	if entity.Vessel.Flag != "" {
		q.Set("flag", entity.Vessel.Flag)
	}
	if entity.Vessel.Built != nil {
		q.Set("built", entity.Vessel.Built.Format(yyyymmdd))
	}
	if entity.Vessel.Model != "" {
		q.Set("model", entity.Vessel.Model)
	}
	if entity.Vessel.Tonnage > 0 {
		q.Set("tonnage", strconv.Itoa(entity.Vessel.Tonnage))
	}
	if entity.Vessel.MMSI != "" {
		q.Set("mmsi", entity.Vessel.MMSI)
	}
	if entity.Vessel.CallSign != "" {
		q.Set("callSign", entity.Vessel.CallSign)
	}
	if entity.Vessel.GrossRegisteredTonnage > 0 {
		q.Set("grossRegisteredTonnage", strconv.Itoa(entity.Vessel.GrossRegisteredTonnage))
	}
	if entity.Vessel.Owner != "" {
		q.Set("owner", entity.Vessel.Owner)
	}
}

func setGovernmentIDs(q url.Values, ids []GovernmentID) {
	for _, id := range ids {
		key := fmt.Sprintf("gov_%s", string(id.Type))
		value := fmt.Sprintf("%s:%s", id.Country, id.Identifier)

		q.Add(key, value)
	}
}

func setContactInfo(q url.Values, info ContactInfo) {
	for _, email := range info.EmailAddresses {
		q.Add("emailAddress", email)
	}
	for _, phone := range info.PhoneNumbers {
		q.Add("phoneNumber", phone)
	}
	for _, fax := range info.FaxNumbers {
		q.Add("faxNumber", fax)
	}
	for _, website := range info.Websites {
		q.Add("website", website)
	}
	for _, domain := range info.Domains {
		q.Add("domain", domain)
	}
}

func setAddresses(q url.Values, addresses []Address) {
	for _, addr := range addresses {
		q.Add("address", addr.Format())
	}
}

func setCryptoAddresses(q url.Values, cryptoAddresses []CryptoAddress) {
	for _, addr := range cryptoAddresses {
		q.Add("cryptoAddress", fmt.Sprintf("%s:%s", addr.Currency, addr.Address))
	}
}

func setSwiftBICs(q url.Values, codes []string) {
	for _, code := range codes {
		if strings.TrimSpace(code) != "" {
			q.Add("swift", code)
		}
	}
}

type IngestFileResponse struct {
	FileType string          `json:"fileType"`
	Entities []Entity[Value] `json:"entities"`
}

// IngestFile uploads a CSV file to the Watchman service to update a dataset via a POST request to /v2/ingest/{fileType}.
//
// The fileType parameter specifies the dataset name (e.g., "fincen-person") as defined in the
// Watchman.Ingest.Files YAML configuration. The file parameter is an io.Reader containing the
// CSV file data.
//
// The method returns an IngestFileResponse with the file type and ingested entities
// or an error if the request, URL construction, or JSON decoding fails.
func (c *client) IngestFile(ctx context.Context, fileType string, file io.Reader) (IngestFileResponse, error) {
	var out IngestFileResponse

	// Build the URL
	addr, err := url.Parse(c.baseAddress + fmt.Sprintf("/v2/ingest/%s", url.PathEscape(fileType)))
	if err != nil {
		return out, fmt.Errorf("problem creating baseAddress: %w", err)
	}

	// Make the request
	req, err := retryablehttp.NewRequestWithContext(ctx, "POST", addr.String(), file)
	if err != nil {
		return out, fmt.Errorf("creating ingest file request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return out, fmt.Errorf("ingest file: %w", withoutRequestURL(err))
	}
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}

	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("ingest file failed: %w", responseError(resp.StatusCode, resp.Body))
	}

	err = json.NewDecoder(resp.Body).Decode(&out)
	if err != nil {
		return out, fmt.Errorf("decoding ingest file response: %w", err)
	}
	return out, nil
}

// ExportFile retrieves a set of entities from Watchman that have been ingested.
//
// The fileType parameter specifies the dataset name (e.g., "fincen-person") as defined in the
// Watchman.Ingest.Files YAML configuration.
func (c *client) ExportFile(ctx context.Context, fileType string) ([]Entity[Value], error) {
	var out []Entity[Value]

	// Build the URL
	addr, err := url.Parse(c.baseAddress + fmt.Sprintf("/v2/export/%s", url.PathEscape(fileType)))
	if err != nil {
		return out, fmt.Errorf("problem creating baseAddress: %w", err)
	}

	// Make the request
	req, err := retryablehttp.NewRequestWithContext(ctx, "GET", addr.String(), nil)
	if err != nil {
		return out, fmt.Errorf("creating export file request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return out, fmt.Errorf("export file: %w", withoutRequestURL(err))
	}
	if resp != nil && resp.Body != nil {
		defer resp.Body.Close()
	}

	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("export file failed: %w", responseError(resp.StatusCode, resp.Body))
	}

	err = json.NewDecoder(resp.Body).Decode(&out)
	if err != nil {
		return out, fmt.Errorf("decoding export file response: %w", err)
	}
	return out, nil
}

package geocoding

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/moov-io/base/log"
	"github.com/moov-io/watchman/pkg/search"
	"github.com/stretchr/testify/require"
)

// censusHQResponse is a trimmed live response for the Census HQ example in the
// Census Geocoder documentation (4600 Silver Hill Rd, Washington, DC 20233).
const censusHQResponse = `{"result":{"input":{"address":{"street":"4600 Silver Hill Rd","city":"Washington","state":"DC","zip":"20233"},"benchmark":{"benchmarkName":"Public_AR_Current"}},"addressMatches":[{"tigerLine":{"side":"L","tigerLineId":"76355984"},"coordinates":{"x":-76.92748724230096,"y":38.84601622386617},"addressComponents":{"fromAddress":"4600","toAddress":"4700","streetName":"SILVER HILL","suffixType":"RD","city":"WASHINGTON","state":"DC","zip":"20233"},"matchedAddress":"4600 SILVER HILL RD, WASHINGTON, DC, 20233"}]}}`

var censusHQ = search.Address{
	Line1:      "4600 Silver Hill Rd",
	City:       "Washington",
	State:      "DC",
	PostalCode: "20233",
	Country:    "US",
}

func TestCensusGeocoder_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/locations/address", r.URL.Path)

		q := r.URL.Query()
		require.Equal(t, "4600 Silver Hill Rd", q.Get("street"))
		require.Equal(t, "Washington", q.Get("city"))
		require.Equal(t, "DC", q.Get("state"))
		require.Equal(t, "20233", q.Get("zip"))
		require.Equal(t, "Public_AR_Current", q.Get("benchmark"))
		require.Equal(t, "json", q.Get("format"))
		require.Contains(t, r.Header.Get("User-Agent"), "moov-io/watchman")

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(censusHQResponse))
	}))
	defer server.Close()

	geocoder, err := NewCensusGeocoder(ProviderConfig{BaseURL: server.URL})
	require.NoError(t, err)

	coords, err := geocoder.Geocode(context.Background(), censusHQ)
	require.NoError(t, err)
	require.NotNil(t, coords)
	require.InDelta(t, 38.84601622386617, coords.Latitude, 0.000001)
	require.InDelta(t, -76.92748724230096, coords.Longitude, 0.000001)
	require.Equal(t, "street", coords.Accuracy)
}

func TestCensusGeocoder_OmitsEmptyFieldsAndLine2(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		require.Equal(t, "4600 Silver Hill Rd", q.Get("street"))
		require.Equal(t, "20233", q.Get("zip"))
		require.False(t, q.Has("city"))
		require.False(t, q.Has("state"))
		w.Write([]byte(censusHQResponse))
	}))
	defer server.Close()

	geocoder, err := NewCensusGeocoder(ProviderConfig{BaseURL: server.URL})
	require.NoError(t, err)

	coords, err := geocoder.Geocode(context.Background(), search.Address{
		Line1:      "4600 Silver Hill Rd",
		Line2:      "Suite 100",
		PostalCode: "20233",
		Country:    "United States",
	})
	require.NoError(t, err)
	require.NotNil(t, coords)
}

func TestCensusGeocoder_CustomBenchmark(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Public_AR_ACS2026", r.URL.Query().Get("benchmark"))
		w.Write([]byte(censusHQResponse))
	}))
	defer server.Close()

	geocoder, err := NewCensusGeocoder(ProviderConfig{BaseURL: server.URL + "/", Benchmark: "Public_AR_ACS2026"})
	require.NoError(t, err)
	require.Equal(t, "Public_AR_ACS2026", geocoder.Benchmark())

	_, err = geocoder.Geocode(context.Background(), censusHQ)
	require.NoError(t, err)
}

func TestCensusGeocoder_NoMatches(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"result":{"input":{},"addressMatches":[]}}`))
	}))
	defer server.Close()

	geocoder, err := NewCensusGeocoder(ProviderConfig{BaseURL: server.URL})
	require.NoError(t, err)

	coords, err := geocoder.Geocode(context.Background(), censusHQ)
	require.NoError(t, err)
	require.Nil(t, coords)
}

func TestCensusGeocoder_Tie(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"result":{"addressMatches":[
			{"coordinates":{"x":-76.9,"y":38.8},"matchedAddress":"A"},
			{"coordinates":{"x":-77.1,"y":38.9},"matchedAddress":"B"}]}}`))
	}))
	defer server.Close()

	geocoder, err := NewCensusGeocoder(ProviderConfig{BaseURL: server.URL})
	require.NoError(t, err)

	coords, err := geocoder.Geocode(context.Background(), censusHQ)
	require.NoError(t, err)
	require.NotNil(t, coords)
	require.InDelta(t, 38.8, coords.Latitude, 0.000001)
	require.InDelta(t, -76.9, coords.Longitude, 0.000001)
	require.Equal(t, "approximate", coords.Accuracy)
}

func TestCensusGeocoder_HTTPError(t *testing.T) {
	for _, status := range []int{http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
			}))
			t.Cleanup(server.Close)

			geocoder, err := NewCensusGeocoder(ProviderConfig{BaseURL: server.URL})
			require.NoError(t, err)

			coords, err := geocoder.Geocode(context.Background(), censusHQ)
			require.Error(t, err)
			require.Contains(t, err.Error(), "census returned status")
			require.Nil(t, coords)
		})
	}
}

func TestCensusGeocoder_IneligibleMakesNoRequest(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Write([]byte(censusHQResponse))
	}))
	defer server.Close()

	geocoder, err := NewCensusGeocoder(ProviderConfig{BaseURL: server.URL})
	require.NoError(t, err)

	cases := map[string]search.Address{
		"empty line1":          {City: "Washington", State: "DC", PostalCode: "20233", Country: "US"},
		"russia":               {Line1: "1 Red Square", City: "Moscow", PostalCode: "109012", Country: "Russia"},
		"iran code":            {Line1: "1 Main", City: "Tehran", State: "TE", Country: "IR"},
		"no city state or zip": {Line1: "4600 Silver Hill Rd", Country: "US"},
		"city without state":   {Line1: "4600 Silver Hill Rd", City: "Washington", Country: "US"},
		"british virgin isl":   {Line1: "1 Main St", City: "Road Town", PostalCode: "VG1110", Country: "VG"},
		"ambiguous virgin isl": {Line1: "1 Main St", City: "Road Town", PostalCode: "VG1110", Country: "Virgin Islands"},
	}
	for name, addr := range cases {
		t.Run(name, func(t *testing.T) {
			require.False(t, geocoder.Eligible(addr))
			coords, err := geocoder.Geocode(context.Background(), addr)
			require.NoError(t, err)
			require.Nil(t, coords)
		})
	}
	require.Zero(t, calls.Load())
}

func TestCensusGeocoder_EligibleCountries(t *testing.T) {
	geocoder, err := NewCensusGeocoder(ProviderConfig{})
	require.NoError(t, err)

	for _, country := range []string{
		"", "US", "us", "USA", "United States", "united states",
		"PR", "PRI", "Puerto Rico", "GU", "GUM", "AS", "ASM", "MP", "MNP",
		"VI", "VIR", "U.S. Virgin Islands",
	} {
		addr := search.Address{Line1: "1 Main St", PostalCode: "00901", Country: country}
		require.True(t, geocoder.Eligible(addr), "country %q", country)
	}
}

func TestCensusGeocoder_Name(t *testing.T) {
	geocoder, err := NewCensusGeocoder(ProviderConfig{})
	require.NoError(t, err)
	require.Equal(t, "census", geocoder.Name())
	require.Equal(t, "Public_AR_Current", geocoder.Benchmark())
}

func TestCensusGeocoder_NoAPIKeyRequired(t *testing.T) {
	svc, err := NewService(log.NewTestLogger(), Config{
		Enabled:  true,
		Provider: ProviderConfig{Name: "census"},
	}, nil)
	require.NoError(t, err)
	require.Equal(t, "census", svc.geocoder.Name())
}

func TestService_IneligibleSkipsLimiterAndProvider(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Write([]byte(censusHQResponse))
	}))
	defer server.Close()

	svc, err := NewService(log.NewTestLogger(), Config{
		Enabled:  true,
		Provider: ProviderConfig{Name: "census", BaseURL: server.URL},
		// One token per hour: an ineligible address that waited on the
		// limiter would block this test past its deadline.
		RateLimit: RateLimitConfig{RequestsPerSecond: 1.0 / 3600, Burst: 1},
	}, nil)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Use the only token on a real lookup.
	coords, err := svc.GeocodeAddress(ctx, censusHQ)
	require.NoError(t, err)
	require.NotNil(t, coords)

	// Ineligible addresses return at once, without a token or a request.
	for i := 0; i < 5; i++ {
		coords, err := svc.GeocodeAddress(ctx, search.Address{Line1: "1 Red Square", City: "Moscow", PostalCode: "109012", Country: "Russia"})
		require.NoError(t, err)
		require.Nil(t, coords)
	}
	require.Equal(t, int32(1), calls.Load())
}

func TestService_AddressCacheKey_ScopedByProviderAndBenchmark(t *testing.T) {
	census, err := NewCensusGeocoder(ProviderConfig{})
	require.NoError(t, err)
	censusACS, err := NewCensusGeocoder(ProviderConfig{Benchmark: "Public_AR_ACS2026"})
	require.NoError(t, err)
	nominatim, err := NewNominatimGeocoder(ProviderConfig{})
	require.NoError(t, err)

	key := func(g Geocoder) string {
		return (&Service{geocoder: g}).addressCacheKey(censusHQ)
	}

	require.NotEqual(t, key(census), key(nominatim), "providers must not share cache entries")
	require.NotEqual(t, key(census), key(censusACS), "benchmarks must not share cache entries")
	require.Equal(t, key(census), key(census))
}

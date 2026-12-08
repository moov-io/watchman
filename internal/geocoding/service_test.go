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

func TestService_Disabled(t *testing.T) {
	conf := Config{Enabled: false}
	svc, err := NewService(log.NewTestLogger(), conf, nil)
	require.NoError(t, err)
	require.Nil(t, svc)
}

func TestService_APIKeyFromEnv(t *testing.T) {
	cases := []struct {
		name     string
		confKey  string
		envValue string
		expected string
	}{
		{
			name:     "from env var only",
			envValue: "env-key",
			expected: "env-key",
		},
		{
			name:     "env var overrides config field",
			confKey:  "yaml-key",
			envValue: "env-key",
			expected: "env-key",
		},
		{
			name:     "from config field only",
			confKey:  "yaml-key",
			expected: "yaml-key",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GEOCODING_API_KEY", tc.envValue)

			conf := Config{
				Enabled: true,
				Provider: ProviderConfig{
					Name:   "opencage", // OpenCage requires an API key
					APIKey: tc.confKey,
				},
			}
			svc, err := NewService(log.NewTestLogger(), conf, nil)
			require.NoError(t, err)

			require.Equal(t, tc.expected, svc.geocoder.(*OpenCageGeocoder).apiKey)
		})
	}
}

func TestService_GeocodeAddress_NilService(t *testing.T) {
	var svc *Service
	coords, err := svc.GeocodeAddress(context.Background(), search.Address{})
	require.NoError(t, err)
	require.Nil(t, coords)
}

func TestService_GeocodeAddresses_NilService(t *testing.T) {
	var svc *Service
	addresses := []search.Address{{Line1: "123 Main St"}}
	result := svc.GeocodeAddresses(context.Background(), addresses)
	require.Equal(t, addresses, result)
}

func TestService_AddressCacheKey(t *testing.T) {
	svc := &Service{}

	addr1 := search.Address{Line1: "123 Main", City: "NYC", Country: "US"}
	addr2 := search.Address{Line1: "123 Main", City: "NYC", Country: "US"}
	addr3 := search.Address{Line1: "456 Oak", City: "LA", Country: "US"}

	key1 := svc.addressCacheKey(addr1)
	key2 := svc.addressCacheKey(addr2)
	key3 := svc.addressCacheKey(addr3)

	require.Equal(t, key1, key2, "same addresses should have same cache key")
	require.NotEqual(t, key1, key3, "different addresses should have different cache keys")
}

func TestService_L1Cache(t *testing.T) {
	conf := Config{
		Enabled: true,
		Provider: ProviderConfig{
			Name:   "nominatim", // Nominatim doesn't require API key
			APIKey: "",
		},
		RateLimit: RateLimitConfig{
			RequestsPerSecond: 10,
			Burst:             10,
		},
		Cache: CacheConfig{
			L1MaxSize: 100,
			L1TTL:     time.Hour,
		},
	}

	svc, err := NewService(log.NewTestLogger(), conf, nil)
	require.NoError(t, err)
	require.NotNil(t, svc)

	// Test cache key generation
	addr := search.Address{
		Line1:   "123 Main St",
		City:    "New York",
		State:   "NY",
		Country: "US",
	}

	key := svc.addressCacheKey(addr)
	require.NotEmpty(t, key)

	// Test L1 cache operations
	coords := &Coordinates{Latitude: 40.7128, Longitude: -74.0060, Accuracy: "rooftop"}
	svc.setL1Cache(key, coords)

	cached := svc.checkL1Cache(key)
	require.NotNil(t, cached)
	require.Equal(t, 40.7128, cached.Latitude)
	require.Equal(t, -74.0060, cached.Longitude)
	require.Equal(t, "rooftop", cached.Accuracy)
}

func TestService_L1Cache_TTLExpiration(t *testing.T) {
	conf := Config{
		Enabled: true,
		Provider: ProviderConfig{
			Name: "nominatim",
		},
		RateLimit: RateLimitConfig{
			RequestsPerSecond: 10,
			Burst:             10,
		},
		Cache: CacheConfig{
			L1MaxSize: 100,
			L1TTL:     1 * time.Millisecond, // Very short TTL for testing
		},
	}

	svc, err := NewService(log.NewTestLogger(), conf, nil)
	require.NoError(t, err)
	require.NotNil(t, svc)

	key := "test-key"
	coords := &Coordinates{Latitude: 40.7128, Longitude: -74.0060}
	svc.setL1Cache(key, coords)

	// Wait for TTL to expire
	time.Sleep(10 * time.Millisecond)

	cached := svc.checkL1Cache(key)
	require.Nil(t, cached, "cache entry should be expired")
}

func TestDefaultConfig(t *testing.T) {
	conf := DefaultConfig()

	require.False(t, conf.Enabled)
	require.Equal(t, "opencage", conf.Provider.Name)
	require.Equal(t, 10*time.Second, conf.Provider.Timeout)
	require.Equal(t, float64(1), conf.RateLimit.RequestsPerSecond)
	require.Equal(t, 5, conf.RateLimit.Burst)
	require.Equal(t, 10000, conf.Cache.L1MaxSize)
	require.Equal(t, 24*time.Hour, conf.Cache.L1TTL)
	require.True(t, conf.Cache.L2Enabled)
}

func TestService_AddressCacheKey_StreetLine(t *testing.T) {
	svc := &Service{}

	addr1 := search.Address{Line1: "123 Main St", City: "Anytown", PostalCode: "90210", State: "CA", Country: "US"}
	addr2 := search.Address{Line1: "456 Oak Ave", City: "Anytown", PostalCode: "90210", State: "CA", Country: "US"}

	require.NotEqual(t, svc.addressCacheKey(addr1), svc.addressCacheKey(addr2),
		"different street lines in one city and postal code need their own cache keys")
}

func TestService_GeocodeAddress_MissThenHit(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Write([]byte(`[{"lat":"38.8976387","lon":"-77.0365528","class":"place","type":"house"}]`))
	}))
	defer server.Close()

	svc, err := NewService(log.NewTestLogger(), Config{
		Enabled:   true,
		Provider:  ProviderConfig{Name: "nominatim", BaseURL: server.URL},
		RateLimit: RateLimitConfig{RequestsPerSecond: 10, Burst: 10},
	}, nil)
	require.NoError(t, err)

	addr := search.Address{Line1: "1600 Pennsylvania Avenue NW", City: "Washington", State: "DC", Country: "US"}

	type outcome struct {
		first, second *Coordinates
		err1, err2    error
	}
	done := make(chan outcome, 1)
	go func() {
		var out outcome
		// L1 miss: calls the provider and stores the result.
		out.first, out.err1 = svc.GeocodeAddress(context.Background(), addr)
		if out.err1 == nil {
			// L1 hit: served from cache.
			out.second, out.err2 = svc.GeocodeAddress(context.Background(), addr)
		}
		done <- out
	}()

	select {
	case out := <-done:
		require.NoError(t, out.err1)
		require.NotNil(t, out.first)
		require.NoError(t, out.err2)
		require.NotNil(t, out.second)
	case <-time.After(5 * time.Second):
		t.Fatal("GeocodeAddress blocked: an L1 miss must not hold the cache lock")
	}
	require.Equal(t, int32(1), calls.Load())
}

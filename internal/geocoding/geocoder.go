package geocoding

import (
	"context"

	"github.com/moov-io/watchman/pkg/search"
)

// Coordinates represents geographic coordinates returned by a geocoding provider.
type Coordinates struct {
	Latitude  float64
	Longitude float64
	// Accuracy indicates the precision level of the geocoding result.
	// Possible values: "rooftop", "street", "city", "state", "country", "approximate"
	Accuracy string
}

// Geocoder is the interface that geocoding providers must implement.
type Geocoder interface {
	// Geocode converts an address to geographic coordinates.
	// Returns nil coordinates if the address cannot be geocoded.
	Geocode(ctx context.Context, address search.Address) (*Coordinates, error)

	// Name returns the provider name for logging and metrics.
	Name() string
}

// eligibilityChecker is implemented by providers that cover only some
// addresses. The Service skips an ineligible address before the rate limiter
// and caches, so it costs no request and writes no cache entry. Providers that
// do not implement it are asked about any address with a non-empty Format().
type eligibilityChecker interface {
	Eligible(address search.Address) bool
}

// benchmarker is implemented by providers whose results depend on a data
// snapshot (the Census benchmark). The snapshot name is part of the cache key.
type benchmarker interface {
	Benchmark() string
}

// NoOpGeocoder is a geocoder that does nothing, used when geocoding is disabled.
type NoOpGeocoder struct{}

func (n *NoOpGeocoder) Geocode(ctx context.Context, address search.Address) (*Coordinates, error) {
	return nil, nil
}

func (n *NoOpGeocoder) Name() string {
	return "noop"
}

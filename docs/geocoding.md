---
layout: page
title: Geocoding
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

# Geocoding

Watchman can attach latitude and longitude to **list** addresses at refresh time. It is optional and **off by default** (since v0.57.0). Providers: OpenCage, Nominatim, Google Maps, or the U.S. Census Geocoder.

Geocoding does **not** change match scores today. Address similarity still compares parsed text fields (line, city, state, postal code, country). Coordinates are stored on each `Address` (`latitude` / `longitude`), returned in search JSON, and shown in the UI.

Use it when a downstream system wants a map pin, a distance filter you apply yourself, or a stable lat/long on exported records. Skip it if you only need Watchman to score names and IDs.

## What happens when it is on

On each list refresh, Watchman walks every loaded entity that has addresses and calls the provider (one goroutine per entity). Hits go through an in-memory LRU (L1) and, if you enable it, a database cache (L2). Failed lookups leave the address unchanged; they do not fail the refresh.

Query-time `address=` on `/v2/search` is parsed (libpostal / usaddress / deepparse). Those query addresses are **not** geocoded. Scoring still compares the parsed fields.

## Tradeoffs

| Factor | What you pay | Why it matters |
|--------|--------------|----------------|
| Startup / refresh time | One provider call per distinct address, rate-limited (default 1.5 req/s, burst 5) | A list with tens of thousands of addresses can take hours on a cold cache. L1/L2 caches make later refreshes cheap. |
| Money / quota | OpenCage and Google are paid APIs. Nominatim is free with a [usage policy](https://operations.osmfoundation.org/policies/nominatim/). Census is free but covers only the U.S. and its territories | Default 1.5 req/s is meant to stay polite. Self-host Nominatim if you cannot use a commercial key. Census suits lists that are mostly U.S. addresses; global lists still need another provider. |
| Memory / DB | L1 holds up to `L1MaxSize` entries (default 10,000) for `L1TTL` (default 24h). L2 writes to MySQL/Postgres | L2 needs the `Database` block. Without it, coordinates are recomputed after restart. |
| Score | No change | `Similarity` does not use lat/long. Turning geocoding on will not move `minMatch` hits. |
| Privacy | Full street addresses leave your network | Prefer a self-hosted Nominatim if addresses must stay inside your network. |

Rate-limit and cache YAML: [Configuration](/watchman/config/#geocoding).

## When it would change a score

It would only matter if scoring compared coordinates (for example a distance threshold between two pins). That path is not implemented. Two records at “123 Main St, Springfield” vs “123 Main Street, Springfield, IL” still match on tokens and country folding, with or without geocoding.

If you need distance logic, read `latitude` / `longitude` from the search response (or from ingest/export) and apply it in your application.

## Providers

Set `Watchman.Geocoding.Enabled: true` and a provider name. `GEOCODING_API_KEY` overrides `Provider.ApiKey`.

### OpenCage

[OpenCage Geocoding API](https://opencagedata.com/). Config name: `opencage`. Paid key required for production volume.

### Google

[Google Geocoding API](https://developers.google.com/maps/documentation/geocoding). Config name: `google`. Paid key required.

### Nominatim

[Nominatim](https://nominatim.org/) (OpenStreetMap). Config name: `nominatim`. No API key. Set `Provider.BaseURL` to a [self-hosted](https://nominatim.org/release-docs/latest/admin/Installation/) instance for production. The public OSM endpoint is for light, policy-compliant use only.

### Census

[U.S. Census Bureau Geocoding Services API](https://geocoding.geo.census.gov/geocoder/Geocoding_Services_API.html). Config name: `census`. No API key, no fee.

- **Coverage.** The United States, Puerto Rico, Guam, American Samoa, the Northern Mariana Islands and the U.S. Virgin Islands. Addresses with another country, no street line, or neither a ZIP code nor both city and state are skipped before the rate limiter, so they cost no request. An empty country is attempted. Watchman normalizes both `VG` (British Virgin Islands) and `VI` to "Virgin Islands", so an address whose country has already been normalized to that name is skipped; `VI` or "U.S. Virgin Islands" on the raw record is attempted.
- **Accuracy.** Coordinates are interpolated along public MAF/TIGER address ranges, so accuracy is `street`, never rooftop. When several ranges match, Watchman takes the first and reports `approximate`. Census may return a slightly different street (another suffix or direction); that is expected matching.
- **No match is not absence.** Census can withhold matches in sparse areas for Title 13 disclosure avoidance. A miss does not mean the address or the entity does not exist.
- **Benchmark.** `Provider.Benchmark` picks the MAF/TIGER snapshot, default `Public_AR_Current`. Use the name, not the numeric id. `Public_AR_Current` moves about twice a year, and the L2 cache has no TTL: truncate `geocoding_cache` after a Census release if you want fresh interpolations. Truncating L2 does not drop in-memory L1 entries (default TTL 24h), so restart Watchman instances or wait for L1 expiry before expecting fresh coordinates. The benchmark is part of the cache key, so changing it never reuses another snapshot's coordinates.
- **Caching.** The coordinates come from a U.S. government public extract (17 U.S.C. 105), so storing them in the L1 and L2 caches is allowed. Do not put Census HTTP responses behind a shared HTTP cache.
- **Politeness.** Census publishes no request limit but reserves the right to block callers. Keep `RequestsPerSecond: 1` and `Burst: 1` against the public host.
- **Privacy.** Street lines go to a U.S. federal agency. Self-host Nominatim if addresses must stay inside your network.

```yaml
  Geocoding:
    Enabled: true
    Provider:
      Name: "census"
      Timeout: "10s"
      Benchmark: "Public_AR_Current"
    RateLimit:
      RequestsPerSecond: 1
      Burst: 1
```

This product uses Census Bureau geocoding services (public MAF/TIGER address ranges) but is not endorsed or certified by the Census Bureau. TIGER/Line is a registered trademark of the U.S. Census Bureau.

Suggested citation: U.S. Census Bureau, Census Geocoder, benchmark Public_AR_Current, https://geocoding.geo.census.gov/geocoder/

The cache key includes the provider name (and the Census benchmark), so switching providers never reuses another provider's coordinates.

To add a provider, [open an issue](https://github.com/moov-io/watchman/issues/new).

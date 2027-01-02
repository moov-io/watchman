---
layout: page
title: Configuration
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

## Configuration

Practical recipe: [Using Watchman](/watchman/using-watchman/).

 1. [File](#file)
   1. [Environment Variables](#environment-variables)
   1. [Metrics](#metrics)
 1. [Download](#download)
 1. [Search](#search)
 1. [Geocoding](#geocoding)
 1. [libpostal](#libpostal)
 1. [Deepparse](#deepparse) (optional alternative to libpostal)
 1. [MCP](#mcp)
 1. [Ingest](#ingest)
 1. [Included Lists](#included-lists)
 1. [Additional data sources](#additional-data-sources)

The settings that matter most in production are **which lists you load**, **which fields you send on each search**, and **`minMatch`**. Name-algorithm environment flags change results very little. If you screen names in Arabic, Cyrillic, or Chinese, enable embeddings with `CROSS_SCRIPT_ONLY`. See [Using Watchman](/watchman/using-watchman/).

#### Search Configuration

1. [TF-IDF Configuration](#tf-idf-configuration)
1. [Cross Script Embeddings Configuration](#cross-script-embeddings-configuration)
1. [Similarity Configuration](#similarity-configuration) (`SEARCH_MAX_IN_FLIGHT`, Jaro-Winkler flags, etc.)

#### Source List Configuration

1. [European Union](#european-union)
1. [Open Sanctions](#open-sanctions)
1. [United Kingdom](#united-kingdom)
1. [United States](#united-states)

#### Data Persistence

1. [Download reliability](#download-reliability)
1. [Persistence Disclaimer](#data-persistence)
1. [List history](/watchman/list-history/)

### File

Set the `APP_CONFIG` environment variable with a filepath to a yaml file containing the following:

```yaml
Watchman:
  Servers:
    BindAddress: ":8084"
    AdminAddress: ":9094"
    # /debug/pprof on the admin port. Omitted keeps historical behavior
    # (all profiles, unauthenticated). Disable in production, or set Secret.
    # Pprof:
    #   Enabled: false
    #   Secret: ""
    #   Block: false
    #   Mutex: false

  Telemetry:
    ServiceName: "watchman"

  # Database:
  #   DatabaseName: "watchman"
  #   MySQL:
  #     Address: "tcp(mysql:3306)"
  #     User: "watchman"
  #     Password: "watchman"
  #   Postgres:
  #     Address: "postgres:5432"
  #     User: "watchman"
  #     Password: "watchman"
  #     Connections:
  #       MaxOpen: 50
  #       MaxIdle: 50
  #       MaxLifetime: "60s"
  #       MaxIdleTime: "60s"
```

`BindAddress` is the business API. `AdminAddress` is a **separate port** for Prometheus metrics, `/version`, and `/debug/pprof` so deployments can firewall, bind internally, or block admin without touching search. Watchman is not designed to be served directly on the internet. See [Network access](/watchman/network/).

Omitting `Servers.Pprof` keeps historical behavior: every Go pprof handler is registered on the admin port with no authentication, and block/mutex sampling follow the `PPROF_BLOCK` / `PPROF_MUTEX` environment variables. Heap and goroutine profiles can include in-memory list data, so production should set `Enabled: false` or a non-empty `Secret`. A secret requires `Authorization: Bearer <secret>` or `X-Pprof-Token: <secret>`. Put `Secret` in `APP_CONFIG_SECRETS` rather than the main config file.

`Enabled: true` with `Block` / `Mutex` left false turns those two profiles off even if `PPROF_BLOCK` or `PPROF_MUTEX` is set. Per-profile `PPROF_*` variables (for example `PPROF_ALLOCS=no`) still apply when pprof is enabled.

### Metrics

The admin server (`AdminAddress`, `:9094` by default) serves Prometheus metrics at
`/metrics`, including Go runtime and process collectors plus a duration histogram for
every request the API server handles. Metrics on this port are unauthenticated by design.
`/debug/pprof` is also on this port unless `Servers.Pprof.Enabled` is false. Do not
expose `:9094` on the public internet.

```
watchman_http_request_duration_seconds_bucket{method="GET",route="/v2/search",code="200",le="0.25"}
watchman_http_request_duration_seconds_sum{...}
watchman_http_request_duration_seconds_count{...}
```

The `route` label is the registered path template, not the requested path — so
`/v2/ingest/{fileType}` stays one time series no matter how many file types are seen, and
query strings never reach the labels. Requests matching no route are recorded as
`route="unmatched"`.

```promql
# p95 search latency
histogram_quantile(0.95, sum(rate(
  watchman_http_request_duration_seconds_bucket{route="/v2/search"}[5m])) by (le))

# request rate by route
sum(rate(watchman_http_request_duration_seconds_count[5m])) by (route)
```

### Download

```yaml
  Download:
    RefreshInterval: "12h"
    InitialDataDirectory: ""

    # Specify which lists to download and include in Watchman results
    # Examples: us_csl, us_ofac, us_non_sdn, us_fincen_311, uk_csl, eu_csl, un_csl
    IncludedLists:
      - "us_csl"
      - "us_ofac"

    # Source-list names for which download or parse errors are suppressed.
    # A failed list named here will log a warning but will not cause a refresh error.
    IgnoredDownloadErrors: []

    # When true, an empty list after download/parse will cause a hard error (useful for
    # detecting data problems early). Default: false (empty lists are tolerated).
    ErrorOnEmptyList: false

    # Include any senzing formatted OpenSanctions lists
    # OpenSanctions:
    #   ApiKey: "secret"
    #   Lists:
    #     - SourceList: opensanctions_peps
    #       Location: https://data.opensanctions.org/datasets/latest/us_congress/senzing.json

    # Include any senzing formatted lists in Watchman's corpus
    # Look for additional data sources in moov-io/awesome-fintech:
    # https://github.com/moov-io/awesome-fintech#compliance--sanctions
    # Senzing:
    #   - SourceList: "senzing-persons"
    #     Location: "file://pkg/sources/senzing/testdata/persons.jsonl"
    #   # A feed that needs authentication: Headers are sent with this list's
    #   # download only. Values expand environment variables; a header that
    #   # expands to nothing (unset variable) is not sent.
    #   - SourceList: "my-keyed-feed"
    #     Location: "https://feeds.example.com/entities.jsonl"
    #     Headers:
    #       Authorization: "Bearer ${MY_FEED_KEY}"
    # Use SENZING_CONCURRENT_DOWNLOADS env var (default 5) to limit parallel downloads of Senzing lists.
```

Watchman has no default downloaded list. Each downloaded list that loads comes from one of these places:

- `IncludedLists` in the config file.
- The `INCLUDED_LISTS` environment variable.
- Each list under `OpenSanctions.Lists` and `Senzing`.

Lists that you add with the [ingest API](/watchman/ingest/) load separately and do not need these settings.

The environment variable adds to the config file. It does not replace it. For example, if the file has `IncludedLists: [us_ofac]` and the environment has `INCLUDED_LISTS=us_non_sdn`, Watchman loads both lists. Watchman lowercases the names, trims spaces at the start and end, and removes duplicate names. Give each list under `Senzing` and `OpenSanctions.Lists` a `SourceList` name that no other list uses, including the built-in names such as `us_ofac`. If two custom lists have the same name, or a custom list has a built-in name, the list load fails with `loaded extra lists`. To load fewer lists, remove them from `IncludedLists` and from `INCLUDED_LISTS`. The lists under `OpenSanctions.Lists` and `Senzing` always load.

If none of these places has a list, Watchman loads no downloaded list and logs `no lists have been configured!`. Set at least one list, for example `INCLUDED_LISTS=us_ofac`.

`Location` and the `*_DOWNLOAD_TEMPLATE` / `*_DOWNLOAD_URL` environment variables are operator configuration, not API input. `file://` is supported for local Senzing files. Pointing templates at an internal HTTP cache (including `http://` on a private network) is expected. Watchman does not allowlist download hosts or jail `file://` paths. See [Network access](/watchman/network/).

### Search

```yaml
  Search:
    # Tune these settings based on your available resources (CPUs, etc).
    # Watchman will dynamically find an optimal goroutine count for faster responses.
    # Usually a multiple (i.e. 2x, 4x) of GOMAXPROCS is optimal.
    Goroutines:
      Default: 10
      Min: 1
      Max: 25

    # Max concurrent *large* searches admitted at once (admission control).
    # Candidate selection runs first; sets with <= 100 entities bypass the queue
    # so exact/crypto hits are not blocked behind full-partition scans.
    # 0 or omit = GOMAXPROCS. Override with SEARCH_MAX_IN_FLIGHT.
    # MaxInFlight: 8

    Embeddings:
      Enabled: false # See below for Cross-Script Embeddings
```

See [Performance](/watchman/performance/) for how admission control, per-search workers, and candidate indexes interact under load.

### Geocoding

Optional. Off by default. Fills `latitude` / `longitude` on **list** addresses at refresh. Similarity scoring does not use those coordinates; see [Geocoding](/watchman/geocoding/) for tradeoffs.

```yaml
  Geocoding:
    Enabled: false
    Provider:
      # Specify the provider name, which can be one of "opencage", "google", "nominatim", or "census"
      Name: ""
      ApiKey: ""  # Can also set GEOCODING_API_KEY
      BaseURL: "" # Useful for self-hosted Nominatim instances.
      Timeout: "10s"
      Benchmark: "" # census only. MAF/TIGER snapshot; default "Public_AR_Current".
    RateLimit:
      RequestsPerSecond: 1.5 # req/s
      Burst: 5
    Cache:
      L1MaxSize: 10000
      L1TTL: "24h"     # time-to-live for L1 cache entries.
      L2Enabled: false # Uses the database connection for a persistent cache.
```

#### libpostal

[libpostal](https://github.com/openvenues/libpostal) (with [Senzing’s data](https://github.com/Senzing/libpostal-data)) is how **default Docker images and Linux/macOS GitHub release binaries** parse addresses. It loads about 3GB of models. The **slim** image (`moov/watchman:slim`) omits libpostal. Windows GitHub `.exe` files and `go run` without `-tags libpostal` use `usaddress` instead. `make dist` builds with libpostal by default (`DIST_GOTAGS=` to skip).

Settings live under `Watchman.PostalPool` in the config file (or matching environment variables). `Enabled: false` is in-process libpostal in the default Docker image. Set `Enabled: true` to run extra libpostal worker processes for concurrency:

```yaml
  PostalPool:
    Enabled: false
    # Extra libpostal worker processes. Most deployments keep this false
    # (in-process parse in the Docker image).
    Instances: 0
    StartingPort: 10000
    StartupTimeout: "60s"
    RequestTimeout: "10s"
    BinaryPath: "" # POSTAL_SERVER_BIN_PATH is set in the Dockerfile
    CGOSelfInstances: 1
```

#### Deepparse

Deepparse is an optional HTTP client for [GRAAL-Research/deepparse](https://github.com/GRAAL-Research/deepparse), a neural-network address parser that runs outside Watchman. Default parsers (usaddress / libpostal) are unchanged until this is enabled.

Start the published image from this repository without pulling it into the default test stack:

```
make setup-deepparse
```

That runs `ghcr.io/graal-research/deepparse:1.0.0` on port `8000` (`docker compose --profile deepparse`). First start downloads BPEmb models and can take several minutes. The sidecar skips FastText and Model2Vec; Watchman's default model is `bpemb-attention`.

```yaml
  Deepparse:
    Enabled: false
    BaseURL: "http://localhost:8000"  # or DEEPPARSE_URL
    Model: "bpemb-attention"          # bpemb, bpemb-attention; sidecar skips FastText and Model2Vec
    Timeout: "10s"
```

If Deepparse is enabled, Watchman uses it instead of libpostal or usaddress.

The slim image (`moov/watchman:slim`) omits libpostal models and ships this overlay at `/configs/config.slim.yml`. Uncomment the Deepparse block and point `DEEPPARSE_URL` at a sidecar to use a remote parser. See [Docker](/watchman/usage-docker/#slim-image).

### MCP

> **Experimental Feature**: The MCP server is experimental and may change in future releases.

Enable the Model Context Protocol server endpoints at `/mcp` for AI agent integration:

```yaml
  MCP:
    Enabled: true
```

When enabled, Watchman will serve MCP endpoints at `/mcp` (streamable HTTP) in addition to the standard HTTP API. (The MCP server is HTTP-based; no stdio mode is used.)

### Ingest

`POST /v2/ingest/{fileType}` reads the request body into a configured file schema and loads every parsed row into the search index. A checksum of each ingested source is stored so search does not scan the table on every query. The body is capped to limit memory use:

```yaml
  Ingest:
    MaxBodyBytes: 33554432 # 32MiB; oversized uploads return HTTP 413
```

`INGEST_MAX_BODY_BYTES` overrides the YAML value when it is a positive integer. See [File Dataset Ingestion](/watchman/ingest/) and [Network access](/watchman/network/).

### Included Lists

Watchman integrates the following lists to help you maintain global compliance.

| List ID           | Name                                        | Source                                                                                                                                   |
|-------------------|---------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------|
| `eu_csl`          | EU Consolidated list of financial sanctions | [URL](https://data.europa.eu/data/datasets/consolidated-list-of-persons-groups-and-entities-subject-to-eu-financial-sanctions?locale=en) |
| `opensanctions_*` | OpenSanctions Datasets                      | [URL](https://www.opensanctions.org/datasets/)                                                                                           |
| `uk_csl`          | UK Sanctions List                           | [URL](https://www.gov.uk/government/publications/the-uk-sanctions-list)                                                                  |
| `un_csl`          | United Nations Consolidated Sanctions List  | [URL](https://main.un.org/securitycouncil/en/content/un-sc-consolidated-list)                                                                                      |
| `us_csl`          | Consolidated Screening List (CSL)           | [URL](https://www.trade.gov/consolidated-screening-list)                                                                                 |
| `us_fincen_311`   | US FinCEN 311 Actions                       | [URL](https://www.fincen.gov/resources/statutes-and-regulations/special-measures/)                                                       |
| `us_non_sdn`      | US Office of Foreign Assets Control (OFAC)  | [URL](https://ofac.treasury.gov/sanctions-list-service)                                                                                  |
| `us_ofac`         | US Office of Foreign Assets Control (OFAC)  | [URL](https://ofac.treasury.gov/sanctions-list-service)                                                                                  |

The US CSL Nonproliferation Sanctions source code is `ACN` (Bureau of Arms Control and Nonproliferation). Files published before that rename used `ISN`. Watchman maps both labels as Nonproliferation Sanctions and keeps the original `source` string on `sourceData`.

### Additional data sources

Look for more lists in [moov-io/awesome-fintech](https://github.com/moov-io/awesome-fintech#compliance--sanctions). Custom Senzing JSON/JSONL files load with `Download.Senzing`.

Community feeds:

- [US Restricted Parties](https://github.com/Mattbusel/us-restricted-parties) (Matt Busel). DoD 1260H, UFLPA, FCC Covered List, and Section 889. Daily Senzing JSON Lines, CC BY 4.0.
   - [Companies that SDN, Entity List and MEU List parties own or control](https://github.com/Mattbusel/us-restricted-parties/blob/main/docs/affiliates.md), derived daily from GLEIF ownership links with the OFAC 50 Percent Rule and the BIS Affiliates Rule.
   - Each record has a verdict and proof path and is evidence for review, not a determination.
      - `affiliates.covered.senzing.jsonl` (owned 50 percent or more, or possibly so)
      - `affiliates.review.senzing.jsonl` (control without a 50 percent share, which the rules do not reach)
   - Optional paid build of the same files (same names and format) at `https://feed.tensorust.com/v1/latest/<file>`, which adds identifiers and rows for companies under listed parties. It needs a key: set `Headers: {Authorization: "Bearer ${US_RESTRICTED_PARTIES_KEY}"}` on those lists. Without a key, use the free release URLs above.

### Environment Variables

| Environmental Variable         | Description                                                                                                                          | Default                                     |
|--------------------------------|--------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------|
| `INCLUDED_LISTS`               | Comma separated list of lists to include. Adds to `IncludedLists` in the config file.                                                | Empty                                       |
| `IGNORED_DOWNLOAD_ERRORS`      | Comma separated list of source-list names for which download/parse errors are suppressed.                                            | Empty                                       |
| `SENZING_CONCURRENT_DOWNLOADS` | Maximum concurrent downloads for Senzing-formatted lists (OpenSanctions, custom). 0 or less = unlimited.                             | `5`                                         |
| `DATA_REFRESH_INTERVAL`        | Interval for data redownload and reparse. `off` disables this refreshing.                                                            | 12h                                         |
| `INITIAL_DATA_DIRECTORY`       | Directory filepath with initial files to use instead of downloading. Periodic downloads will replace the initial files.              | Empty                                       |
| `ERROR_ON_EMPTY_LIST`          | If true, an empty list after a successful download and parse fails startup or refresh.                                               | false                                       |
| `HTTPS_CERT_FILE`              | Filepath containing a certificate (or intermediate chain) to be served by the HTTP server. Requires all traffic be over secure HTTP. | Empty                                       |
| `HTTPS_KEY_FILE`               | Filepath of a private key matching the leaf certificate from `HTTPS_CERT_FILE`.                                                      | Empty                                       |
| `LOG_FORMAT`                   | Format for logging lines to be written as.                                                                                           | Options: `json`, `plain` - Default: `plain` |
| `INGEST_MAX_BODY_BYTES`        | Maximum `POST /v2/ingest/{fileType}` request body size in bytes. Oversized uploads return HTTP 413.                                  | `33554432` (32MiB)                          |

A failed download of a requested list file fails that list's load even when `ERROR_ON_EMPTY_LIST` is false, unless the list is in `IGNORED_DOWNLOAD_ERRORS`. After a successful startup the previous list data stays loaded.

### TF-IDF Configuration

[TF-IDF](https://en.wikipedia.org/wiki/Tf%E2%80%93idf) (Term Frequency–Inverse Document Frequency) is a technique used to measure the importance of a word in a corpus. Less frequent words are more important.

By default Watchman does not employ TF-IDF, but it can be enabled and configured with the following environmental variables.
When enabled, term weights for indexed entities are computed once at list refresh and attached to each entity; query weights are computed once per search.

| Environmental Variable | Description                                                                                                    | Default |
|------------------------|----------------------------------------------------------------------------------------------------------------|---------|
| `TFIDF_ENABLED`        | Enabled controls whether TF-IDF weighting is applied to name matching.                                         | `false` |
| `TFIDF_SMOOTHING`      | SmoothingFactor (k) in the IDF formula: `log((N+k)/(df+k))`. Prevents division by zero and smooths IDF values. | 1.0     |
| `TFIDF_MIN_IDF`        | MinIDF is the floor for IDF values. Prevents very common terms from having zero or negative weight.            | 0.1     |
| `TFIDF_MAX_IDF`        | MaxIDF is the ceiling for IDF values. Prevents single-occurrence terms from dominating the score.              | 10.0    |

### Cross-Script Embeddings Configuration

Watchman can use neural network embeddings to match names across different writing systems (Arabic, Cyrillic, Chinese, etc.). This feature requires configuring an embeddings API provider (Ollama, OpenAI, OpenRouter, etc.).

See [Cross-Script Name Matching](cross-script-matching.md) for detailed setup instructions.

| Environmental Variable            | Description                                                       | Default |
|-----------------------------------|-------------------------------------------------------------------|---------|
| `EMBEDDINGS_ENABLED`              | Enable embedding-based cross-script search.                       | `false` |
| `EMBEDDINGS_BASE_URL`             | API endpoint URL for embeddings provider (required when enabled). | Empty   |
| `EMBEDDINGS_API_KEY`              | API key for authentication (optional for Ollama).                 | Empty   |
| `EMBEDDINGS_MODEL`                | Model name to use for embeddings (required when enabled).         | Empty   |
| `EMBEDDINGS_DIMENSION`            | Embedding vector dimension (required, must match model).          | `0`     |
| `EMBEDDINGS_CACHE_SIZE`           | Number of embedding vectors to cache in memory.                   | `10000` |
| `EMBEDDINGS_CROSS_SCRIPT_ONLY`    | Only use embeddings for non-Latin queries (recommended).          | `true`  |
| `EMBEDDINGS_SIMILARITY_THRESHOLD` | Minimum similarity score (0.0-1.0) for results.                   | `0.7`   |
| `EMBEDDINGS_BATCH_SIZE`           | Batch size for encoding multiple texts.                           | `32`    |
| `EMBEDDINGS_INDEX_BUILD_TIMEOUT`  | Maximum time allowed for building the embedding index.            | `10m`   |

YAML configuration (example with OpenAI):

```yaml
  Search:
    Embeddings:
      Enabled: true
      Provider:
        Name: "openai"
        BaseURL: "https://api.openai.com/v1"
        APIKey: "${OPENAI_API_KEY}"
        Model: "text-embedding-3-small" # Required - no default
        Dimension: 1536                 # Required - must work with model
        NormalizeVectors: false         # OpenAI vectors are already normalized
        Timeout: "30s"
        RateLimit:
          RequestsPerSecond: 50
          Burst: 25
        Retry:
          MaxRetries: 3
          InitialBackoff: "1s"
          MaxBackoff: "30s"
        # Headers: { "HTTP-Referer": "https://example.com" }  # e.g. for OpenRouter
      Cache:
        Type: "memory" # or sql (persistent via DB, ignores Size)
        Size: 10000
      CrossScriptOnly: true
      SimilarityThreshold: 0.7
      BatchSize: 32
      IndexBuildTimeout: "10m"
```

### Similarity Configuration

| Environmental Variable             | Description                                                                                                   | Default |
|------------------------------------|---------------------------------------------------------------------------------------------------------------|---------|
| `SEARCH_MAX_IN_FLIGHT`             | Maximum number of concurrent *large* searches admitted at once (candidate set &gt; 100). Smaller sets bypass the queue. Extra large searches wait. `0` / empty uses `GOMAXPROCS`. | `GOMAXPROCS` |
| `SEARCH_GOROUTINE_COUNT`           | Set a fixed number of goroutines used for each search. Default is to dynamically optimize for faster results. | Empty   |
| `KEEP_STOPWORDS`                   | Boolean to keep stopwords in names.                                                                           | `false` |
| `JARO_WINKLER_BOOST_THRESHOLD`     | Jaro-Winkler boost threshold.                                                                                 | 0.7     |
| `JARO_WINKLER_PREFIX_SIZE`         | Jaro-Winkler prefix size.                                                                                     | 4       |
| `LENGTH_DIFFERENCE_CUTOFF_FACTOR`  | Minimum ratio for the length of two matching tokens, before they score is penalised.                          | 0.9     |
| `LENGTH_DIFFERENCE_PENALTY_WEIGHT` | Weight of penalty applied to scores when two matching tokens have different lengths.                          | 0.3     |
| `DIFFERENT_LETTER_PENALTY_WEIGHT`  | Weight of penalty applied to scores when two matching tokens begin with different phonetic classes (see firstCharacterSoundexMatch). | 0.9     |
| `UNMATCHED_INDEX_TOKEN_WEIGHT`     | Weight of penalty applied to scores when part of the indexed name isn't matched.                              | 0.15    |
| `ADJACENT_SIMILARITY_POSITIONS`    | How many nearby words to search for highest max similarly score.                                              | 3       |
| `EXACT_MATCH_FAVORITISM`           | Extra weighting assigned to exact matches.                                                                    | 0.0     |
| `FINAL_SCORE_LOW_COVERAGE_MULTIPLIER`        | Multiplier applied when a query compares against too little of the indexed entity's available data.              | 0.95    |
| `FINAL_SCORE_MIN_REQUIRED_FIELDS_MULTIPLIER` | Multiplier applied when a search compares fewer than two required fields, such as a name-only query. An exact contact match (email, phone, fax, website, or domain) counts as one required field when a name is also compared, so name+phone is not a thin query. Contact without a name does not fill the slot. Every compared contact type must match. | 0.90    |
| `FINAL_SCORE_NAME_ONLY_MULTIPLIER`           | Multiplier applied to name-only matches when no IDs or addresses are present in the query.                    | 0.95    |
| `ID_CONFLICT_PENALTY_MULTIPLIER`             | Multiplier applied when both records populate the same ID type (and country, if both set) with different values. `1` disables. | 0.70    |
| `NAME_NUMERAL_CONFLICT_PENALTY_MULTIPLIER`   | Multiplier applied when both prepared names contain a numeral (digit, roman I–XII, or spelled one–twenty) and they disagree. A missing numeral on one side is not a conflict. `1` disables. | 0.70    |
| `DISABLE_PHONETIC_FILTERING`       | Force comparing search tokens against every index token (skip first-letter phonetic filter inside Jaro-Winkler). Loaded at process start. | `false` |
| `USE_SOUNDEX_MATCHING`             | Enable full Soundex phonetic code matching to optionally boost Jaro-Winkler scores for phonetically similar names (e.g. "Smith" vs "Smythe"). Loaded at process start. Per-request `?algorithm=soundex` (or MCP `algorithm`) overrides this for a single search. | `false` |
| `SOUNDEX_BOOST_WEIGHT`             | When Soundex matching is enabled, the boost factor applied to pairs whose Soundex codes match (score *= 1+weight, capped at 1.0). Example: `0.12` for a 12% boost. Per-request `algorithm=soundex` uses `0.12` when this is unset. | `0.0`   |

> **Note:** `DISABLE_PHONETIC_FILTERING`, `USE_SOUNDEX_MATCHING`, and `SOUNDEX_BOOST_WEIGHT` are read once at process startup for hot-path performance. Restart Watchman after changing them. Search requests may still override the string-matching algorithm with `?algorithm=` (see [Search](/watchman/search/) and [Algorithm comparison](/watchman/algorithm-comparison/)) without a restart.

#### Source List Configuration

| Environmental Variable | Description                                            | Default |
|------------------------|--------------------------------------------------------|---------|
| `DOWNLOAD_TIMEOUT`     | Duration of time allowed for a list to fully download. | `60s`   |

##### United States

| Environmental Variable   | Description                                                         | Default                                                                         |
|--------------------------|---------------------------------------------------------------------|---------------------------------------------------------------------------------|
| `OFAC_DOWNLOAD_TEMPLATE` | HTTP address for downloading raw OFAC files.                        | `https://sanctionslistservice.ofac.treas.gov/api/PublicationPreview/exports/%s` |
| `US_CSL_DOWNLOAD_URL`    | Use an alternate URL for downloading US Consolidated Screening List | Subresource of `data.trade.gov`                                                 |
| `US_CSL_DOWNLOAD_TEMPLATE` | Same as `US_CSL_DOWNLOAD_URL`                                     |                                                                                 |
| `US_NON_SDN_DOWNLOAD_TEMPLATE` | Use an alternate URL for downloading US OFAC Non-SDN list     | Subresource of OFAC publication endpoint                                        |
| `FINCEN_311_DOWNLOAD_URL` | Use an alternate URL for the FinCEN 311 Special Measures page    | `https://www.fincen.gov/resources/statutes-and-regulations/special-measures/` |

##### European Union

| Environmental Variable | Description                                                         | Default                               |
|------------------------|---------------------------------------------------------------------|---------------------------------------|
| `EU_CSL_TOKEN`         | Token used to download the EU Consolidated Screening List           | `<valid-token>`                       |
| `EU_CSL_DOWNLOAD_URL`  | Use an alternate URL for downloading EU Consolidated Screening List | Subresource of `webgate.ec.europa.eu` |

##### United Kingdom

| Environmental Variable   | Description                                                         | Default                     |
|--------------------------|---------------------------------------------------------------------|-----------------------------|
| `UK_SANCTIONS_LIST_URL`  | Use an alternate URL for downloading UK Sanctions List              | Subresource of `sanctionslist.fcdo.gov.uk` |

##### United Nations

| Environmental Variable       | Description                                                      | Default |
|------------------------------|------------------------------------------------------------------|---------|
| `UN_CONSOLIDATED_LIST_URL`   | Use an alternate URL for downloading UN Consolidated Sanctions List | Public UN XML resource |

##### Open Sanctions

| Environmental Variable  | Description                                                                                           | Default |
|-------------------------|-------------------------------------------------------------------------------------------------------|---------|
| `OPENSANCTIONS_API_KEY` | API key for OpenSanctions authenticated access. Suggested when an `opensanctions_*` list is included. | Empty   |

##### Senzing

| Environmental Variable         | Description                                                                                                                                        | Default |
|--------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------|---------|
| `SENZING_CONCURRENT_DOWNLOADS` | Maximum concurrent Senzing list downloads. Used when loading multiple `opensanctions_*` lists or custom entries under `Download.Senzing`. A value of 0 or less means unlimited concurrency. | `5`     |

#### Download reliability

Sanctions list downloads/endpoints (OFAC, trade.gov, EU, UK, UN, etc.) are occasionally slow, return errors, or are unreachable for extended periods. A failed download on startup or during a
refresh will prevent Watchman from serving requests (initial download failures cause a fatal exit).

For production deployments, consider running [moov-io/watchman-cache](https://github.com/moov-io/watchman-cache) as a reverse proxy in front of Watchman. It is an optional companion project that provides:

- Internal handling of 302 redirects (particularly relevant for OFAC and Non-SDN files that redirect to short-lived S3 pre-signed URLs)
- Hardened settings (large buffers, long timeouts, retries, SNI fixes, `ipv6=off`) tuned for large files such as `consolidated.csv`
- Long cache lifetimes (48h on major lists) plus aggressive stale serving (`proxy_cache_use_stale`), allowing Watchman to continue operating even when the origin is down for multiple days
- Persistent cache storage using a named Docker volume across container restarts
- An intentional allowlist — only the exact filenames Watchman requests are permitted (it is not an open proxy)

No changes are required inside Watchman. Simply override the download template environment variables to point at the cache
(including `http://` on a private network; that is expected, not a misconfiguration):

```
OFAC_DOWNLOAD_TEMPLATE=http://watchman-cache:8080/api/PublicationPreview/exports/%s
US_CSL_DOWNLOAD_TEMPLATE=http://watchman-cache:8080/downloadable_consolidated_screening_list/v1/%s
US_NON_SDN_DOWNLOAD_TEMPLATE=http://watchman-cache:8080/api/PublicationPreview/exports/%s
EU_CSL_DOWNLOAD_URL=http://watchman-cache:8080/fsd/fsf/public/files/csvFullSanctionsList_1_1/content
```

The cache adds the public EU token when it fetches the EU file from the origin. The direct default URL is `https://webgate.ec.europa.eu/fsd/fsf/public/files/csvFullSanctionsList_1_1/content?token=dG9rZW4tMjAxNw`. The EU site uses this token for all users.

A working `docker-compose.yml` example and Go integration test are provided in the [watchman-cache repository](https://github.com/moov-io/watchman-cache).

This approach is complementary to the `INITIAL_DATA_DIRECTORY` feature (see [Caching Data Files](/watchman/cache-data-files/)).

## Data persistence

Watchman **does not store search queries**. There is no screening log inside the process. Your application must retain who was screened, when, against which list hashes (`GET /v2/listinfo`), at which `minMatch`, and what was returned. Restarting Watchman does not replay past searches.

Downloaded government lists live **in memory** for search. On restart Watchman loads them again from the origin, from `INITIAL_DATA_DIRECTORY`, or from [watchman-cache](/watchman/cache-data-files/). No in-memory encryption is performed.

Uncomment the `Database` block above to store **ingested files**, the geocoding L2 cache, the embeddings SQL cache, and **list history** (per-refresh deltas keyed by list hash). History endpoints are documented in [List history](/watchman/list-history/). Without a database those endpoints return HTTP 501, ingest exists only in that process, and it is gone when the process exits. See [File Dataset Ingestion](/watchman/ingest/).

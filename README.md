[![Moov Banner Logo](https://user-images.githubusercontent.com/20115216/104214617-885b3c80-53ec-11eb-8ce0-9fc745fb5bfc.png)](https://github.com/moov-io)

<p align="center">
  <a href="https://moov-io.github.io/watchman/">Project Documentation</a>
  ·
  <a href="https://moov-io.github.io/watchman/using-watchman/">Using Watchman</a>
  ·
  <a href="https://moov-io.github.io/watchman/api/#overview">API Endpoints</a>
  ·
  <a href="https://slack.moov.io/">Community</a>
  ·
  <a href="https://moov.io/blog/">Blog</a>
  <br>
  <br>
</p>

[![GoDoc](https://pkg.go.dev/badge/github.com/moov-io/watchman?utm_source=godoc)](https://pkg.go.dev/github.com/moov-io/watchman/pkg/search#Client)
[![Build Status](https://github.com/moov-io/watchman/workflows/Go/badge.svg)](https://github.com/moov-io/watchman/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/moov-io/watchman)](https://goreportcard.com/report/github.com/moov-io/watchman)
[![Apache 2 License](https://img.shields.io/badge/license-Apache2-blue.svg)](https://raw.githubusercontent.com/moov-io/watchman/master/LICENSE)
[![Slack Channel](https://img.shields.io/badge/slack-moov--io-e01563.svg?logo=slack)](https://slack.moov.io/)
[![Docker Pulls](https://img.shields.io/docker/pulls/moov/watchman)](https://hub.docker.com/r/moov/watchman)

# moov-io/watchman

Moov's mission is to give developers an easy way to create and integrate bank processing into their own software products. Our open source projects are each focused on solving a single responsibility in financial services and designed around performance, scalability, and ease of use.

## What is Watchman?

Moov Watchman is an open-source **sanctions screening engine**. One Docker command downloads OFAC (and EU, UK, UN, and related lists), indexes them in memory, and scores each customer or counterparty with an inspectable multi-field matcher. You get a ranked hit and a score from 0 to 1 — Apache 2.0, in your network, with a scorer you can read.

HTTP API, [Go client](https://pkg.go.dev/github.com/moov-io/watchman/pkg/search#Client), browser UI, experimental [MCP](https://moov-io.github.io/watchman/mcp/).

How to run it: [Using Watchman](https://moov-io.github.io/watchman/using-watchman/). For BSA/AML and sanctions officers: [For compliance and risk](https://moov-io.github.io/watchman/methodology/for-compliance/).

On 472,477 labeled people, companies, and vessels ([OpenSanctions Pairs](https://moov-io.github.io/watchman/opensanctions-pairs/)), Jaro–Winkler at `minMatch=0.80` had precision **0.99**. Cross-script embeddings raised recall from 0.69 to 0.82, with precision 0.95. That is a production-shaped queue: almost every alert is real.

## Key Features

- **Lists you can name** — OFAC SDN and Non-SDN, US CSL, FinCEN 311, EU, UK, UN, OpenSanctions Senzing files, plus CSV ingest
- **Structured search** — `type` (person, business, organization, vessel, aircraft), name, aliases, government IDs, dates, addresses, crypto, contact
- **How IDs work** — a matching passport, IMO number, SWIFT/BIC, or crypto address (with country) scores 1.0; a matching tax number or email raises the score; two national IDs that disagree lower the score
- **You set the cutoff** — `minMatch` is policy (0.80 screening, ~0.59 high recall)
- **Explainable hits** — `debug=true` returns a typed name comparison, token pairs, and per-step score deltas
- **Fast candidate search** — source/type partitions, name-token and ID indexes, parallel scoring ([Performance](https://moov-io.github.io/watchman/performance/), [Indexing](https://moov-io.github.io/watchman/indexing/))
- **Optional** — TF-IDF, cross-script embeddings, geocoding, deepparse, Senzing request/response format, MCP. Default Docker images and Linux/macOS GitHub releases parse addresses with libpostal; `moov/watchman:slim` omits those models and uses usaddress (a remote deepparse sidecar is optional); Windows `.exe` and `go run` use usaddress; any build can enable deepparse.

## Included Lists

Watchman integrates the following lists to help you maintain global compliance. Use the env variable `INCLUDED_LISTS` or [config file](https://moov-io.github.io/watchman/config/#download) to customize which lists are loaded.

| Source            | List                                                                                                                                                                                    |
|-------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **OpenSanctions** | [Any Senzing formatted list from OpenSanctions](https://www.opensanctions.org/datasets/)                                                                                                |
| European Union    | [Consolidated Sanctions List](https://data.europa.eu/data/datasets/consolidated-list-of-persons-groups-and-entities-subject-to-eu-financial-sanctions?locale=en)                        |
| US Government     | [Consolidated Screening List (CSL)](https://www.trade.gov/consolidated-screening-list), [FinCEN 311](https://home.treasury.gov/policy-issues/terrorism-and-illicit-finance/311-actions) |
| US Treasury       | [Office of Foreign Assets Control (OFAC)](https://ofac.treasury.gov/sanctions-list-service) and Non-SDN list                                                                            |
| United Kingdom    | [UK sanctions list](https://www.gov.uk/government/publications/the-uk-sanctions-list)                                                                                                    |
| United Nations    | [Consolidated Sanctions List](https://main.un.org/securitycouncil/en/content/un-sc-consolidated-list)                                                                                   |

Look for additional data sources in [moov-io/awesome-fintech](https://github.com/moov-io/awesome-fintech#compliance--sanctions).

When loading multiple OpenSanctions or custom Senzing-formatted lists, set the `SENZING_CONCURRENT_DOWNLOADS` environment variable to control parallelism during downloads (defaults to 5 concurrent).

## Project status

Moov Watchman is actively used in multiple production environments. Please star the project if you are interested in its progress. If you have layers above Watchman to simplify tasks, perform business operations, or found bugs we would appreciate an issue or pull request. Thanks!

## Try it

```
docker run -p 8084:8084 -e INCLUDED_LISTS=us_ofac moov/watchman
```

In another terminal, wait until OFAC is indexed (the first download can take a minute):

```
until curl -sf http://localhost:8084/v2/listinfo | jq -e '.lists.us_ofac > 0' >/dev/null; do sleep 2; done
```

Screen a designated person at a **production cutoff**. This is OFAC SDN 48603. The Russian passport is an identity key, so the score is **1.0**:

```
curl -s "http://localhost:8084/v2/search?type=person&name=Dmitry+Khoroshev&gov_passport=RU:2018278055&minMatch=0.80&limit=1" \
  | jq '{name: .entities[0].name, match: .entities[0].match, sourceID: .entities[0].sourceID}'
# {"name":"Dmitry Yuryevich KHOROSHEV","match":1,"sourceID":"48603"}
```

Browser UI: [http://localhost:8084](http://localhost:8084). Always send `type`. `minMatch=0.80` is the usual screening line (precision ~0.99 on a public labeled set).

The same name without an ID scores **0.767** and returns nothing at that cutoff. Add date of birth and it clears 0.80. Watchman is built so the fields CDD already collects change the score:

```
# Name only — below the screening line
curl -s "http://localhost:8084/v2/search?type=person&name=Dmitry+Khoroshev&minMatch=0.80&limit=1" | jq .entities
# null

# Name + date of birth
curl -s "http://localhost:8084/v2/search?type=person&name=Dmitry+Khoroshev&birthDate=1993-04-17&minMatch=0.80&limit=1" \
  | jq '{name: .entities[0].name, match: (.entities[0].match*1000|round/1000)}'
# {"name":"Dmitry Yuryevich KHOROSHEV","match":0.867}
```

Add `debug=true` to see which fields produced the score. Full recipe: [Using Watchman](https://moov-io.github.io/watchman/using-watchman/). Search API: [Search](https://moov-io.github.io/watchman/search/).

### Docker

Images: [`moov/watchman`](https://hub.docker.com/r/moov/watchman/) on Docker Hub (libpostal, about 3GB of models), [`moov/watchman:slim`](https://hub.docker.com/r/moov/watchman/) without those models (usaddress by default; optional remote deepparse), [`quay.io/moov/watchman`](https://quay.io/repository/moov/watchman?tab=tags) for OpenShift. `moov/watchman:v2-static` ships frozen 2019 files for fast local tests (not the live SDN). The WASM UI is at `/` on `:8084`.

That `docker run` publishes only the business API (`:8084`). Do not expose Watchman on the public internet. See [Network access](#network-access). Each result in `entities` is the list record with a `match` field (0 to 1) on the same object.

### Running from source or a release binary

Linux and macOS GitHub release binaries are built with [libpostal](https://github.com/openvenues/libpostal) and need `libpostal.so.1` (or `libpostal.dylib`) plus its address-parsing models (about 3GB) at runtime. Without them the binary fails at startup (`libpostal.so.1: cannot open shared object file`). To run a Linux release binary, install libpostal and its models, then start the binary. These steps use Debian or Ubuntu package names. They install libpostal in `/usr/local`.

```
sudo apt-get install -y build-essential autoconf automake libtool pkg-config git curl
git clone https://github.com/openvenues/libpostal.git
cd libpostal
./bootstrap.sh
./configure --disable-data-download
make -j"$(nproc)"
sudo make install
sudo ldconfig
cd ..
```

Then download the models. This is the same Senzing data that the Docker image uses. The download is about 1.4GB, and the models use about 3GB of disk space.

```
mkdir -p /tmp/libpostal-data && cd /tmp/libpostal-data
curl -fsSLO https://public-read-libpostal-data.s3.amazonaws.com/v1.2.0/parser.tar.gz && \
  curl -fsSLO https://public-read-libpostal-data.s3.amazonaws.com/v1.1.0/libpostal_data.tar.gz && \
  curl -fsSLO https://public-read-libpostal-data.s3.amazonaws.com/v1.1.0/language_classifier.tar.gz && \
  sudo mkdir -p /usr/local/share/libpostal && \
  for f in *.tar.gz; do sudo tar -xzf "$f" -C /usr/local/share/libpostal || break; done
cd -
```

Start Watchman from the directory that has the binary:

```
chmod +x ./watchman-linux-amd64
INCLUDED_LISTS=us_ofac ./watchman-linux-amd64
```

On an ARM machine, use `watchman-linux-arm64`.

If you install libpostal in another directory, set `LD_LIBRARY_PATH` to its `lib` directory and `LIBPOSTAL_DATA_DIR` to the models directory. On macOS, run `make install` from a clone of this repository, or use Docker. `make install` downloads the libpostal models from the libpostal project, not the Senzing models, so address scores can differ from Docker.

If you do not want to install libpostal, run from source. `go run` and `go build` (without `-tags libpostal`) use [usaddress](https://github.com/moov-io/watchman/tree/master/pkg/usaddress) instead:

```
git clone https://github.com/moov-io/watchman.git
cd watchman
INCLUDED_LISTS=us_ofac go run ./cmd/server
```

Scores can differ from Docker and from the Linux/macOS release binaries because the address parser is different. Windows `.exe` releases already use usaddress.

### Network access

Watchman is not designed to be served directly on the internet. Run it on a private network or behind a reverse proxy / API gateway. Authentication, ACLs, and rate limiting belong at the edge of the deployment, not inside Watchman.

The HTTP API (`BindAddress`, `:8084`) is unauthenticated by design (search, ingest, export, refresh, web UI, MCP). The admin server (`AdminAddress`, `:9094`) is a **separate port** so you can firewall it, bind it to an internal interface, or block it entirely. Prometheus `/metrics` and `/version` live on the admin port on purpose and are unauthenticated. `/debug/pprof` is on that port by default; disable it with `Servers.Pprof.Enabled: false` or require a token with `Servers.Pprof.Secret`.

Download URLs (`file://` locations, `*_DOWNLOAD_TEMPLATE`, `*_DOWNLOAD_URL`) are operator configuration, not API input. Watchman does not allowlist hosts or jail `file://` paths.

See [Network access](https://moov-io.github.io/watchman/network/), [issue #875](https://github.com/moov-io/watchman/issues/875), and [issue #876](https://github.com/moov-io/watchman/issues/876).

### Data persistence

By design, Watchman **does not persist** search queries. Your application must retain screening logs (who was screened, when, against which list hashes, at which cutoff). Watchman can store ingested files (the individual records) in
a MySQL or PostgreSQL database for concurrent access. External lists that are downloaded on startup (and refreshed periodically) are kept in memory for search. With that same database Watchman also stores a history of each list refresh (list hash, per-entity hashes, and diffs) so callers can re-screen only when a list actually changed. See [List history](https://moov-io.github.io/watchman/list-history/). No encryption of data in-memory
is performed.

### Download reliability

External sanctions lists are fetched over the network on startup and during periodic refreshes (default every 12h). Government endpoints can be flaky or unavailable, causing startup failures
or refresh errors. For production use, see [Caching Data Files](https://moov-io.github.io/watchman/cache-data-files/) for local pre-loaded files and the companion project
[moov-io/watchman-cache](https://github.com/moov-io/watchman-cache), which provides a nginx reverse proxy + long-lived cache designed to sit in front of Watchman.
It works with the existing `*_DOWNLOAD_TEMPLATE` / `*_DOWNLOAD_URL` environment variables with no changes required to Watchman.

## Configuration

Watchman recommends [file-based configuration](https://moov-io.github.io/watchman/config/) but supports environmental variable options.

### FAQ

#### Reporting hits to OFAC

OFAC requires [reporting of positive hits](https://ofac.treasury.gov/ofac-reporting-system) and has a [voluntary self-disclosure](https://disclosure.ofac.treas.gov/) portal. Work with your Financial Institution for complete details.

#### Useful resources

- [OFAC Sanctions Search Page](https://sanctionssearch.ofac.treas.gov/)
- [Subscribe for OFAC email updates](https://service.govdelivery.com/accounts/USTREAS/subscriber/new)
- [When should I call the OFAC Hotline?](https://home.treasury.gov/policy-issues/financial-sanctions/contact-ofac/when-should-i-call-the-ofac-hotline#:~:text=If%20it's%20hitting%20against%20OFAC's,the%20match%20is%20hitting%20against.)
- [BIS Denied Persons List with Denied US Export Privileges (DPL)](https://www.bis.gov/licensing/end-user-guidance/denied-persons-list-dpl)
- [BIS Entity List](https://www.bis.doc.gov/index.php/policy-guidance/lists-of-parties-of-concern/entity-list)
- [Sectoral Sanctions Identifications (SSI)](https://home.treasury.gov/policy-issues/financial-sanctions/consolidated-sanctions-list/sectoral-sanctions-identifications-ssi-list)
- [US Sanctions Search FAQ](https://home.treasury.gov/policy-issues/financial-sanctions/faqs#basic)

## Getting help

 channel | info
 ------- | -------
[Project Documentation](https://moov-io.github.io/watchman/) | Our project documentation available online.
Twitter [@moov](https://twitter.com/moov)	| You can follow Moov.io's Twitter feed to get updates on our project(s). You can also tweet us questions or just share blogs or stories.
[GitHub Issue](https://github.com/moov-io/watchman/issues) | If you are able to reproduce a problem please open a GitHub Issue under the specific project that caused the error.
[moov-io slack](https://slack.moov.io/) | Join our slack channel (`#watchman`) to have an interactive discussion about the development of the project.

If you find a security issue please contact us at [`security@moov.io`](mailto:security@moov.io).

## Supported and tested platforms

- 64-bit Linux (Ubuntu, Debian), macOS, and Windows

## Contributing

Yes please! Checkout our [issues for first time contributors](https://github.com/moov-io/watchman/contribute) for something to help out with.

Building Watchman's source code follows standard Go commands. You can use `make build` to compile the code and `make check` to run linters and tests.

Run `make install` to setup [gopostal](https://github.com/moov-io/gopostal) / [libpostal](https://github.com/openvenues/libpostal) for Watchman.

Run `make setup-deepparse` to start an optional [deepparse](https://github.com/GRAAL-Research/deepparse) HTTP sidecar (`ghcr.io/graal-research/deepparse:1.0.0`) as an alternative address parser. It is disabled by default. `make setup-slim` builds the slim image (no libpostal) and runs it with usaddress.

## Related projects

As part of Moov's initiative to offer open source fintech infrastructure, we have a large collection of active projects you may find useful:

- [moov-io/watchman-cache](https://github.com/moov-io/watchman-cache) is an nginx cache in front of OFAC and other list downloads so Watchman keeps serving when government sites are down.

- [Moov Fed](https://github.com/moov-io/fed) implements utility services for searching the United States Federal Reserve System such as ABA routing numbers, financial institution name lookup, and FedACH and Fedwire routing information.

- [Moov Image Cash Letter](https://github.com/moov-io/imagecashletter) implements Image Cash Letter (ICL) files used for Check21, X.9 or check truncation files for exchange and remote deposit in the U.S.

- [Moov Wire](https://github.com/moov-io/wire) implements an interface to write files for the Fedwire Funds Service, a real-time gross settlement funds transfer system operated by the United States Federal Reserve Banks.

- [Moov ACH](https://github.com/moov-io/ach) provides ACH file generation and parsing, supporting all Standard Entry Codes for the primary method of money movement throughout the United States.

- [Moov Metro 2](https://github.com/moov-io/metro2) provides a way to easily read, create, and validate Metro 2 format, which is used for consumer credit history reporting by the United States credit bureaus.

## License

Apache License 2.0 - See [LICENSE](LICENSE) for details.

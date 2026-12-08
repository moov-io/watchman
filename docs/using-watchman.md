---
layout: page
title: Using Watchman
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

# Using Watchman

This page is a path from first search to a production setup. How scoring works: [Similarity methodology](/watchman/methodology/). For BSA/AML and sanctions officers: [For compliance and risk](/watchman/methodology/for-compliance/).

## What you are running

Watchman downloads government sanctions lists, keeps them in memory, and compares each query you send to those lists. Each possible match has a **score from 0 to 1**. You choose which scores become alerts (`minMatch`) and what your process does with them.

Lists include OFAC, EU, UK, UN, the US Consolidated Screening List, FinCEN 311, and optional extra files you ingest.

## Five-minute start

```
docker run -p 8084:8084 -e INCLUDED_LISTS=us_ofac moov/watchman
```

Open [http://localhost:8084](http://localhost:8084) for the WASM UI. In another terminal, wait until OFAC is indexed (the first download can take a minute):

```
until curl -sf http://localhost:8084/v2/listinfo | jq -e '.lists.us_ofac > 0' >/dev/null; do sleep 2; done
```

Screen OFAC SDN 48603 at a production cutoff. The Russian passport is an identity key, so the score is **1.0**:

```
curl -s "http://localhost:8084/v2/search?type=person&name=Dmitry+Khoroshev&gov_passport=RU:2018278055&minMatch=0.80&limit=1" \
  | jq '{name: .entities[0].name, match: .entities[0].match, sourceID: .entities[0].sourceID}'
# {"name":"Dmitry Yuryevich KHOROSHEV","match":1,"sourceID":"48603"}
```

`GET /v2/listinfo` is the freshness check (counts, hashes, refresh window, version). Admin metrics stay on **:9094**. Do not put Watchman on the public internet. See [Network access](/watchman/network/).

Always send **`type=`** (`person`, `business`, `vessel`, …). It is not a required query parameter, but GET fields such as `birthDate` and `gov_*` are only read when `type` is set, and a wrong type searches only that partition. Include government IDs and dates of birth when you have them. `minMatch=0.80` means “only return hits that score at least 0.80.”

The same name without an ID scores 0.767 and returns no rows at 0.80. Add date of birth (`birthDate=1993-04-17`) and the hit comes back at about 0.867. Send the fields CDD already collects.

## Example

| Goal | How |
|------|-----|
| Catch designated parties | `type` + name + government IDs + DOB/address |
| Keep the alert queue small | `minMatch=0.80` (try 0.59 if you would rather see more possible matches) |
| Names in Arabic, Cyrillic, Chinese, etc. | Enable embeddings; keep `EMBEDDINGS_CROSS_SCRIPT_ONLY=true` |
| One list only | `source=us_ofac` (faster) |
| Exact SDN row | `sourceID=22790` |
| Explain a hit | `debug=true` or `debug=0.80` — typed `details.name` / `details.steps`, plus a readable `debug` trail |

Government IDs on the query string:

```
gov_passport=IR:Y53914915
gov_national-id=PK:35201114139885
gov_tax-id=RU:9709063550
```

Format is `gov_<type>=COUNTRY:IDENTIFIER`. Use the type names from the [API reference](/watchman/api/) (`gov_tax-id`, `gov_national-id`, `gov_passport`). `gov_tax` and `gov_national` are accepted as aliases. A type name that is not in the list can give a lower score than the full type name, because the type decides how Watchman scores the ID. When a **passport, national ID, or IMO** matches on type, country, and number, or a **SWIFT/BIC** matches, the score is **1.0**. A matching **tax number, email, website, or domain** raises the score; it does not force 1.0, because those values are often shared.

SWIFT/BIC uses `swift=` or `bic=` (aliases). Country is characters 5–6 of the code. Omit `type` for a BIC-only query so OFAC businesses and US CSL organizations are both searched:

```
GET /v2/search?swift=HNRBBY2X&minMatch=0.80
```

Certificate hostnames and similar DNS names use `domain=`. Every label down to eTLD+1 is tried, so `domain=mail.suex.io` matches a listed `suex.io`. Public suffixes (`ru`, `co.uk`) are ignored. Consumer mail hosts taken from emails are not indexed.

Unknown customer type: call `type=person`, `type=business`, and `type=organization` (and `vessel` / `aircraft` when IMO or serial is present). Empty `type=` searches every type (slower) and cannot take person/business fields on GET. A wrong type can miss the hit.

## Thresholds

`minMatch` is the lowest score Watchman will return. It is a policy choice.

- **0.80** — typical screening line: most returned hits are real matches; some true matches stay below the line.
- **0.59** — more possible matches returned; more items for analysts to review.

**Precision** is the share of returned hits that are real matches.
**Recall** is the share of real matches that were returned.

On a public labeled set of 472,477 people, companies, and vessels ([OpenSanctions Pairs](/watchman/opensanctions-pairs/)):

| `minMatch` | Precision |            Precision with Embeddings | Recall | Recall with Embeddings | When to use                                              |
|-----------:|----------:|-------------------------------------:|--------|------------------------|----------------------------------------------------------|
|   **0.80** |     0.986 | 0.946 (with cross-script embeddings) | 0.689  | 0.815                  | Default production queue                                 |
|   **0.59** |     0.945 |                                0.876 | 0.920  | 0.942                  | When missing a designation is costlier than extra review |

## Settings that matter most

Small Jaro–Winkler environment flags (prefix size, Soundex) barely change those numbers. These settings do:

| Setting | Default | Tip |
|------|---------|-----|
| Query fields | name only | Send IDs and dates. Name-only is down-ranked (`FINAL_SCORE_NAME_ONLY_MULTIPLIER=0.95`). |
| `minMatch` | 0 | Set 0.80 in production. |
| `type` / `source` | empty | Always set. `type` is optional in the API; omitting it searches every type. A wrong type searches only that partition. |
| `EMBEDDINGS_*` | off | Improves matching when one name is Latin and the other is Arabic, Cyrillic, Chinese, and similar. Example model: `qwen3-embedding:0.6b` via Ollama. Keep `CROSS_SCRIPT_ONLY=true`. |
| `TFIDF_ENABLED` | false | Down-weights common words (`Limited`, `GmbH`). Slightly more true hits and slightly more false hits. With embeddings, the extra true hits are mostly Latin-script names; transliteration is already handled by embeddings. |
| `algorithm` | jaro-winkler | Per-request name metric. Phonetic options (Soundex, and others) help little on transliteration. |
| `ID_CONFLICT_PENALTY_MULTIPLIER` | 0.70 | When both records have the same ID type and country but different numbers. Set `1` to turn this off. |
| `NAME_NUMERAL_CONFLICT_PENALTY_MULTIPLIER` | 0.70 | When both names contain a numeral and they disagree (`No. 8` vs `No. 6`). A missing numeral on one side is not a conflict. Set `1` to turn this off. |
| `INCLUDED_LISTS` | none | Set at least one list or Watchman loads no downloaded lists. Start with `us_ofac`. Add `us_csl`, `eu_csl`, `uk_csl`, `un_csl` as needed. |
| `SEARCH_MAX_IN_FLIGHT` | GOMAXPROCS | Caps concurrent *large* searches. Tight queries (≤100 candidates) skip the queue. |

Full tables: [Configuration](/watchman/config/).

## Example queries

Person with IDs and date of birth:

```
GET /v2/search?type=person&name=Aliasghar+Norouzi&birthDate=1962-11-11&gov_passport=IR:Y53914915&minMatch=0.80&limit=10
```

Company:

```
GET /v2/search?type=business&name=Tidewater&gov_tax-id=RU:1234567890&address=Moscow&minMatch=0.80
```

Vessel:

```
GET /v2/search?type=vessel&name=NS+LEADER&imoNumber=9339301
```

Bank SWIFT/BIC:

```
GET /v2/search?swift=HNRBBY2X&minMatch=0.80
GET /v2/search?type=business&bic=HNRBBY2XXXX&minMatch=0.80
```

Debug one hit:

```
GET /v2/search?type=person&name=Dmitry+Khoroshev&gov_passport=RU:2018278055&minMatch=0.80&debug=0.80&limit=1
```

UTF-8 names on GET (there is no JSON POST body on `/v2/search`):

```
curl -s --get "http://localhost:8084/v2/search" \
  --data-urlencode "type=person" \
  --data-urlencode "name=محمد علي" \
  --data-urlencode "limit=5"
```

Senzing output: `Accept: senzing` or `?format=senzing`.

## Lists and ingest

Watchman downloads and refreshes lists on `DATA_REFRESH_INTERVAL` (default 12h). `GET /v2/listinfo` is the freshness check for ops and exams (counts, hashes, refresh window). With MySQL or PostgreSQL, [list history](/watchman/list-history/) stores a delta after each refresh so you can see when a list actually changed and which `sourceID`s were added, removed, or updated.

Add internal lists with [ingest](/watchman/ingest/) (`POST /v2/ingest/{fileType}`). Ingested rows join the in-memory search index (all rows; a checksum avoids a full table scan on every search). OpenSanctions Senzing files loaded as lists via [config](/watchman/config/#open-sanctions) are first-class in that corpus. Custom `Download.Senzing` files load the same way. Look for additional data sources in [moov-io/awesome-fintech](https://github.com/moov-io/awesome-fintech#compliance--sanctions) and [Configuration](/watchman/config/#additional-data-sources).

## Addresses and geocoding

**Default Docker images and Linux/macOS GitHub releases** use libpostal (~3GB RAM for models). **The slim image** (`moov/watchman:slim`) omits those models and uses `usaddress`. **Any deployment** can switch to deepparse (`Watchman.Deepparse.Enabled`) as a remote sidecar.

**Otherwise** (Windows `.exe`, `go run` without `-tags libpostal`) Watchman uses `usaddress`. Optional **geocoding** (OpenCage, Nominatim, Google) fills lat/long. See [Addresses](/watchman/addresses/) and [Geocoding](/watchman/geocoding/).

## Where it sits in the program

Use Watchman when you onboard a customer, when you refresh that customer later, and when a payment or other transaction must be checked against sanctions lists. Send hits to investigation with the score details. Customer due diligence, transaction monitoring, and ownership analysis stay in your other systems.

## Next

- [Docker](/watchman/usage-docker/) · [Go client](/watchman/usage-go/) · [MCP](/watchman/mcp/)
- [Search](/watchman/search/) · [Indexing](/watchman/indexing/) · [Performance](/watchman/performance/)
- [For compliance and risk](/watchman/methodology/for-compliance/)

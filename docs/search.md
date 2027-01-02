---
layout: page
title: Search Guide
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

# Watchman Search Guide

All screening goes through **`/v2/search`**. Send a type, a name, and any IDs, dates, or addresses you have. Watchman returns ranked hits with a score from 0 to 1.

Practical recipe: [Using Watchman](/watchman/using-watchman/).

## Overview

![](images/overview.png)

## Search Endpoint

Screening is **`GET /v2/search`**. There is no JSON POST body on this path.

```
GET /v2/search?type=person&name=Dmitry+Khoroshev&gov_passport=RU:2018278055&minMatch=0.80&limit=1
```

Wait until `GET /v2/listinfo` shows `us_ofac` (or your lists) before the first search. A matching passport scores **1.0**; the same name without an ID is below 0.80.

### Senzing Formatting

Set the `Accept` header or `format` query parameter to receive responses in [senzing format](https://www.senzing.com/docs/entity_specification/). To receive responses as JSON Lines specify the subformat as seen below.

```
Accept: senzing       # Array of objects [{...}, {...}]

Accept: senzing/jsonl # One object per line {...}\n{...}
```

The `format` query parameter accepts this as well, `?format=senzing` or `?format=senzing/jsonl`.

### Matching Algorithm

Name scoring defaults to Watchman's Jaro-Winkler setup. Pass `algorithm` to select a string-matching algorithm per request:

| Value | Behavior |
|-------|----------|
| `jaro-winkler` (default) | Token pairwise Jaro-Winkler scoring |
| `soundex` | Jaro-Winkler with a Soundex phonetic boost for token pairs that encode to the same code (e.g. "Smith" / "Smythe") |
| `soft-bidist` | [Soft-Bidist](https://github.com/PhonoGrams/soft_bigram) character-bigram edit distance (Hadwan 2021). Aliases: `soft-bigram`, `bidist` |
| `soft-bisim` | [Soft-Bisim](https://github.com/PhonoGrams/soft-bisim) character-bigram similarity (Millán-Hernández 2019). Alias: `bisim` |
| `editex` | [Editex](https://github.com/PhonoGrams/editex) phonetic-group edit distance (Zobel & Dart 1996) |
| `nsim` | [Kondrak N-SIM](https://github.com/PhonoGrams/ngram) n=2 (BI-SIM). Aliases: `n-sim`, `kondrak` |
| `nsim-3` | Kondrak N-SIM n=3 (Trigram-2B affixing). Alias: `trigram` |
| `double-metaphone` | Jaro-Winkler with a [Double Metaphone](https://github.com/PhonoGrams/double_metaphone) boost when codes overlap |
| `beider-morse` | Jaro-Winkler with a [Beider-Morse](https://github.com/PhonoGrams/beider_morse) boost when generic keys overlap. Alias: `bmpm` |

```
GET /v2/search?type=person&name=smythe&algorithm=soundex
GET /v2/search?type=person&name=aleksandr&algorithm=soft-bidist
```

Inner scorers (`soft-bidist`, `soft-bisim`, `editex`, `nsim`, `nsim-3`) replace only the token pair metric. Phonetic options (`soundex`, `double-metaphone`, `beider-morse`) keep Jaro-Winkler and boost pairs whose encodings match. BestPairs alignment, length-difference penalty, and first-letter phonetic filter still apply. Jaro-Winkler remains the default.

See [Algorithm comparison](/watchman/algorithm-comparison/) for a generated score matrix (TF-IDF on/off) on paper and OFAC-style pairs.

When `algorithm` is omitted, process-wide flags such as `USE_SOUNDEX_MATCHING` still apply. An explicit `algorithm` value overrides those flags for that request. See [Similarity Configuration](/watchman/config/#similarity-configuration).

### Entity Types

`type` is **not required**. Send it anyway.

| Type | Description | Example Query |
|------|-------------|---------------|
| `person` | Individual persons | `?type=person&name=Dmitry+Khoroshev&gov_passport=RU:2018278055&minMatch=0.80` |
| `business` | Business entities and groups | `?type=business&name=hamas` |
| `organization` | Organizations that a list does not type as a business | `?type=organization&name=vtb+bank&source=us_csl` |
| `aircraft` | Aircraft registrations | `?type=aircraft&serialNumber=1013409297` |
| `vessel` | Maritime vessels | `?type=vessel&imoNumber=9339301` |

The examples were checked with the current OFAC and US CSL lists. The VTB BANK example needs `us_csl`. The EP-GOL, NS LEADER, and HAMAS examples need `us_ofac`.

Each list decides the type of its entries. The same kind of party can be a `business` on one list and an `organization` on another:

| List | `business` | `organization` |
|------|------------|----------------|
| `us_ofac`, `us_non_sdn` | Entries with no type, such as HAMAS | None. OFAC entries are `person`, `business`, `vessel`, or `aircraft`. |
| `us_csl` | Entity rows, except the rows in the next column. Some rows with no entity type are `business` or `person`, by the words in the name. | Entity rows from a military-industrial source, or with `bank` in the name (VTB BANK) |
| `eu_csl` | Enterprise rows | Other rows that are not a person or an enterprise, unless the remark has an IMO number (then `vessel`) |
| `us_fincen_311` | Financial institutions | Jurisdictions and transaction classes |
| `uk_csl`, `un_csl` | Entities | None |
| `us_tel` | Entries that are not a person | None |
| OpenSanctions and `Senzing` lists | Records of type ORGANIZATION, BUSINESS, or COMPANY. Other records that are not PERSON or INDIVIDUAL, when `NAME_ORG` is set. | None. Other records are `person`. |

A search with `type=organization` does not return `business` entries. If you do not know how a list types a party, send one request for each type.

What the code does:

- **Omitted `type`** — searches the all-types partition for that source. Slower. Name, address, email, phone, website, domain, crypto, and SWIFT/BIC still apply. Person/business/vessel fields (`birthDate`, `gov_*`, `imoNumber`, `altNames`, …) are **not** read; sending them without `type` is HTTP 400 (unused query parameter).
- **Correct `type`** — searches that source×type partition only. This is the production path.
- **Wrong `type`** (`type=business` for a person) — searches only that partition. The designated party is missing from the page. Watchman does not fall back to other types.

Person, business, and organization records can still be compared to each other *during scoring* when both sides are already candidates. A person query is not scored against a vessel or aircraft. An empty type partition (for example `type=aircraft` on a list with no aircraft) returns no matches.

See [Performance](/watchman/performance/), [Indexing](/watchman/indexing/), and [Record linkage](/watchman/record-linkage/).

When a **passport, national ID, IMO, MMSI, aircraft serial, crypto address, or SWIFT/BIC** matches on identifier and country, the score is **1.0**. A matching tax number, company registration, email, phone, website, or domain raises the score; it does not force 1.0.

### Advanced Entity Search Parameters

Each entity type supports specific search parameters:

#### Person Parameters
- `name`: Primary name
- `altNames[]`: Alternative names
- `gender`: Gender (male/female/unknown)
- `birthDate`: Date of birth (`YYYY-MM-DD`, `YYYY-MM`, or `YYYY`)
- `deathDate`: Date of death
- `titles[]`: Professional titles
- `gov_<type>`: Government IDs as `COUNTRY:IDENTIFIER` (e.g. `gov_passport=IR:Y53914915`, `gov_national-id=US:1234`, `gov_tax-id=RU:9709063550`)

The type is the full name of the ID kind: `passport`, `drivers-license`, `national-id`, `tax-id`, `ssn`, `cedula`, `curp`, `cuit`, `electoral`, `business-registration`, `commercial-registry`, `birth-certificate`, `refugee-id`, `diplomatic-passport`, `personal-id`, `citizenship`, or `nationality`. `gov_national` and `gov_tax` are aliases for `gov_national-id` and `gov_tax-id`. Watchman accepts any type name. The type decides how Watchman compares and scores the ID, so a type name that is not in this list can give a lower score than the full type name.

#### Business/Organization Parameters
- `name`: Entity name
- `altNames[]`: Alternative names
- `created`: Formation date (`YYYY-MM-DD`, `YYYY-MM`, or `YYYY`)
- `dissolved`: Dissolution date
- `gov_<type>`: Registration / tax IDs as `COUNTRY:IDENTIFIER` (evidence, not a 1.0 identity key)

#### Aircraft Parameters
- `name`: Aircraft name/identifier
- `altNames[]`: Alternative designations
- `aircraftType`: Type of aircraft
- `flag`: Country of registration
- `built`: Build date (YYYY-MM-DD)
- `icaoCode`: ICAO code
- `model`: Aircraft model
- `serialNumber`: Serial number

#### Vessel Parameters
- `name`: Vessel name
- `altNames[]`: Alternative names
- `imoNumber`: IMO number
- `vesselType`: Type of vessel
- `flag`: Flag country
- `built`: Build date (YYYY-MM-DD)
- `mmsi`: MMSI identifier
- `callSign`: Radio call sign
- `tonnage`: Vessel tonnage
- `grossRegisteredTonnage`: GRT measurement
- `owner`: Vessel owner

#### Common Parameters for All Entity Types
- `source`: Restrict to one list (`us_ofac`, `eu_csl`, `uk_csl`, `un_csl`, `us_csl`, …)
- `sourceID`: Exact record id on that list (OFAC entity ID, etc.)
- `address[]`: Physical addresses
- `email[]`, `emailAddress[]`, `emailAddresses[]`: Email addresses
- `phone[]`, `phoneNumber[]`, `phoneNumbers[]`: Phone numbers
- `fax[]`, `faxNumber[]`, `faxNumbers[]`: Fax numbers
- `website[]`, `websites[]`: Associated websites (host match after dropping scheme, path, and `www.`)
- `domain[]`, `domains[]`: DNS names matched against listed websites and email hosts. Every label from the query host down to eTLD+1 (Public Suffix List) is tried, so `mail.suex.io` matches a listed `suex.io`. Public suffixes (`co.uk`, `ru`) are ignored. Consumer mail hosts taken from emails (gmail, yahoo, mail.ru) are not indexed.
- `cryptoAddress[]`: Cryptocurrency addresses (`currency:address`). `XBT` is treated as `BTC`, and `NANO` and `XRB` as `XNO`; Nano `xrb_`, `xrb-` and `nano-` addresses are treated as their `nano_` form.
- `swift[]`, `bic[]`: ISO 9362 SWIFT/BIC codes. Aliases for the same field. Always read, including when `type` is omitted (OFAC banks are `business`; US CSL banks are `organization`). 8- and 11-character forms match on the first eight characters (`XXX` is the head office). A matching SWIFT/BIC scores **1.0**. Prefix queries (for example `HNRB`) only select candidates; scoring needs a full BIC.

### Search Response

The API returns the original query plus matched entities. Each element of `entities` **is** the list record, with `match` (0.0–1.0) on the same object:

```json
{
  "query": {
    "name": "Dmitry Khoroshev",
    "entityType": "person"
  },
  "entities": [
    {
      "name": "Dmitry Yuryevich KHOROSHEV",
      "entityType": "person",
      "sourceList": "us_ofac",
      "sourceID": "48603",
      "person": {
        "name": "Dmitry Yuryevich KHOROSHEV",
        "gender": "male",
        "birthDate": "1993-04-17T00:00:00Z"
      },
      "match": 1
    }
  ]
}
```

## Name, alias, and address

Aliases are searched with the primary name. Pass extras as `altNames`:

```
GET /v2/search?type=business&name=NATIONAL+BANK+OF+CUBA&altNames=BANCO+NACIONAL+DE+CUBA&minMatch=0.80
```

Addresses are free-text on `address` (libpostal in the default Docker image and Linux/macOS releases, usaddress on slim and on Windows / `go run`, deepparse if enabled):

```
GET /v2/search?type=person&name=maduro&address=Caracas,+Venezuela&minMatch=0.80
```

## Filtering Results

Filtering is built into the entity model:

```
GET /v2/search?type=person&name=maduro&minMatch=0.8
```

Parameters:
- `minMatch`: Minimum match score (0.0–1.0). Use **0.80** for a production-shaped queue; **~0.59** when missing a designation is costlier than extra review. See [Using Watchman](/watchman/using-watchman/).
- `limit`: Maximum results (default 10, max 100)
- `debug`: Include a typed score breakdown (`details`) and a human-readable trail (`debug`). `details.name` has the name score, query vs index tokens, token pairs, and per-step deltas. Pair scores are raw token similarity; the `token-pairs` step is a length-weighted aggregate. When short tokens are concatenated, `combined` is the variation the pairs align. `details.steps` is the final-score trail. `details.rankedBy` is `similarity` or `embeddings`. When embeddings ranked the hit, `match` is cosine and `details.finalScore` is the similarity diagnostic. `true`/`yes`/`1` attaches debug to every returned hit. A number such as `0.80` attaches debug only when `match` is at least that score. Debug is computed after ranking, only for those hits.
- `algorithm`: Per-request name metric (see above). Defaults to Jaro–Winkler.


## Cross-script name matching

Jaro–Winkler scores near 0 when the query is Arabic, Cyrillic, or Chinese and the list name is Latin. Enable embeddings (`qwen3-embedding:0.6b` via Ollama is the measured pick) and keep `EMBEDDINGS_CROSS_SCRIPT_ONLY=true`. The `match` field is still 0 to 1.

```
curl -s --get "http://localhost:8084/v2/search" \
  --data-urlencode "type=person" \
  --data-urlencode "name=محمد علي" \
  --data-urlencode "minMatch=0.80" \
  --data-urlencode "limit=1"
```

Setup, hybrid scoring, and OpenSanctions numbers: [Cross-script matching](/watchman/cross-script-matching/).

## Best Practices

1. **Always send `type=`** (and `source=` when you only need one list). It is optional in the API, but omitting it is slower and GET will reject person/business fields. Unknown type: call person and business (and vessel/aircraft when those IDs exist). A wrong type can miss the hit.
2. **Send IDs and dates from CDD.** `gov_passport=…` and `birthDate=` change the score more than any Jaro–Winkler env flag. Name-only is down-ranked.
3. **Set `minMatch`.** 0.80 is a typical screening line (most hits are real). 0.59 returns more possible matches. Measured numbers: [OpenSanctions Pairs](/watchman/opensanctions-pairs/).
4. **Turn on embeddings for names in Arabic, Cyrillic, Chinese, and similar scripts.** Soundex and other phonetic flags help little there. See [Cross-script matching](/watchman/cross-script-matching/).
5. **Use `debug=true` or `debug=0.80` on hits you investigate.** That is the exam artifact for why a score landed: name token pairs, each penalty/bonus with its delta, and the field pieces. A numeric threshold lets screening attach the breakdown only to stored hits. Prefer `details` over parsing `debug`.

## List Information

`GET /v2/listinfo` returns metadata about the currently loaded lists:

```json
{
  "lists": { "us_ofac": 12345, "us_csl": 442, ... },
  "listHashes": { "us_ofac": "0629...9aab", ... },
  "startedAt": "2025-...",
  "endedAt": "2025-...",
  "version": "v0.69.0"
}
```

This is useful for monitoring data freshness and which lists are active. The Go client exposes this via `ListInfo(ctx)`. `listHashes` is also the `ref` used by [list history](/watchman/list-history/) when a database is configured (`GET /v2/lists`, `GET /v2/lists/{listName}/diff`).

## API Documentation

For complete API details, refer to the [API Documentation](https://moov-io.github.io/watchman/api/).

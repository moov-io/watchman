---
layout: page
title: Go library
hide_hero: true
show_sidebar: false
menubar: docs-menu
---

# Go library

Call a running Watchman over HTTP with [`pkg/search`](https://pkg.go.dev/github.com/moov-io/watchman/pkg/search). Same query model as `/v2/search`. [Using Watchman](/watchman/using-watchman/) has the field and `minMatch` recipe.

Hashed blocking keys for your own database: [`pkg/recordlink`](https://pkg.go.dev/github.com/moov-io/watchman/pkg/recordlink) (`Keys`, `Prefixes`). See [Record linkage](/watchman/record-linkage/).

[![GoDoc](https://pkg.go.dev/badge/github.com/moov-io/watchman?utm_source=godoc)](https://pkg.go.dev/github.com/moov-io/watchman/pkg/search#Client)

Start by cloning the repository and running Watchman locally.

```
git clone https://github.com/moov-io/watchman.git
cd watchman
INCLUDED_LISTS=us_ofac go run ./cmd/server
```

`go run` uses [usaddress](https://github.com/moov-io/watchman/tree/master/pkg/usaddress) for address parsing rather than [libpostal](https://github.com/openvenues/libpostal) (which the default Docker image and Linux/macOS release binaries use), so scores can differ from that image. The slim image also uses usaddress unless deepparse is enabled.

Then run this example code. It is the same code as `examples/search.go` in the repository, so you can run it with `go run ./examples/search.go`.

{% raw %}
```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/moov-io/watchman/pkg/search"
)

func main() {
	client := search.NewClient(nil, "http://localhost:8084")
	ctx := context.Background()

	// List the currently loaded sanction lists (from /v2/listinfo)
	info, err := client.ListInfo(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("loaded %d list(s): %v\n\n", len(info.Lists), info.Lists)

	// Optional list history (requires a configured database). See docs/list-history.md.
	// lists, err := client.Lists(ctx)
	// if err != nil {
	// 	panic(err)
	// }
	// diff, err := client.ListDiff(ctx, "us_ofac", search.ListDiffOpts{Detail: "summary"})
	// if err != nil {
	// 	panic(err)
	// }

	// Search using the unified entity query model (mirrors /v2/search)
	birthDate := time.Date(1993, time.April, 17, 0, 0, 0, 0, time.UTC)
	query := search.Entity[search.Value]{
		Name: "Dmitry Khoroshev",
		Type: search.EntityPerson,
		Person: &search.Person{
			BirthDate: &birthDate,
			GovernmentIDs: []search.GovernmentID{{
				Type:       search.GovernmentIDPassport,
				Country:    "RU",
				Identifier: "2018278055",
			}},
		},
	}
	opts := search.SearchOpts{
		Limit:         5,
		MinMatch:      0.80,
		DebugMinMatch: 0.80, // name pairs and score trail on hits at or above 0.80
		// Algorithm: search.AlgorithmEditex, // optional; default is Jaro-Winkler.
		// Also: AlgorithmSoundex, AlgorithmSoftBidist, AlgorithmSoftBisim,
		// AlgorithmNSim, AlgorithmNSim3, AlgorithmDoubleMetaphone, AlgorithmBeiderMorse.
	}

	resp, err := client.SearchByEntity(ctx, query, opts)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Results for: %v\n", resp.Query.Name)

	for _, e := range resp.Entities {
		fmt.Printf("  match=%.4f %s (%s) from %s\n", e.Match, e.Name, e.Type, e.Source)
	}
}
```
{% endraw %}

## Score in your own process

You can use the scoring code without a running Watchman server. This is useful for batch jobs and for tests. The scoring functions are in [`pkg/search`](https://pkg.go.dev/github.com/moov-io/watchman/pkg/search). They use the same code as `/v2/search`.

| Function | Use |
|----------|-----|
| `search.Similarity(query, index)` | Returns the score, from 0 to 1. This is the fastest function. |
| `search.DebugSimilarity(w, query, index)` | Writes a text trail of the score to `w` and returns the score. The text can change between releases. |
| `search.DetailedSimilarity(w, query, index)` | Returns a `search.SimilarityScore` with `FinalScore`, `Pieces`, `Name`, and `Steps`. `w` can be `nil`. |

`query` and `index` are each a `search.Entity[search.Value]`. Call `Normalize()` on every entity that you create yourself. Entities from the `pkg/sources` readers are already normalized. Each function also has a `...WithOpts` form that takes a `search.SimilarityOpts` to choose the name `Algorithm`. `DebugSimilarityWithOpts` returns the `SimilarityScore`, not only the score. The fields of `SimilarityScore` and `ScorePiece` can change between releases.

[`pkg/download`](https://pkg.go.dev/github.com/moov-io/watchman/pkg/download) downloads the list files. `download.New` returns a `Downloader`, and `GetFiles` returns the files. The list sources in `pkg/sources` that download files have a function that uses it, for example `ofac.Download` and `csl_us.Download`. Pass a directory as the last argument to use files that are already on disk. `ofac.Read` parses the files, and `ofac.GroupIntoEntities` makes the entities. Close the files when you are done.

This program downloads the OFAC lists, finds the best match for one person, and prints the score details. The code is in `examples/inprocess/main.go`.

{% raw %}
```go
// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package main

import (
	"context"
	"fmt"
	"time"

	"github.com/moov-io/base/log"
	"github.com/moov-io/watchman/pkg/search"
	"github.com/moov-io/watchman/pkg/sources/ofac"
)

func main() {
	ctx := context.Background()

	// Download the OFAC files (pkg/download does the HTTP work) and parse them into entities.
	files, err := ofac.Download(ctx, log.NewDefaultLogger(), "")
	if err != nil {
		panic(err)
	}
	defer files.Close()

	res, err := ofac.Read(files)
	if err != nil {
		panic(err)
	}
	index := ofac.GroupIntoEntities(res.SDNs, res.Addresses, res.SDNComments, res.AlternateIdentities)
	fmt.Printf("loaded %d OFAC entities\n\n", len(index))

	// Normalize the query. Entities from ofac.GroupIntoEntities are already normalized.
	birthDate := time.Date(1993, time.April, 17, 0, 0, 0, 0, time.UTC)
	query := search.Entity[search.Value]{
		Name: "Dmitry Khoroshev",
		Type: search.EntityPerson,
		Person: &search.Person{
			BirthDate: &birthDate,
			GovernmentIDs: []search.GovernmentID{{
				Type:       search.GovernmentIDPassport,
				Country:    "RU",
				Identifier: "2018278055",
			}},
		},
	}.Normalize()

	var best search.Entity[search.Value]
	var bestScore float64
	for _, candidate := range index {
		if candidate.Type != query.Type {
			continue
		}
		// Similarity returns a score from 0 to 1.
		if score := search.Similarity(query, candidate); score > bestScore {
			best, bestScore = candidate, score
		}
	}
	if bestScore == 0 {
		fmt.Println("no match")
		return
	}
	fmt.Printf("best match=%.4f %s (%s)\n\n", bestScore, best.Name, best.Source)

	// DetailedSimilarity returns the typed breakdown of the score. The writer can be nil.
	details := search.DetailedSimilarity(nil, query, best)
	fmt.Printf("final score %.4f\n", details.FinalScore)
	for _, piece := range details.Pieces {
		fmt.Printf("  %-16s score=%.2f weight=%.0f matched=%v\n", piece.PieceType, piece.Score, piece.Weight, piece.Matched)
	}
}
```
{% endraw %}

### Unit tests

`search.NewMockClient()` returns a `*search.MockClient` that implements `search.Client`. Use it in place of the HTTP client in your tests. Put entities in `Index`, then call `Normalize()` so the scores match the real server. `SearchByEntity` scores every entity in `Index` with `search.Similarity`, sorts the results with the highest match first, and cuts the list to `Limit`. A `Limit` of 0 returns no entities. It ignores `MinMatch`, so filter on `Match` in your code. `Searches` holds each query that the mock scored. A call that fails because of `Err` or `SearchErr` is not recorded. Set `Err`, or a field such as `SearchErr`, to make a call fail. Set a field such as `ListInfoResponse` to choose what a call returns.

{% raw %}
```go
import (
	"context"
	"errors"
	"testing"

	"github.com/moov-io/watchman/pkg/search"

	"github.com/stretchr/testify/require"
)

func TestScreenCustomer(t *testing.T) {
	ctx := context.Background()

	client := search.NewMockClient()
	client.Index = []search.Entity[search.Value]{
		{
			Name:     "Dmitry Yuryevich KHOROSHEV",
			Type:     search.EntityPerson,
			Source:   search.SourceUSOFAC,
			SourceID: "48603",
			Person:   &search.Person{Name: "Dmitry Yuryevich KHOROSHEV"},
		},
	}
	client.Normalize() // prepares the names so scoring matches the real server

	query := search.Entity[search.Value]{
		Name:   "Dmitry Khoroshev",
		Type:   search.EntityPerson,
		Person: &search.Person{Name: "Dmitry Khoroshev"},
	}
	resp, err := client.SearchByEntity(ctx, query, search.SearchOpts{Limit: 5, MinMatch: 0.80})
	require.NoError(t, err)
	require.Len(t, resp.Entities, 1)
	require.Greater(t, resp.Entities[0].Match, 0.5)
	require.Len(t, client.Searches, 1) // the query that the mock scored

	// Force an error from the next call.
	client.SearchErr = errors.New("watchman is down")
	_, err = client.SearchByEntity(ctx, query, search.SearchOpts{})
	require.Error(t, err)
}
```
{% endraw %}

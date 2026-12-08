// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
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
	fmt.Printf("best match=%.4f %s (%s)\n\n", bestScore, best.Name, best.Source)

	// DetailedSimilarity returns the typed breakdown. A non-nil writer also gets a readable trail.
	var trail bytes.Buffer
	details := search.DetailedSimilarity(&trail, query, best)
	fmt.Printf("final score %.4f from %d pieces\n%s", details.FinalScore, len(details.Pieces), trail.String())
}

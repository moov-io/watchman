// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package csl_uk

import (
	"context"
	"io"
	"os"

	"github.com/moov-io/base/log"
	"github.com/moov-io/base/strx"
	"github.com/moov-io/watchman/pkg/download"
)

// publicUKSanctionsListURL is the default UK Sanctions List CSV URL from
// https://www.gov.uk/government/publications/the-uk-sanctions-list
const publicUKSanctionsListURL = "https://sanctionslist.fcdo.gov.uk/docs/UK-Sanctions-List.csv"

func DownloadSanctionsList(ctx context.Context, logger log.Logger, initialDir string) (map[string]io.ReadCloser, error) {
	dl := download.New(logger, nil)
	ukSanctionsListURL := strx.Or(os.Getenv("UK_SANCTIONS_LIST_URL"), publicUKSanctionsListURL)

	logger.Info().Logf("downloading UK sanctions list from %s", ukSanctionsListURL)

	ukSanctionsNameAndSource := map[string]string{
		"UK_Sanctions_List.csv": ukSanctionsListURL,
	}

	return dl.GetFiles(ctx, initialDir, ukSanctionsNameAndSource)
}

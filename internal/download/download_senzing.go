package download

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/moov-io/base/log"
	"github.com/moov-io/watchman/pkg/download"
	"github.com/moov-io/watchman/pkg/search"
	"github.com/moov-io/watchman/pkg/sources/senzing"

	"golang.org/x/sync/errgroup"
)

func loadSenzingRecords(ctx context.Context, logger log.Logger, config Config, ignoredLists []search.SourceList, responseCh chan preparedList) error {
	params := senzingDownload{
		lists:        config.Senzing,
		config:       config,
		ignoredLists: ignoredLists,
	}
	return prepareSenzingRecords(ctx, logger, params, responseCh)
}

type senzingDownload struct {
	lists        []SenzingList
	config       Config
	ignoredLists []search.SourceList

	downloadOptions []download.Option
}

func prepareSenzingRecords(ctx context.Context, logger log.Logger, params senzingDownload, responseCh chan preparedList) error {
	dl := download.New(logger, nil, params.downloadOptions...)
	initialDir := initialDataDirectory(params.config)

	// Download and process each list individually so that failures are
	// per-source.  This avoids a mixed ignored/non-ignored batch where an
	// ignored list's download failure would prevent non-ignored lists from
	// loading.
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(readInt(os.Getenv("SENZING_CONCURRENT_DOWNLOADS"), 5))

	for _, loc := range params.lists {
		loc := loc
		g.Go(func() error {
			return processSenzingList(ctx, logger, dl, initialDir, params, loc, responseCh)
		})
	}

	return g.Wait()
}

// processSenzingList downloads and parses one Senzing-format list (used for
// both config.Senzing and config.OpenSanctions lists). It sends a preparedList
// to responseCh on success. For lists present in params.ignoredLists, download,
// read, or empty-list errors are logged at warn and suppressed.
func processSenzingList(ctx context.Context, logger log.Logger, dl *download.Downloader, initialDir string, params senzingDownload, loc SenzingList, responseCh chan preparedList) error {
	source := normalizeListName(loc.SourceList)
	ignored := slices.Contains(params.ignoredLists, source)

	locations := map[string]string{
		string(source): loc.Location,
	}

	// Per-list headers get their own downloader so they are never sent with
	// another list's download.
	if headers := listHeaders(loc); len(headers) > 0 {
		opts := append(slices.Clone(params.downloadOptions), download.WithAdditionalHeaders(headers))
		dl = download.New(logger, dl.HTTP, opts...)
	}

	files, err := dl.GetFiles(ctx, initialDir, locations)
	if err != nil {
		if ignored {
			logger.Warn().Logf("ignoring download error for %s: %v", source, err)
			return nil
		}
		return fmt.Errorf("loading senzing file %s: %w", source, err)
	}
	defer files.Close()

	contents, ok := files[string(source)]
	if !ok {
		if ignored {
			logger.Warn().Logf("ignoring download failure for %s: file not available", source)
			return nil
		}
		return fmt.Errorf("download failed for senzing list %s: file not available", source)
	}

	r, hashbuf := hashWriter(contents)

	entities, err := senzing.ReadEntities(r, source)
	if err != nil {
		if ignored {
			logger.Warn().Logf("ignoring error parsing %s: %v", source, err)
			return nil
		}
		return fmt.Errorf("parsing %s failed: %w", source, err)
	}

	if len(entities) == 0 && errorOnEmptyList(params.config) {
		if ignored {
			logger.Warn().Logf("ignoring empty list for %s", source)
			return nil
		}
		return fmt.Errorf("no entities parsed from senzing list: %#v", source)
	}

	responseCh <- preparedList{
		ListName: source,
		Entities: entities,
		Hash:     calculateHash(hashbuf.Bytes()),
	}
	return nil
}

// listHeaders returns the list's configured headers with environment variables
// expanded, dropping any header whose value is empty after expansion.
func listHeaders(loc SenzingList) map[string]string {
	if len(loc.Headers) == 0 {
		return nil
	}
	out := make(map[string]string, len(loc.Headers))
	for k, v := range loc.Headers {
		k = http.CanonicalHeaderKey(strings.TrimSpace(k))
		v = strings.TrimSpace(os.ExpandEnv(v))
		if k == "" || v == "" || v == "Bearer" || v == "Token" || v == "Basic" {
			continue
		}
		out[k] = v
	}
	return out
}

func calculateHash(input []byte) string {
	h := sha256.Sum256(input)
	return hex.EncodeToString(h[:])
}

func hashWriter(r io.Reader) (io.Reader, *bytes.Buffer) {
	var buf bytes.Buffer
	tee := io.TeeReader(r, &buf)
	return tee, &buf
}

package ingest

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/moov-io/base/log"
	"github.com/moov-io/base/telemetry"
	"github.com/moov-io/watchman/internal/api"
	pubsearch "github.com/moov-io/watchman/pkg/search"
	"github.com/moov-io/watchman/pkg/sources/senzing"

	"github.com/gorilla/mux"
	"go.opentelemetry.io/otel/attribute"
)

type Controller interface {
	AppendRoutes(router *mux.Router) *mux.Router
}

// IndexCache is the in-memory ingest search index. Optional; tests may pass nil.
type IndexCache interface {
	RefreshIngest(ctx context.Context) error
}

func NewController(logger log.Logger, service Service, conf Config, cache IndexCache) Controller {
	return &controller{
		logger:  logger,
		service: service,
		conf:    conf,
		cache:   cache,
	}
}

type controller struct {
	logger  log.Logger
	service Service
	conf    Config
	cache   IndexCache
}

func (c *controller) AppendRoutes(router *mux.Router) *mux.Router {
	router.
		Name("ingest-file").
		Methods("POST").
		Path("/v2/ingest/{fileType}").
		HandlerFunc(c.ingestFile)

	router.
		Name("export-file").
		Methods("GET").
		Path("/v2/export/{fileType}").
		HandlerFunc(c.exportFile)

	return router
}

func (c *controller) ingestFile(w http.ResponseWriter, r *http.Request) {
	fileType := api.CleanUserInput(mux.Vars(r)["fileType"])
	if fileType == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	ctx, span := telemetry.StartSpan(context.Background(), "api-ingest-file")
	defer span.End()

	span.SetAttributes(attribute.String("file_type", fileType))

	logger := c.logger.With(log.Fields{
		"file_type": log.String(fileType),
	})

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	maxBytes := c.conf.maxBodyBytes()
	if r.ContentLength > maxBytes {
		logger.Info().Logf("rejecting ingest body: content-length %d exceeds %d byte limit", r.ContentLength, maxBytes)
		api.ErrorResponseStatus(w, http.StatusRequestEntityTooLarge, errRequestBodyTooLarge(maxBytes))
		return
	}

	if r.Body != nil {
		r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
		defer r.Body.Close()
	}

	parsedFile, err := c.service.ReadEntitiesFromFile(ctx, fileType, r.Body)
	if err != nil {
		if isMaxBytesError(err) {
			logger.Error().Log("ingest request body too large")
			api.ErrorResponseStatus(w, http.StatusRequestEntityTooLarge, errRequestBodyTooLarge(maxBytes))
			return
		}
		// file_type is already attached as a structured field; avoid interpolating
		// user-controlled values into the log message (CWE-117 / go/log-injection).
		logger.Error().Log("problem reading entities from file")
		api.ErrorResponse(w, err)
		return
	}

	logger.Info().Logf("found %d entities from file", len(parsedFile.Entities))

	// Save the parsed entities
	err = c.service.ReplaceEntities(ctx, parsedFile.FileType, parsedFile.Entities)
	if err != nil {
		logger.Error().Log("problem updating entities")
		api.ErrorResponse(w, err)
		return
	}

	if c.cache != nil {
		if err := c.cache.RefreshIngest(ctx); err != nil {
			span.RecordError(err)
			logger.Error().Logf("problem refreshing ingest search index: %v", err)
			api.ErrorResponse(w, err)
			return
		}
	}

	// Marshal the response
	err = api.JsonResponse(w, pubsearch.IngestFileResponse{
		FileType: parsedFile.FileType,
		Entities: parsedFile.Entities,
	})
	if err != nil {
		span.RecordError(err)
	}
}

func (c *controller) exportFile(w http.ResponseWriter, r *http.Request) {
	ctx, span := telemetry.StartSpan(context.Background(), "api-export-senzing")
	defer span.End()

	fileType := api.CleanUserInput(mux.Vars(r)["fileType"])
	if fileType == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	queryParams := api.NewQueryParams(r.URL)
	outputFormat, subformat := api.ChooseEntityFormat(r.Header, queryParams.Get("format"))

	span.SetAttributes(
		attribute.String("file_type", fileType),
		attribute.String("output_format", string(outputFormat)),
	)

	logger := c.logger.With(log.Fields{
		"file_type":     log.String(fileType),
		"output_format": log.String(string(outputFormat)),
	})

	// Read the entities
	entities, err := c.service.GetEntitiesBySource(ctx, fileType)
	if err != nil {
		err = logger.Error().LogErrorf("problem getting entities for export: %v", err).Err()
		span.RecordError(err)

		api.ErrorResponse(w, err)
		return
	}
	logger.Info().Logf("exporting %d entities to senzing format", len(entities))

	switch outputFormat {
	case api.EntityWatchman:
		err = api.JsonResponse(w, entities)

	case api.EntitySenzing:
		// TODO(adam): api.JsonResponse sets these headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/x-ndjson")

		opts := senzing.ExportOptions{
			DataSource: fileType,
			Format:     subformat,
		}
		err = senzing.WriteEntities(w, entities, opts)
	}
	if err != nil {
		err = logger.Error().LogErrorf("problem rendering export response into %v", outputFormat).Err()
		span.RecordError(err)

		api.ErrorResponse(w, err)
		return
	}
}

func errRequestBodyTooLarge(maxBytes int64) error {
	return fmt.Errorf("request body exceeds %d byte limit", maxBytes)
}

func isMaxBytesError(err error) bool {
	var maxBytesErr *http.MaxBytesError
	return errors.As(err, &maxBytesErr) || errors.Is(err, errDecompressedTooLarge)
}

package ingest

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/moov-io/base/log"
	"github.com/moov-io/watchman/internal/compress"
	"github.com/moov-io/watchman/pkg/search"

	"github.com/stretchr/testify/require"
)

func TestDecompressBody(t *testing.T) {
	body := compress.GzipTestFile(t, strings.NewReader(strings.Repeat("hello world", 25)))

	cases := []struct {
		input    io.Reader
		expected string
	}{
		{
			input:    strings.NewReader(""),
			expected: "",
		},
		{
			input:    strings.NewReader("hello"),
			expected: "hello",
		},
		{
			input:    strings.NewReader("hello, world"),
			expected: "hello, world",
		},
		{
			input:    strings.NewReader(strings.Repeat("hello, world", 100)),
			expected: strings.Repeat("hello, world", 100),
		},
		{
			input:    body,
			expected: strings.Repeat("hello world", 25),
		},
	}
	for idx, tc := range cases {
		t.Run(fmt.Sprintf("case %d", idx), func(t *testing.T) {
			got := maybeDecompressBody(tc.input, defaultMaxBodyBytes)
			defer got.Close()

			gotBytes, err := io.ReadAll(got)
			require.NoError(t, err)

			require.Equal(t, tc.expected, string(gotBytes))
		})
	}
}

func TestDecompressBody_ExceedsMaxBytes(t *testing.T) {
	body := compress.GzipTestFile(t, strings.NewReader(strings.Repeat("hello world ", 50)))

	got := maybeDecompressBody(body, 100)
	defer got.Close()

	_, err := io.ReadAll(got)
	require.ErrorIs(t, err, errDecompressedTooLarge)
}

func TestService_GetEntitiesBySource_AllPages(t *testing.T) {
	repo := &MockRepository{}
	var entities []search.Entity[search.Value]
	for i := 0; i < 5; i++ {
		entities = append(entities, search.Entity[search.Value]{
			Name:     fmt.Sprintf("Person %d", i),
			Type:     search.EntityPerson,
			SourceID: fmt.Sprintf("%d", i),
		})
	}
	require.NoError(t, repo.Upsert(context.Background(), "fincen-person", entities))

	svc := &service{
		logger: log.NewTestLogger(),
		conf:   Config{PaginationLimit: 2},
		repo:   repo,
	}

	got, err := svc.GetEntitiesBySource(context.Background(), "fincen-person")
	require.NoError(t, err)
	require.Len(t, got, 5)
}

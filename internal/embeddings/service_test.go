package embeddings

import (
	"context"
	"testing"

	"github.com/moov-io/base/log"
	"github.com/stretchr/testify/require"
)

func TestService_BuildIndex_CachesEachNameAcrossBatches(t *testing.T) {
	ctx := context.Background()

	provider := NewMockProvider(8)
	cache, err := newMemoryCache(100)
	require.NoError(t, err)

	svc := &service{
		logger:   log.NewTestLogger(),
		config:   Config{BatchSize: 2},
		provider: provider,
		cache:    cache,
	}

	names := []string{"Ivan Petrov", "Maria Ivanova", "Ali Hassan", "Chen Wei", "Kim Jong"}
	ids := []string{"1", "2", "3", "4", "5"}
	require.NoError(t, svc.BuildIndex(ctx, names, ids))

	want, err := provider.Embed(ctx, names)
	require.NoError(t, err)

	for i, name := range names {
		got, ok := cache.Get(ctx, name)
		require.True(t, ok, name)
		require.Equal(t, want[i], got, "cached embedding for %q", name)
	}
}

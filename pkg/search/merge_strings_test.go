// Copyright The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package search

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMergeStrings(t *testing.T) {
	t.Run("dedups case-insensitively and keeps the first value", func(t *testing.T) {
		got := mergeStrings([]string{"Alpha", "beta"}, []string{"ALPHA", "Beta", "gamma"})
		require.Equal(t, []string{"Alpha", "beta", "gamma"}, got)
	})

	t.Run("empty inputs", func(t *testing.T) {
		require.Empty(t, mergeStrings())
		require.Empty(t, mergeStrings(nil, []string{}))
	})
}

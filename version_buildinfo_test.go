// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package watchman

import (
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVersionFromBuildInfo(t *testing.T) {
	tests := []struct {
		name     string
		info     *debug.BuildInfo
		expected string
	}{
		{
			name:     "nil",
			info:     nil,
			expected: "",
		},
		{
			name: "main module with a version",
			info: &debug.BuildInfo{
				Main: debug.Module{Path: modulePath, Version: "v1.4.1"},
			},
			expected: "v1.4.1",
		},
		{
			name: "main module with a pseudo-version",
			info: &debug.BuildInfo{
				Main: debug.Module{Path: modulePath, Version: "v1.4.2-0.20261208120000-a2877aa3b1c2+dirty"},
			},
			expected: "v1.4.2-0.20261208120000-a2877aa3b1c2+dirty",
		},
		{
			name: "devel (go run)",
			info: &debug.BuildInfo{
				Main: debug.Module{Path: modulePath, Version: "(devel)"},
			},
			expected: "",
		},
		{
			name: "dependency of another module",
			info: &debug.BuildInfo{
				Main: debug.Module{Path: "example.com/app", Version: "(devel)"},
				Deps: []*debug.Module{
					{Path: "github.com/moov-io/base", Version: "v0.60.0"},
					{Path: modulePath, Version: "v1.4.1"},
				},
			},
			expected: "v1.4.1",
		},
		{
			name: "dependency replaced with another version",
			info: &debug.BuildInfo{
				Main: debug.Module{Path: "example.com/app", Version: "(devel)"},
				Deps: []*debug.Module{
					{Path: modulePath, Version: "v1.4.1", Replace: &debug.Module{Path: modulePath, Version: "v1.4.2"}},
				},
			},
			expected: "v1.4.2",
		},
		{
			name: "dependency replaced with a local path",
			info: &debug.BuildInfo{
				Main: debug.Module{Path: "example.com/app", Version: "(devel)"},
				Deps: []*debug.Module{
					{Path: modulePath, Version: "v1.4.1", Replace: &debug.Module{Path: "../watchman"}},
				},
			},
			expected: "",
		},
		{
			name: "another module without watchman",
			info: &debug.BuildInfo{
				Main: debug.Module{Path: "example.com/app", Version: "v1.0.0"},
			},
			expected: "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, versionFromBuildInfo(tc.info))
		})
	}
}

func TestResolveVersion(t *testing.T) {
	info := &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v1.4.1"}}

	t.Run("ldflags version wins", func(t *testing.T) {
		require.Equal(t, "v9.9.9", resolveVersion("v9.9.9", info))
	})
	t.Run("build info when empty", func(t *testing.T) {
		require.Equal(t, "v1.4.1", resolveVersion("", info))
	})
	t.Run("empty without build info", func(t *testing.T) {
		require.Equal(t, "", resolveVersion("", nil))
	})
}

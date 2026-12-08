package watchman

import (
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVersionFromBuildInfo(t *testing.T) {
	setting := func(key, value string) debug.BuildSetting {
		return debug.BuildSetting{Key: key, Value: value}
	}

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
			name: "devel with a git commit",
			info: &debug.BuildInfo{
				Main:     debug.Module{Path: modulePath, Version: "(devel)"},
				Settings: []debug.BuildSetting{setting("vcs.revision", "a2877aa3b1c2d4e5f6071829304a5b6c7d8e9f01"), setting("vcs.modified", "false")},
			},
			expected: "dev-a2877aa",
		},
		{
			name: "devel with a modified git commit",
			info: &debug.BuildInfo{
				Main:     debug.Module{Path: modulePath, Version: "(devel)"},
				Settings: []debug.BuildSetting{setting("vcs.revision", "a2877aa3b1c2d4e5f6071829304a5b6c7d8e9f01"), setting("vcs.modified", "true")},
			},
			expected: "dev-a2877aa-dirty",
		},
		{
			name: "devel without a git commit (go run)",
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
				Main:     debug.Module{Path: "example.com/app", Version: "v1.0.0"},
				Settings: []debug.BuildSetting{setting("vcs.revision", "a2877aa3b1c2d4e5f6071829304a5b6c7d8e9f01")},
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

// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package watchman

import "runtime/debug"

const modulePath = "github.com/moov-io/watchman"

// When a build does not set Version with ldflags, such as go build, go install,
// or an import from another module, read the version from the Go build info.
func init() {
	info, _ := debug.ReadBuildInfo()
	Version = resolveVersion(Version, info)
}

// resolveVersion keeps a version that ldflags set. Otherwise it reads the version
// from the build info. It returns an empty string when the build info has no version,
// such as with go run.
func resolveVersion(current string, info *debug.BuildInfo) string {
	if current != "" {
		return current
	}
	return versionFromBuildInfo(info)
}

// versionFromBuildInfo returns the version of the Watchman module. The Go tool sets
// the version of the main module from the git tag or commit when it builds in a git
// clone. Without a tag the version is a pseudo-version such as
// v0.0.0-20261208155055-a2877aa301e8, with +dirty for uncommitted changes.
// go run and builds without git information have the version "(devel)".
func versionFromBuildInfo(info *debug.BuildInfo) string {
	if info == nil {
		return ""
	}

	if info.Main.Path == modulePath {
		if info.Main.Replace != nil {
			return usableVersion(info.Main.Replace.Version)
		}
		return usableVersion(info.Main.Version)
	}

	for _, dep := range info.Deps {
		if dep.Path == modulePath {
			// A replace directive changes the module that is built. A local path has no version.
			if dep.Replace != nil {
				return usableVersion(dep.Replace.Version)
			}
			return usableVersion(dep.Version)
		}
	}
	return ""
}

func usableVersion(v string) string {
	if v == "(devel)" {
		return ""
	}
	return v
}

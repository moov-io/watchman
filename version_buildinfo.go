// Copyright 2022 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package watchman

import (
	"runtime/debug"
	"strings"
)

const modulePath = "github.com/moov-io/watchman"

// When a build does not set Version with ldflags, such as go build, go install,
// or an import from another module, read the version from the Go build info.
func init() {
	if Version != "" {
		return
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		Version = versionFromBuildInfo(info)
	}
}

// versionFromBuildInfo returns the module version, or a dev version made from the
// git commit when the build has no module version. It returns an empty string
// when the build info has neither, such as with go run.
func versionFromBuildInfo(info *debug.BuildInfo) string {
	if info == nil {
		return ""
	}

	if info.Main.Path == modulePath {
		if v := usableVersion(info.Main.Version); v != "" {
			return v
		}
		return versionFromRevision(info)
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

// versionFromRevision matches the dev-<commit> version that the makefile sets.
func versionFromRevision(info *debug.BuildInfo) string {
	var revision string
	var modified bool
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			modified = strings.EqualFold(setting.Value, "true")
		}
	}
	if revision == "" {
		return ""
	}
	if len(revision) > 7 {
		revision = revision[:7]
	}

	out := "dev-" + revision
	if modified {
		out += "-dirty"
	}
	return out
}

/*
Copyright The ILM Authors.

SPDX-License-Identifier: Apache-2.0
*/

// Package version reports the CLI client version (ldflags-injected via
// internal/buildinfo) and checks an operator/platform version against the
// embedded BOM-supported range.
package version

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"slices"

	"github.com/OmniTrustILM/operator/pkg/bom"

	"github.com/OmniTrustILM/cli/internal/buildinfo"
)

// GitVersion, GitCommit, and BuildDate shadow the buildinfo package-level vars
// so that tests can mutate them without modifying the ldflags target, and so
// that the version package is self-contained at call sites. They are resolved
// lazily in Client() via resolvedBuildVars() so that the fallback order is
// always: (1) ldflags, (2) VCS build settings from runtime/debug, (3) static
// defaults. Tests may override these vars directly.
var (
	GitVersion = buildinfo.GitVersion
	GitCommit  = buildinfo.GitCommit
	BuildDate  = buildinfo.BuildDate
)

// orDefault returns s if non-empty, otherwise fallback.
func orDefault(s, fallback string) string {
	if s != "" {
		return s
	}
	return fallback
}

// applyDebugBuildInfo fills any empty build vars from runtime/debug.ReadBuildInfo.
func applyDebugBuildInfo(ver, commit, date string) (string, string, string) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ver, commit, date
	}
	if ver == "" && info.Main.Version != "" && info.Main.Version != "(devel)" {
		ver = info.Main.Version
	}
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			if commit == "" && s.Value != "" {
				commit = s.Value
			}
		case "vcs.time":
			if date == "" && s.Value != "" {
				date = s.Value
			}
		}
	}
	return ver, commit, date
}

// resolvedBuildVars returns the effective GitVersion/GitCommit/BuildDate
// following the priority: (1) package-level vars (ldflags or test overrides),
// (2) VCS settings from runtime/debug.ReadBuildInfo(), (3) static defaults.
func resolvedBuildVars() (ver, commit, date string) {
	ver, commit, date = GitVersion, GitCommit, BuildDate

	// Only consult debug.ReadBuildInfo when at least one var is still empty;
	// if ldflags injected everything we avoid the ReadBuildInfo call entirely.
	if ver == "" || commit == "" || date == "" {
		ver, commit, date = applyDebugBuildInfo(ver, commit, date)
	}

	// Static defaults as final fallback.
	ver = orDefault(ver, "dev")
	commit = orDefault(commit, "none")
	date = orDefault(date, "unknown")
	return ver, commit, date
}

// Info captures the version surface the `version` command renders.
type Info struct {
	ClientVersion string `json:"clientVersion"`
	GitCommit     string `json:"gitCommit"`
	BuildDate     string `json:"buildDate"`
	GoVersion     string `json:"goVersion"`
	Platform      string `json:"platform"`

	// OperatorVersion and PlatformVersions are filled at runtime from the cluster
	// (see the version command's fillClusterVersions); they are empty when no
	// cluster is reachable or none is running.
	OperatorVersion  string   `json:"operatorVersion,omitempty"`
	PlatformVersions []string `json:"platformVersions,omitempty"`
}

// Client returns the client-side build info.
func Client() Info {
	ver, commit, date := resolvedBuildVars()
	return Info{
		ClientVersion: ver,
		GitCommit:     commit,
		BuildDate:     date,
		GoVersion:     runtime.Version(),
		Platform:      runtime.GOOS + "/" + runtime.GOARCH,
	}
}

// CompatResult reports whether an operator/platform version is within the
// CLI's supported range.
type CompatResult struct {
	Supported         bool     `json:"supported"`
	Preview           bool     `json:"preview,omitempty"`
	Requested         string   `json:"requested"`
	SupportedVersions []string `json:"supportedVersions"`
	Message           string   `json:"message"`
}

// CheckOperator validates a platform version against the embedded BOM. It only
// reports; whether an unsupported version is fatal is the caller's decision.
func CheckOperator(ver string) CompatResult {
	requested := ver
	if requested == "" {
		requested = bom.DefaultVersion
	}
	return checkVersion(requested, bom.SupportedVersions(), bom.AllVersions())
}

// checkVersion reports whether requested is released, a preview (in all but not released) or
// unknown. Only released versions are upgrade targets by default.
func checkVersion(requested string, released, all []string) CompatResult {
	res := CompatResult{
		Supported:         slices.Contains(released, requested),
		Requested:         requested,
		SupportedVersions: released,
	}
	switch {
	case res.Supported:
		res.Message = fmt.Sprintf("%s is supported by this CLI build", requested)
	case slices.Contains(all, requested):
		res.Preview = true
		res.Message = fmt.Sprintf("%s is a preview version", requested)
	default:
		res.Message = fmt.Sprintf("%s is outside the supported range %v", requested, released)
	}
	return res
}

// SupportedVersions returns the BOM-supported version list.
func SupportedVersions() []string { return bom.SupportedVersions() }

// Default returns the BOM's default platform version.
func Default() string { return bom.DefaultVersion }

// CompatFromList is a pure membership check: it reports whether ver appears in
// the supported list. Callers that already hold the list (e.g. an offline
// snapshot replay) use this instead of CheckOperator so no BOM lookup occurs.
// Returns (true, "") when ver is in supported; (false, message) otherwise.
// If supported is empty the result is (false, "") — unknown, not unsupported.
func CompatFromList(ver string, supported []string) (ok bool, msg string) {
	if len(supported) == 0 {
		return false, ""
	}
	for _, s := range supported {
		if s == ver {
			return true, ""
		}
	}
	return false, fmt.Sprintf("%s is not in the supported set %v", ver, supported)
}

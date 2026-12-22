/*
Copyright The ILM Authors.

SPDX-License-Identifier: Apache-2.0
*/

package version

import (
	"runtime"
	"slices"
	"testing"

	"github.com/OmniTrustILM/operator/pkg/bom"
	"github.com/stretchr/testify/assert"
)

func TestClient_PopulatesRuntimeFields(t *testing.T) {
	i := Client()
	assert.Equal(t, runtime.Version(), i.GoVersion)
	assert.Equal(t, runtime.GOOS+"/"+runtime.GOARCH, i.Platform)
	assert.NotEmpty(t, i.ClientVersion) // "dev" when ldflags unset
}

func TestClient_UsesLdflagsWhenSet(t *testing.T) {
	// Must NOT run in parallel: mutates the GitVersion package-level var.
	old := GitVersion
	t.Cleanup(func() { GitVersion = old })
	GitVersion = "v1.2.3"
	assert.Equal(t, "v1.2.3", Client().ClientVersion)
}

func TestDefaultMatchesBOM(t *testing.T) {
	assert.Equal(t, bom.DefaultVersion, Default())
}

func TestSupportedVersionsMatchesBOM(t *testing.T) {
	assert.ElementsMatch(t, bom.SupportedVersions(), SupportedVersions())
}

func TestCheckOperator(t *testing.T) {
	tests := []struct {
		name      string
		version   string
		wantOK    bool
		wantInMsg string
	}{
		{"supported default", bom.DefaultVersion, true, "supported"},
		{"empty treated as default", "", true, "supported"},
		{"out of range", "0.0.1-unknown", false, "outside the supported range"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := CheckOperator(tt.version)
			assert.Equal(t, tt.wantOK, r.Supported)
			assert.False(t, r.Preview)
			assert.Contains(t, r.Message, tt.wantInMsg)
			assert.NotContains(t, r.Message, "warning", "callers decide whether an unsupported version is fatal")
			assert.ElementsMatch(t, bom.SupportedVersions(), r.SupportedVersions)
		})
	}
}

func TestCheckOperator_BundleVersions(t *testing.T) {
	released := bom.SupportedVersions()
	for _, v := range bom.AllVersions() {
		t.Run(v, func(t *testing.T) {
			result := CheckOperator(v)
			wantSupported := slices.Contains(released, v)
			assert.Equal(t, wantSupported, result.Supported)
			assert.Equal(t, !wantSupported, result.Preview)
			assert.Equal(t, released, result.SupportedVersions)
			if !wantSupported {
				assert.Contains(t, result.Message, "preview")
				assert.NotContains(t, result.Message, "warning")
			}
		})
	}
}

// The pinned operator may carry no preview, so this uses versions of its own.
func TestCheckVersion_TellsPreviewFromUnknown(t *testing.T) {
	const released, preview = "1.1.0", "1.2.0"
	supported := []string{released}
	for _, tt := range []struct {
		version            string
		supported, preview bool
		message            string
	}{
		{released, true, false, "supported by this CLI build"},
		{preview, false, true, "preview"},
		{"1.3.0", false, false, "outside the supported range"},
	} {
		t.Run(tt.version, func(t *testing.T) {
			r := checkVersion(tt.version, supported, []string{released, preview})
			assert.Equal(t, tt.supported, r.Supported)
			assert.Equal(t, tt.preview, r.Preview)
			assert.Contains(t, r.Message, tt.message)
			assert.Equal(t, supported, r.SupportedVersions, "a preview is never advertised")
		})
	}
}

/*
Copyright The ILM Authors.

SPDX-License-Identifier: Apache-2.0
*/

package platform

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/OmniTrustILM/cli/internal/version"

	otilmv1alpha1 "github.com/OmniTrustILM/operator/api/v1alpha1"
	"github.com/OmniTrustILM/operator/pkg/bom"
)

func platformWithVersion(observed, spec string) *otilmv1alpha1.Platform {
	return &otilmv1alpha1.Platform{
		TypeMeta:   metav1.TypeMeta{APIVersion: platformAPIGroup, Kind: platformKind},
		ObjectMeta: metav1.ObjectMeta{Name: platformName, Namespace: platformName},
		Spec: otilmv1alpha1.PlatformSpec{
			Version:        spec,
			DeletionPolicy: otilmv1alpha1.PlatformDeletionPolicyRetain,
		},
		Status: otilmv1alpha1.PlatformStatus{ObservedVersion: observed},
	}
}

func TestUpgrade_ForwardSucceeds(t *testing.T) {
	released := bom.SupportedVersions()
	require.GreaterOrEqual(t, len(released), 2)
	from, to := released[len(released)-2], released[len(released)-1]
	p := platformWithVersion(from, from)
	o, out := newFakeOptions(t, p)

	cmd := NewUpgradeCommand(o)
	cmd.SetArgs([]string{platformName, "-n", platformName, platformFlagTo, to})
	cmd.SetContext(context.Background())
	cmd.SetOut(out)
	cmd.SetErr(out)
	require.NoError(t, cmd.Execute())

	cl, err := o.Factory.Client()
	require.NoError(t, err)
	got, err := cl.GetPlatform(context.Background(), platformName, platformName)
	require.NoError(t, err)
	assert.Equal(t, to, got.Spec.Version)
}

func TestUpgrade_RejectsDowngrade(t *testing.T) {
	p := platformWithVersion(platformVer2180, platformVer2180)
	o, out := newFakeOptions(t, p)
	cmd := NewUpgradeCommand(o)
	cmd.SetArgs([]string{platformName, "-n", platformName, platformFlagTo, platformVer2170})
	cmd.SetContext(context.Background())
	cmd.SetOut(out)
	cmd.SetErr(out)
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), errNoDowngrade)
}

func TestUpgrade_AckFlagsSetManagedAcknowledged(t *testing.T) {
	p := platformWithVersion(platformVer2170, platformVer2170)
	p.Spec.Database.Mode = modeManaged
	p.Spec.Database.Managed = &otilmv1alpha1.ManagedDatabaseSpec{}
	p.Spec.Messaging.Mode = modeManaged
	p.Spec.Messaging.Managed = &otilmv1alpha1.ManagedMessagingSpec{}
	p.Spec.Keycloak = &otilmv1alpha1.KeycloakSpec{Mode: modeManaged, Managed: &otilmv1alpha1.ManagedKeycloakSpec{}}
	o, out := newFakeOptions(t, p)

	cmd := NewUpgradeCommand(o)
	cmd.SetArgs([]string{platformName, "-n", platformName, platformFlagTo, platformVer2180, "--ack-database", "--ack-messaging", "--ack-keycloak"})
	cmd.SetContext(context.Background())
	cmd.SetOut(out)
	cmd.SetErr(out)
	require.NoError(t, cmd.Execute())

	cl, _ := o.Factory.Client()
	got, _ := cl.GetPlatform(context.Background(), platformName, platformName)
	assert.True(t, got.Spec.Database.Managed.UpgradeAcknowledged)
	assert.True(t, got.Spec.Messaging.Managed.UpgradeAcknowledged)
	assert.True(t, got.Spec.Keycloak.Managed.UpgradeAcknowledged)
}

func TestUpgrade_RequiresTo(t *testing.T) {
	p := platformWithVersion(platformVer2170, platformVer2170)
	o, out := newFakeOptions(t, p)
	cmd := NewUpgradeCommand(o)
	cmd.SetArgs([]string{platformName, "-n", platformName})
	cmd.SetOut(out)
	cmd.SetErr(out)
	assert.Error(t, cmd.Execute())
}

func TestUpgrade_DryRunDoesNotPatch(t *testing.T) {
	p := platformWithVersion(platformVer2170, platformVer2170)
	o, out := newFakeOptions(t, p)
	cmd := NewUpgradeCommand(o)
	cmd.SetArgs([]string{platformName, "-n", platformName, platformFlagTo, platformVer2180, "--dry-run"})
	cmd.SetContext(context.Background())
	cmd.SetOut(out)
	cmd.SetErr(out)
	require.NoError(t, cmd.Execute())

	cl, _ := o.Factory.Client()
	got, _ := cl.GetPlatform(context.Background(), platformName, platformName)
	assert.Equal(t, platformVer2170, got.Spec.Version, "dry-run must not patch")
	assert.Contains(t, out.String(), "would upgrade")
}

func TestUpgrade_RejectsSameVersion(t *testing.T) {
	p := platformWithVersion(platformVer2180, platformVer2180)
	o, out := newFakeOptions(t, p)
	cmd := NewUpgradeCommand(o)
	cmd.SetArgs([]string{platformName, "-n", platformName, platformFlagTo, platformVer2180})
	cmd.SetContext(context.Background())
	cmd.SetOut(out)
	cmd.SetErr(out)
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), errNoDowngrade)
}

// unsupportedVersion is a dotted-numeric version that is not in the BOM's
// supported set. It must be numerically ahead of the fixture current version
// (2.18.0) so it does not trigger the no-downgrade guard before reaching the
// compat check.
const unsupportedVersion = "99.0.0"

func TestUpgrade_RejectsUnsupportedWithoutForce(t *testing.T) {
	p := platformWithVersion(platformVer2180, platformVer2180)
	o, out := newFakeOptions(t, p)
	cmd := NewUpgradeCommand(o)
	cmd.SetArgs([]string{platformName, "-n", platformName, platformFlagTo, unsupportedVersion})
	cmd.SetContext(context.Background())
	cmd.SetOut(out)
	cmd.SetErr(out)
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "supported")
	assert.Contains(t, err.Error(), platformFlagForce, "the refusal names the override")
	assert.NotContains(t, err.Error(), "warning", "a refusal is not a warning")
	assert.Equal(t, 1, strings.Count(err.Error(), version.Default()), "the supported versions are listed once")

	// Spec.Version must NOT have been mutated.
	cl, _ := o.Factory.Client()
	got, _ := cl.GetPlatform(context.Background(), platformName, platformName)
	assert.Equal(t, platformVer2180, got.Spec.Version, "unsupported target without --force must not patch")
}

func TestUpgrade_UnsupportedWithForceSucceeds(t *testing.T) {
	p := platformWithVersion(platformVer2180, platformVer2180)
	o, out := newFakeOptions(t, p)
	cmd := NewUpgradeCommand(o)
	cmd.SetArgs([]string{platformName, "-n", platformName, platformFlagTo, unsupportedVersion, platformFlagForce})
	cmd.SetContext(context.Background())
	cmd.SetOut(out)
	cmd.SetErr(out)
	require.NoError(t, cmd.Execute())

	// Version must have been patched.
	cl, _ := o.Factory.Client()
	got, _ := cl.GetPlatform(context.Background(), platformName, platformName)
	assert.Equal(t, unsupportedVersion, got.Spec.Version)

	// A warning must have been written to ErrOut.
	errBuf, ok := o.ErrOut.(*bytes.Buffer)
	require.True(t, ok, "ErrOut must be *bytes.Buffer in tests")
	assert.Contains(t, errBuf.String(), "warning")
}

func TestUpgrade_DowngradeWithForceStillRejected(t *testing.T) {
	p := platformWithVersion(platformVer2180, platformVer2180)
	o, out := newFakeOptions(t, p)
	cmd := NewUpgradeCommand(o)
	cmd.SetArgs([]string{platformName, "-n", platformName, platformFlagTo, platformVer2170, platformFlagForce})
	cmd.SetContext(context.Background())
	cmd.SetOut(out)
	cmd.SetErr(out)
	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), errNoDowngrade)

	// Spec.Version must NOT have been mutated.
	cl, _ := o.Factory.Client()
	got, _ := cl.GetPlatform(context.Background(), platformName, platformName)
	assert.Equal(t, platformVer2180, got.Spec.Version, "--force must not override the no-downgrade guard")
}

func TestUpgrade_PreviewRequiresForce(t *testing.T) {
	released := bom.SupportedVersions()
	preview := bom.NewestVersion()
	if slices.Contains(released, preview) {
		t.Skip("the pinned operator has no upcoming preview")
	}
	current := released[len(released)-1]
	for _, tt := range []struct {
		name        string
		flags       []string
		wantVersion string
	}{
		{"refuse", nil, current},
		{"force", []string{platformFlagForce}, preview},
		{"forced dry run", []string{platformFlagForce, "--dry-run"}, current},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, out := newFakeOptions(t, platformWithVersion(current, current))
			cmd := NewUpgradeCommand(o)
			cmd.SetArgs(append([]string{platformName, "-n", platformName, platformFlagTo, preview}, tt.flags...))
			cmd.SetOut(out)
			cmd.SetErr(out)
			err := cmd.ExecuteContext(context.Background())
			errBuf, ok := o.ErrOut.(*bytes.Buffer)
			require.True(t, ok)
			stderr := errBuf.String()
			var message string
			if len(tt.flags) == 0 {
				require.Error(t, err)
				assert.Empty(t, stderr)
				message = err.Error()
			} else {
				require.NoError(t, err)
				assert.Contains(t, stderr, "warning")
				message = stderr
			}
			assert.Contains(t, message, preview)
			assert.Contains(t, message, "preview")
			assert.Contains(t, message, platformFlagForce)
			assert.Equal(t, 1, strings.Count(message, strings.Join(released, ", ")))

			cl, err := o.Factory.Client()
			require.NoError(t, err)
			got, err := cl.GetPlatform(context.Background(), platformName, platformName)
			require.NoError(t, err)
			assert.Equal(t, tt.wantVersion, got.Spec.Version)
		})
	}
}

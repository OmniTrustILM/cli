/*
Copyright The ILM Authors.

SPDX-License-Identifier: Apache-2.0
*/

package cli

import (
	"testing"

	"github.com/stretchr/testify/require"
	ctrllog "sigs.k8s.io/controller-runtime/pkg/log"
)

// Without a logger, controller-runtime prints a stack trace to stderr when a
// client is created more than 30 seconds after the process started.
func TestControllerRuntimeLoggerIsSet(t *testing.T) {
	require.IsType(t, ctrllog.NullLogSink{}, ctrllog.Log.WithName("client").GetSink())
}

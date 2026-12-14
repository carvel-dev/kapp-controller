// Copyright 2024 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package cmd

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestDryRunWithoutTTYFlag(t *testing.T) {
	testCases := []struct {
		name      string
		hasDryRun bool
		args      []string
		expected  bool
	}{
		{name: "dry run with default tty", hasDryRun: true, args: []string{"--dry-run"}, expected: true},
		{name: "dry run with explicit tty", hasDryRun: true, args: []string{"--dry-run", "--tty=true"}, expected: false},
		{name: "dry run explicitly off", hasDryRun: true, args: []string{"--dry-run=false"}, expected: false},
		{name: "no dry run", hasDryRun: true, args: nil, expected: false},
		{name: "command without a dry-run flag", hasDryRun: false, args: nil, expected: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := &cobra.Command{Use: "test"}
			cmd.Flags().Bool("tty", true, "")
			if tc.hasDryRun {
				cmd.Flags().Bool("dry-run", false, "")
			}
			require.NoError(t, cmd.Flags().Parse(tc.args))
			require.Equal(t, tc.expected, dryRunWithoutTTYFlag(cmd))
		})
	}
}

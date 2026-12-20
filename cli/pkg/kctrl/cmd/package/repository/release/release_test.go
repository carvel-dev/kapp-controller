// Copyright 2026 The Carvel Authors.
// SPDX-License-Identifier: Apache-2.0

package release

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBundleTag(t *testing.T) {
	for _, tc := range []struct {
		version string
		tag     string
		want    string
	}{
		{"1.0.0", "", "1.0.0"},
		{"1.0.0-rc.1", "", "1.0.0-rc.1"},
		{"2.6.0-0+git.a65d891", "", "2.6.0-0_git.a65d891"},
		{"2.6.0-0+git.a65d891", "release", "release"},
	} {
		o := ReleaseOptions{pkgRepoVersion: tc.version, tag: tc.tag}
		require.Equal(t, tc.want, o.bundleTag(), "version %q, tag %q", tc.version, tc.tag)
		require.Equal(t, tc.version, o.pkgRepoVersion)
	}
}

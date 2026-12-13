// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"testing"
)

func TestFigmaExportCommandKeepsConfiguredBuildCurrent(t *testing.T) {
	for _, destination := range []string{"default", "relative", "absolute", "directory alias", "in-content directory alias"} {
		t.Run(destination, func(t *testing.T) {
			dir := figmaBuildProject(t)
			args := []string{"--root", dir, "export", "figma", "--json"}
			if destination == "relative" {
				args = append(args, "--out", "fg")
			}
			if destination == "absolute" {
				args = append(args, "--out", filepath.Join(dir, "fg"))
			}
			if destination == "directory alias" || destination == "in-content directory alias" {
				require.NoError(t, os.MkdirAll(filepath.Join(dir, "fg"), 0755))
				alias := filepath.Join(t.TempDir(), "destination")
				if destination == "in-content directory alias" {
					alias = filepath.Join(dir, "ds/review")
				}
				if err := os.Symlink(filepath.Join(dir, "fg"), alias); err != nil {
					t.Skipf("directory symlinks unavailable: %v", err)
				}
				args = append(args, "--out", alias)
			}
			code, stdout, stderr := run(args...)
			require.Equal(t, ExitOK, code, stdout, stderr)
			code, stdout, stderr = run("--root", dir, "build", "--platform", "design", "--check", "--json")
			require.Equal(t, ExitOK, code, stdout, stderr)
			assert.Empty(t, readBuildJSON(t, stdout).Stale)
			code, stdout, stderr = run(args...)
			require.Equal(t, ExitOK, code, stdout, stderr)
			assert.Empty(t, readBuildJSON(t, stdout).Written)
		})
	}
}

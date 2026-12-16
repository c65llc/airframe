// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/scaffold"
)

// TestInitMatchesScaffoldInit: scaffold.Init, what the app's New Project
// writes, is every file `airframe init` leaves, byte for byte.
func TestInitMatchesScaffoldInit(t *testing.T) {
	for _, profile := range scaffold.Profiles() {
		dir := filepath.Join(t.TempDir(), "p")
		code, _, stderr := run("--root", dir, "init", "--profile", profile)
		require.Equal(t, ExitOK, code, stderr)
		got := map[string][]byte{}
		require.NoError(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, _ := filepath.Rel(dir, p)
			b, err := os.ReadFile(p)
			got[filepath.ToSlash(rel)] = b
			return err
		}))
		want, err := scaffold.Init(profile)
		require.NoError(t, err)
		assert.Equal(t, want, got, profile)
	}
}

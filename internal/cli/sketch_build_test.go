// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSketchBuildCheckIncludesEveryLibraryAndManifest(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "ds"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "airframe.yaml"), []byte("version: 1\ncontent: ds\nplatforms:\n  design: {emit: sketch, options: {sketch: {projectID: sample}}}\n"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ds/color.tokens.json"), []byte(`{"ink":{"$type":"color","$value":{"colorSpace":"srgb","components":[0,0,0]},"$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`), 0644))
	code, out, stderr := run("--root", dir, "build")
	require.Equal(t, ExitOK, code, out, stderr)
	code, out, stderr = run("--root", dir, "build", "--check", "--json")
	require.Equal(t, ExitOK, code, out, stderr)
	require.Empty(t, readBuildJSON(t, out).Stale)
	archive := "ds/generated/sketch/library-base.sketch"
	require.NoError(t, os.Remove(filepath.Join(dir, archive)))
	code, out, stderr = run("--root", dir, "build", "--check", "--json")
	require.Equal(t, ExitFindings, code, out, stderr)
	assert.Contains(t, readBuildJSON(t, out).Stale, archive)
}

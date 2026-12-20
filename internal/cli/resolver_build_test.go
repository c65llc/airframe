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

func TestResolverBuildCheckIncludesReferencedSets(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "ds"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "airframe.yaml"), []byte("version: 1\ncontent: ds\nplatforms:\n  portable: {emit: resolver, out: ds/portable.resolver.json}\n"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ds/source.tokens.json"), []byte(`{"gap":{"$type":"number","$value":4,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`), 0644))
	code, stdout, stderr := run("--root", dir, "build")
	require.Equal(t, ExitOK, code, stdout, stderr)
	code, stdout, stderr = run("--root", dir, "build", "--check", "--json")
	require.Equal(t, ExitOK, code, stdout, stderr)
	require.Empty(t, readBuildJSON(t, stdout).Stale)
	set := "ds/portable.sets/base/primitive.json"
	require.NoError(t, os.Remove(filepath.Join(dir, set)))
	code, stdout, stderr = run("--root", dir, "build", "--check", "--json")
	require.Equal(t, ExitFindings, code, stdout, stderr)
	assert.Contains(t, readBuildJSON(t, stdout).Stale, set)
}

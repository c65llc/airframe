// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"testing"
)

func figmaOutputAliasFixture(t *testing.T, value string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.CopyFS(dir, MemFS{
		"airframe.yaml":                   "version: 1\ncontent: ds\nplatforms:\n  design: {emit: [figma], out: fg/}\n",
		"ds/tokens/main.tokens.json":      `{"x":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`,
		"fg/Primitives/Value.tokens.json": value,
	}))
	return dir
}

func addFigmaOutputAlias(t *testing.T, dir string) {
	t.Helper()
	if err := os.Symlink(filepath.Join("..", "fg"), filepath.Join(dir, "ds/review")); err != nil {
		t.Skipf("directory symlinks unavailable: %v", err)
	}
}

func TestLoadPreservesCanonicalFactsThroughFigmaOutputAlias(t *testing.T) {
	dir := figmaOutputAliasFixture(t, `{"y":{"$type":"number","$value":4,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"$extensions":{"com.figma.modeName":"Value"}}`)
	addFigmaOutputAlias(t, dir)
	p, findings, err := Load(os.DirFS(dir))
	require.NoError(t, err)
	require.Empty(t, findings)
	require.NotNil(t, p)
	assert.Contains(t, p.TokenFiles, "ds/review/Primitives/Value.tokens.json")
	assert.Contains(t, p.Tokens.Tokens, "y")
}

func TestLoadBaseIgnoresFigmaOutputAliasInSourceDigest(t *testing.T) {
	dir := figmaOutputAliasFixture(t, `{"y":{"$type":"number","$value":4},"$extensions":{"com.figma.modeName":"Value"}}`)
	app := MemFS{"airframe.yaml": "version: 1\n" + extendsCfg, "design-system/tokens/app.tokens.json": `{"action":{"$type":"number","$value":"{x}","$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`}
	before, findings, err := LoadWith(app, memSource{fsys: os.DirFS(dir)}, "")
	require.NoError(t, err)
	require.Empty(t, findings)
	addFigmaOutputAlias(t, dir)
	after, findings, err := LoadWith(app, memSource{fsys: os.DirFS(dir)}, "")
	require.NoError(t, err)
	require.Empty(t, findings)
	assert.Equal(t, before.TokenFiles, after.TokenFiles)
	assert.Equal(t, before.Base.Digest, after.Base.Digest)
	assert.NotContains(t, after.Sources, BasePrefix+"reef-ui/ds/review/Primitives/Value.tokens.json")
}

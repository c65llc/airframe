// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/mcp/mcpgit"
	"github.com/c65llc/airframe/internal/project"
)

type memBase struct{ fsys fs.FS }

func (m memBase) Base(e *config.Extends, _ string) (fs.FS, project.BaseInfo, []diag.Diagnostic) {
	return m.fsys, project.BaseInfo{Name: e.Name, Repo: e.Repo, Commit: e.Commit}, nil
}

func TestMCPTokenSetRefusesBase(t *testing.T) {
	old := project.DefaultBase
	project.DefaultBase = memBase{project.MemFS{
		"airframe.yaml": "version: 1\n",
		"design-system/tokens/semantic.tokens.json": `{"ink":{"$type":"color","$value":{"colorSpace":"oklch","components":[0.2,0,0]},"$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`,
	}}
	t.Cleanup(func() { project.DefaultBase = old })
	root := emptyRoot(t)
	write(t, root, "airframe.yaml", "version: 1\nextends:\n  name: reef-ui\n  repo: https://github.com/dalbrecht/reef-ui.git\n  commit: 254d15f0123456789abcdef0123456789abcdef0\n")
	require.NoError(t, os.MkdirAll(filepath.Join(root.Name(), "design-system/tokens"), 0o755))
	write(t, root, "design-system/tokens/app.tokens.json", `{
  "brand": {
    "$type": "color",
    "$value": "{ink}",
    "$extensions": {
      "com.c65llc.airframe": {
        "tier": "semantic"
      }
    }
  }
}
`)
	for _, set := range []map[string]any{{"$value": "{brand}"}, {"$description": "x"}} {
		r := callTool(t, root, Options{Git: mcpgit.Git{}}, "airframe_token_set", map[string]any{"name": "ink", "set": set})
		require.True(t, r.IsError, r.Content[0].Text)
		assert.Contains(t, r.Content[0].Text, "belongs to reef-ui")
	}
	_, err := os.Stat(filepath.Join(root.Name(), "extends"))
	assert.True(t, os.IsNotExist(err))

	// An app token edits normally against the base.
	r := callTool(t, root, Options{Git: mcpgit.Git{}}, "airframe_token_set", map[string]any{"name": "brand", "set": map[string]any{"$description": "Brand."}})
	assert.False(t, r.IsError, r.Content[0].Text)
	assert.Contains(t, read(t, root, "design-system/tokens/app.tokens.json"), "Brand.")
	_, err = os.Stat(filepath.Join(root.Name(), "extends"))
	assert.True(t, os.IsNotExist(err))
}

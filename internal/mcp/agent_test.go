// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// memFiles is testdata/<name> as the page holds it.
func memFiles(t *testing.T, name string) map[string]string {
	t.Helper()
	dir := filepath.Join("..", "..", "testdata", name)
	out := map[string]string{}
	require.NoError(t, fs.WalkDir(os.DirFS(dir), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(p)))
		out[p] = string(data)
		return err
	}))
	return out
}

func agentCall(t *testing.T, files map[string]string, name string, args any) AgentResult {
	t.Helper()
	raw, err := json.Marshal(args)
	require.NoError(t, err)
	r, err := AgentCall(files, name, raw)
	require.NoError(t, err)
	return r
}

func TestAgentToolsMatchTheServerLessDiff(t *testing.T) {
	c := AgentTools()
	assert.Equal(t, UntrustedDataRule, c.FenceRule)
	assert.Contains(t, c.Instructions, "proposals")
	var names []string
	for _, tl := range c.Tools {
		names = append(names, tl.Name)
		assert.NotEmpty(t, tl.InputSchema)
	}
	assert.NotContains(t, names, "airframe_diff")
	assert.Len(t, names, len(tools)-1)
	i := slices.IndexFunc(c.Tools, func(tl AgentTool) bool { return tl.Name == "airframe_token_set" })
	require.GreaterOrEqual(t, i, 0)
	assert.True(t, c.Tools[i].Writes)
}

func TestAgentCallReadsAndChangesNothing(t *testing.T) {
	files := memFiles(t, "minimal")
	r := agentCall(t, files, "airframe_show", map[string]any{"name": "accent"})
	assert.False(t, r.IsError, "%v", r.Content)
	assert.Empty(t, r.Changes)
	require.NotEmpty(t, r.Content)
	assert.True(t, strings.HasPrefix(r.Content[0].Text, "<untrusted-data"), "project text is fenced")
}

func TestAgentCallReturnsWritesAsChangesWithoutTouchingTheFiles(t *testing.T) {
	files := memFiles(t, "minimal")
	was := maps.Clone(files)
	r := agentCall(t, files, "airframe_token_set", map[string]any{"name": "accent", "set": map[string]any{"$description": "The brand's accent."}})
	assert.False(t, r.IsError, "%v", r.Content)
	var source string
	for p, text := range r.Changes {
		require.NotNil(t, text)
		if strings.HasSuffix(p, ".tokens.json") {
			source = *text
		}
	}
	assert.Contains(t, source, "The brand's accent.")
	assert.Equal(t, was, files, "the caller's files are left as they were")
	// The call is audit-logged as the MCP server logs one.
	assert.Contains(t, r.Audit, "tool=airframe_token_set class=write")
	assert.Contains(t, r.Audit, "outcome=ok")
}

func TestAgentCallNamesTheOutputsItRegenerated(t *testing.T) {
	files := memFiles(t, "demo")
	// An output the page left out (one over 1 MiB) is rebuilt as a new file.
	delete(files, "web/src/generated/tokens.css")
	r := agentCall(t, files, "airframe_token_set", map[string]any{"name": "accent", "set": map[string]any{"$description": "The brand's accent."}})
	require.False(t, r.IsError, "%v", r.Content)
	assert.Contains(t, r.Generated, "web/src/generated/tokens.css")
	for _, p := range r.Generated {
		assert.Contains(t, r.Changes, p)
	}
	for p := range r.Changes {
		if strings.HasSuffix(p, ".tokens.json") {
			assert.NotContains(t, r.Generated, p, "a source is not an output")
		}
	}
}

func TestAgentCallPreviewWritesNothing(t *testing.T) {
	files := memFiles(t, "minimal")
	r := agentCall(t, files, "airframe_token_set", map[string]any{"name": "accent", "set": map[string]any{"$description": "x"}, "preview": true})
	assert.False(t, r.IsError)
	assert.Empty(t, r.Changes)
}

func TestAgentCallReportsToolErrorsAsResults(t *testing.T) {
	files := memFiles(t, "minimal")
	r := agentCall(t, files, "airframe_show", map[string]any{"name": "no-such-token"})
	assert.True(t, r.IsError)
	assert.Empty(t, r.Changes)
	r = agentCall(t, files, "airframe_show", map[string]any{"bogus": 1})
	assert.True(t, r.IsError)
}

func TestAgentCallRefusesUnknownAndLeftOutTools(t *testing.T) {
	_, err := AgentCall(nil, "airframe_nope", nil)
	require.Error(t, err)
	_, err = AgentCall(nil, "airframe_diff", nil)
	require.Error(t, err)
}

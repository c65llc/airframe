// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func figmaDiffFiles(t *testing.T) map[string]string {
	t.Helper()
	files := figmaAgentFiles()
	exported, err := AgentCall(files, "airframe_figma_export", json.RawMessage(`{}`))
	require.NoError(t, err)
	require.False(t, exported.IsError, exported.Content)
	var output struct{ Files map[string]string }
	require.NoError(t, json.Unmarshal([]byte(unfence(t, structResult(t, exported), "json")), &output))
	for name, text := range output.Files {
		files[strings.Replace(name, "fg/", "ds/native/", 1)] = text
	}
	return files
}

func TestFigmaDiffAgentUsesNativeSnapshotAndReportsChangesWithoutWrites(t *testing.T) {
	files := figmaDiffFiles(t)
	files["airframe.yaml"] += "figma:\n  snapshot: ds/native\n  platform: design\n"
	call := func(args string) importer.FigmaDriftReport {
		t.Helper()
		result, err := AgentCall(files, "airframe_figma_diff", json.RawMessage(args))
		require.NoError(t, err)
		require.False(t, result.IsError, result.Content)
		require.Empty(t, result.Changes)
		assert.Contains(t, result.Audit, "tool=airframe_figma_diff class=read")
		assert.Equal(t, UntrustedDataRule, result.Content[1].Text)
		var output struct {
			Version int `json:"version"`
			importer.FigmaDriftReport
		}
		require.NoError(t, json.Unmarshal([]byte(unfence(t, structResult(t, result), "json")), &output))
		assert.Equal(t, 1, output.Version)
		return output.FigmaDriftReport
	}
	baseline := call(`{}`)
	assert.Equal(t, "ds/native", baseline.Snapshot)
	assert.Equal(t, 1, baseline.Compared)
	assert.Empty(t, baseline.Differences)
	name := "ds/native/Primitives/Value.tokens.json"
	var mode map[string]any
	require.NoError(t, json.Unmarshal([]byte(files[name]), &mode))
	mode["n"].(map[string]any)["$value"] = 2.0
	data, err := json.Marshal(mode)
	require.NoError(t, err)
	files[name] = string(data)
	drift := call(`{"snapshot":"ds/native/","platform":"design"}`)
	require.Len(t, drift.Differences, 1)
	assert.Equal(t, "n", drift.Differences[0].Token)
	assert.Equal(t, "changed", drift.Differences[0].Kind)
	assert.Equal(t, name, drift.Differences[0].File)
}

func TestFigmaDiffReadOnlyWireAndExplicitSnapshotUnderContent(t *testing.T) {
	root := emptyRoot(t)
	for name, text := range figmaDiffFiles(t) {
		require.NoError(t, root.MkdirAll(filepath.Dir(name), 0755))
		write(t, root, name, text)
	}
	before := snapshot(t, root)
	messages, log := serve(t, root, Options{ReadOnly: true, OfflineBase: project.Vendored{}}, initLine, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"airframe_figma_diff","arguments":{"snapshot":"ds/native"}}}`)
	require.Len(t, messages, 2)
	require.Nil(t, messages[1].Error)
	var response result
	require.NoError(t, json.Unmarshal(messages[1].Result, &response))
	assert.False(t, response.IsError, response.Content)
	assert.Contains(t, unfence(t, response, "json"), `"snapshot": "ds/native"`)
	assert.Contains(t, log, "tool=airframe_figma_diff class=read")
	assert.Equal(t, before, snapshot(t, root))
}

func TestFigmaDiffRefusesInvalidArgumentsAndUnavailableSnapshot(t *testing.T) {
	files := figmaDiffFiles(t)
	for _, args := range []string{`{"snapshott":"ds/native"}`, `{"snapshot":"../outside"}`, `{"snapshot":"/outside"}`, `{"snapshot":"."}`, `{"snapshot":"ds/missing"}`, `{"snapshot":"ds/native","platform":"unknown"}`, `{}`} {
		result, err := AgentCall(files, "airframe_figma_diff", json.RawMessage(args))
		require.NoError(t, err, args)
		assert.True(t, result.IsError, args)
		assert.Empty(t, result.Changes, args)
		assert.Contains(t, result.Audit, "outcome=error", args)
	}
}

func TestFigmaDiffRefusesInvalidProjectAndPreservesReadCause(t *testing.T) {
	for _, files := range []map[string]string{nil, {"airframe.yaml": "version: 1\ncontent: ../outside\n"}} {
		result, err := AgentCall(files, "airframe_figma_diff", json.RawMessage(`{"snapshot":"ds/native"}`))
		require.NoError(t, err)
		require.True(t, result.IsError)
		assert.Contains(t, result.Content[0].Text, "project cannot be compared")
		assert.Empty(t, result.Changes)
	}
	cause := errors.New("external project read failure")
	for args, message := range map[string]string{
		`{}`:                            "set figma.snapshot",
		`{"snapshot":"missing-folder"}`: "cannot compare the Figma snapshot",
	} {
		result, err := AgentCall(figmaAgentFiles(), "airframe_figma_diff", json.RawMessage(args))
		require.NoError(t, err)
		require.True(t, result.IsError)
		assert.Contains(t, result.Content[0].Text, message)
	}
	reader := &failingFigmaImportFS{FS: figmaAgentFiles(), failAt: 1, cause: cause}
	_, err := figmaDiff(&server{fsys: reader}, json.RawMessage(`{"snapshot":"ds/native"}`))
	require.ErrorIs(t, err, cause)
	assert.Contains(t, public(err, nil), "cannot read the project for Figma drift")
	assert.NotContains(t, public(err, nil), cause.Error())
}

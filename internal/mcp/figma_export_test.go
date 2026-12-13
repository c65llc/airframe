// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func figmaAgentFiles() project.MemFS {
	return project.MemFS{
		"airframe.yaml":              "version: 1\ncontent: ds\nplatforms:\n  design: {emit: [figma, css], out: {figma: fg/, css: css/tokens.css}}\n",
		"ds/tokens/main.tokens.json": `{"n":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"ease":{"$type":"cubicBezier","$value":[0,0,1,1],"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`,
	}
}

func TestFigmaExportAgentReturnsNativeFilesAndSkipReasonsWithoutWrites(t *testing.T) {
	files := figmaAgentFiles()
	result, err := AgentCall(files, "airframe_figma_export", json.RawMessage(`{}`))
	require.NoError(t, err)
	require.False(t, result.IsError, result.Content)
	require.Empty(t, result.Changes)
	assert.Contains(t, result.Audit, "tool=airframe_figma_export class=read")
	require.Len(t, result.Content, 2)
	assert.Contains(t, result.Content[0].Text, "<untrusted-data")
	assert.Equal(t, UntrustedDataRule, result.Content[1].Text)
	var report struct {
		Version     int
		Files       map[string]string
		Diagnostics []diag.Diagnostic
		Projections []emit.FigmaProjection
	}
	// Read the wire report through the existing fence helper as a caller does.
	payload := unfence(t, structResult(t, result), "json")
	require.NoError(t, json.Unmarshal([]byte(payload), &report))
	assert.Equal(t, 1, report.Version)
	assert.Contains(t, report.Files, "fg/Primitives/Value.tokens.json")
	assert.Contains(t, report.Files, "fg/IMPORT.md")
	assert.NotContains(t, report.Files, "css/tokens.css")
	require.Len(t, report.Diagnostics, 1)
	assert.Equal(t, "ease", report.Diagnostics[0].Path)
	assert.Equal(t, "emit-type-unsupported", report.Diagnostics[0].Rule)
	require.NotNil(t, report.Projections)
	assert.Empty(t, report.Projections)
}

func structResult(t *testing.T, r AgentResult) result {
	t.Helper()
	var wire result
	require.NoError(t, json.Unmarshal(encodeJSON(r), &wire))
	return wire
}

func TestFigmaExportReadOnlyWireIsAuditedAndDoesNotWrite(t *testing.T) {
	root := emptyRoot(t)
	for name, text := range figmaAgentFiles() {
		require.NoError(t, root.MkdirAll(filepath.Dir(name), 0755))
		write(t, root, name, text)
	}
	before := snapshot(t, root)
	messages, log := serve(t, root, Options{ReadOnly: true}, initLine, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"airframe_figma_export","arguments":{}}}`)
	require.Len(t, messages, 2)
	require.Nil(t, messages[1].Error)
	var response result
	require.NoError(t, json.Unmarshal(messages[1].Result, &response))
	require.False(t, response.IsError, response.Content)
	unfence(t, response, "json")
	assert.Contains(t, log, "tool=airframe_figma_export class=read")
	assert.Equal(t, before, snapshot(t, root))
}

func TestFigmaExportRequiresAnUnambiguousConfiguredPlatform(t *testing.T) {
	files := figmaAgentFiles()
	files["airframe.yaml"] += "  second: {emit: [figma], out: other/}\n"
	r, err := AgentCall(files, "airframe_figma_export", json.RawMessage(`{}`))
	require.NoError(t, err)
	require.True(t, r.IsError)
	assert.Contains(t, r.Content[0].Text, "pass platform")
	r, err = AgentCall(files, "airframe_figma_export", json.RawMessage(`{"platform":"second"}`))
	require.NoError(t, err)
	require.False(t, r.IsError, r.Content)
	assert.Contains(t, r.Content[0].Text, "other/Primitives/Value.tokens.json")
	assert.NotContains(t, r.Content[0].Text, "fg/Primitives")
	for _, raw := range []string{`{"platform":"missing"}`, `{"unexpected":true}`} {
		r, err = AgentCall(files, "airframe_figma_export", json.RawMessage(raw))
		require.NoError(t, err)
		require.True(t, r.IsError)
		require.Empty(t, r.Changes)
	}
}

func TestFigmaExportDefaultProjectionAndErrorRefusal(t *testing.T) {
	files := figmaAgentFiles()
	files["airframe.yaml"] = "version: 1\ncontent: ds\nplatforms:\n  web: {emit: [css]}\n"
	r, err := AgentCall(files, "airframe_figma_export", json.RawMessage(`{}`))
	require.NoError(t, err)
	require.False(t, r.IsError, r.Content)
	assert.Contains(t, r.Content[0].Text, "Primitives/Value.tokens.json")
	for _, config := range []string{"version: nope", "version: 1\ncontent: ds\nplatforms:\n  design: {emit: [figma], options: {modeLimit: 0}}\n"} {
		files["airframe.yaml"] = config
		r, err = AgentCall(files, "airframe_figma_export", json.RawMessage(`{}`))
		require.NoError(t, err)
		require.True(t, r.IsError)
		require.Empty(t, r.Changes)
		assert.NotContains(t, r.Content[0].Text, "tokens.json")
		assert.Contains(t, r.Audit, "outcome=error")
	}
}

func TestFigmaExportPreservesPlatformTokenFilters(t *testing.T) {
	files := figmaAgentFiles()
	files["airframe.yaml"] = "version: 1\ncontent: ds\nplatforms:\n  design: {emit: [figma], out: fg/, tokens: {include: [n]}}\n"
	r, err := AgentCall(files, "airframe_figma_export", json.RawMessage(`{}`))
	require.NoError(t, err)
	require.False(t, r.IsError, r.Content)
	var report struct {
		Files       map[string]string
		Diagnostics []diag.Diagnostic
	}
	require.NoError(t, json.Unmarshal([]byte(unfence(t, structResult(t, r), "json")), &report))
	require.Contains(t, report.Files, "fg/Primitives/Value.tokens.json")
	assert.NotContains(t, report.Files["fg/Primitives/Value.tokens.json"], "ease")
	assert.Empty(t, report.Diagnostics)
}

func TestFigmaExportRefusesMissingProjectAndEmitterFailure(t *testing.T) {
	r, err := AgentCall(nil, "airframe_figma_export", json.RawMessage(`{}`))
	require.NoError(t, err)
	require.True(t, r.IsError)
	require.Empty(t, r.Changes)
	files := figmaAgentFiles()
	files["airframe.yaml"] = "version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light, dark], base: light, binding: runtime, web: {attr: data-theme}}\nplatforms:\n  design: {emit: [figma], options: {modeLimit: 1}}\n"
	files["ds/tokens/main.tokens.json"] = `{"n":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"appearance:dark":2}}}}}`
	r, err = AgentCall(files, "airframe_figma_export", json.RawMessage(`{}`))
	require.NoError(t, err)
	require.True(t, r.IsError, r.Content)
	require.Empty(t, r.Changes)
	assert.Contains(t, r.Content[0].Text, "Figma export failed")
	assert.Contains(t, r.Content[0].Text, "run airframe build")
	assert.NotContains(t, r.Content[0].Text, "tokens.json")
}

func TestFigmaExportRefusesPartiallyLoadedTokenGraph(t *testing.T) {
	files := figmaAgentFiles()
	files["ds/tokens/broken.tokens.json"] = "{"
	r, err := AgentCall(files, "airframe_figma_export", json.RawMessage(`{}`))
	require.NoError(t, err)
	require.True(t, r.IsError)
	require.Empty(t, r.Changes)
	assert.Contains(t, r.Content[0].Text, "project cannot be exported")
	assert.Contains(t, r.Content[0].Text, "run airframe lint")
}

func TestFigmaExportPreservesCodeBindingsAndRestrictsFormats(t *testing.T) {
	for _, test := range []struct{ name, platforms, selection string }{
		{"mixed platform", "  design: {emit: [figma, css], out: {figma: fg/, css: css/tokens.css}}\n", ""},
		{"default projection", "  web: {emit: [css]}\n", ""},
		{"explicit selection", "  other: {emit: [figma], out: other/}\n  design: {emit: [figma, css], out: {figma: fg/, css: css/tokens.css}}\n", "design"},
		{"default name collision", "  figma: {emit: [css]}\n", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			files := figmaAgentFiles()
			files["airframe.yaml"] = "version: 1\ncontent: ds\nplatforms:\n" + test.platforms + "  apple: {emit: [swift]}\n  android: {emit: [kotlin], options: {package: com.example.tokens}}\n"
			loaded, findings, err := project.Load(files)
			require.NoError(t, err)
			require.Empty(t, findings)
			selected := config.Platform{Name: "figma", Emit: []string{"figma"}}
			for _, platform := range loaded.Config.Platforms {
				if slices.Contains(platform.Emit, "figma") && (test.selection == "" || platform.Name == test.selection) {
					selected = platform
					break
				}
			}
			expected, err := emit.Figma(loaded, selected)
			require.NoError(t, err)
			args, err := json.Marshal(map[string]string{"platform": test.selection})
			require.NoError(t, err)
			result, err := AgentCall(files, "airframe_figma_export", args)
			require.NoError(t, err)
			require.False(t, result.IsError, result.Content)
			require.Empty(t, result.Changes)
			var report struct {
				Files       map[string]string
				Diagnostics []diag.Diagnostic
			}
			require.NoError(t, json.Unmarshal([]byte(unfence(t, structResult(t, result), "json")), &report))
			require.Len(t, report.Files, len(expected))
			for name, data := range expected {
				assert.Equal(t, string(data), report.Files[name], name)
			}
			for name, text := range report.Files {
				if strings.HasSuffix(name, ".json") {
					assert.Contains(t, text, `"WEB": "var(--n)"`)
					assert.Contains(t, text, `"iOS": "DesignTokens.n"`)
					assert.Contains(t, text, `"ANDROID": "DesignTokens.n"`)
				}
			}
			require.Len(t, report.Diagnostics, 1)
			assert.Equal(t, "emit-type-unsupported", report.Diagnostics[0].Rule)
		})
	}
}

func TestFigmaExportAgentReportsTheSameNativeProjections(t *testing.T) {
	files := figmaAgentFiles()
	files["ds/tokens/main.tokens.json"] = `{"space":{"$type":"dimension","$value":{"value":0.5,"unit":"rem"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`
	before := files["ds/tokens/main.tokens.json"]
	result, err := AgentCall(files, "airframe_figma_export", json.RawMessage(`{}`))
	require.NoError(t, err)
	require.False(t, result.IsError, result.Content)
	require.Empty(t, result.Changes)
	var report struct {
		Projections json.RawMessage `json:"projections"`
	}
	payload := unfence(t, structResult(t, result), "json")
	require.NoError(t, json.Unmarshal([]byte(payload), &report))
	require.NotEmpty(t, report.Projections)
	p, findings, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, findings)
	expected, err := emit.ReportFigma(p, p.Config.Platforms[0])
	require.NoError(t, err)
	data, err := json.Marshal(expected)
	require.NoError(t, err)
	assert.JSONEq(t, string(data), string(report.Projections))
	assert.Equal(t, before, files["ds/tokens/main.tokens.json"])
}

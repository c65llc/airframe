// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type buildJSONDocument struct {
	Version  int               `json:"version"`
	Check    bool              `json:"check"`
	ExitCode int               `json:"exitCode"`
	Written  []string          `json:"written"`
	Removed  []string          `json:"removed"`
	Stale    []string          `json:"stale"`
	Errors   []diag.Diagnostic `json:"errors"`
	Warnings []diag.Diagnostic `json:"warnings"`
	Failures []string          `json:"failures"`
}

func readBuildJSON(t *testing.T, stdout string) buildJSONDocument {
	t.Helper()
	var result buildJSONDocument
	decoder := json.NewDecoder(strings.NewReader(stdout))
	require.NoError(t, decoder.Decode(&result), stdout)
	var trailing any
	require.ErrorIs(t, decoder.Decode(&trailing), io.EOF, "stdout contains only one report")
	assert.Equal(t, 1, result.Version)
	assert.NotNil(t, result.Written)
	assert.NotNil(t, result.Removed)
	assert.NotNil(t, result.Stale)
	assert.NotNil(t, result.Errors)
	assert.NotNil(t, result.Warnings)
	assert.NotNil(t, result.Failures)
	return result
}
func figmaBuildProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeApp(t, dir, map[string]string{
		"airframe.yaml":                   "version: 1\ncontent: ds\nplatforms:\n  design: {emit: [figma], out: fg/}\n  web: {emit: [css], out: css/tokens.css}\n",
		"ds/tokens/primitive.tokens.json": `{"n":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"ease":{"$type":"cubicBezier","$value":[0,0,1,1],"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`,
	})
	return dir
}
func TestBuildJSONPreservesFigmaSkipReasons(t *testing.T) {
	textDir, jsonDir := figmaBuildProject(t), figmaBuildProject(t)
	code, _, textErrors := run("--root", textDir, "build")
	require.Equal(t, ExitOK, code, textErrors)
	code, stdout, stderr := run("--root", jsonDir, "build", "--json")
	require.Equal(t, ExitOK, code, stderr)
	require.Empty(t, stderr)
	result := readBuildJSON(t, stdout)
	assert.Equal(t, code, result.ExitCode)
	assert.Equal(t, []string{"css/tokens.css", "fg/IMPORT.md", "fg/Primitives/Value.tokens.json"}, result.Written)
	require.Len(t, result.Warnings, 1)
	assert.Equal(t, "emit-type-unsupported", result.Warnings[0].Rule)
	assert.Equal(t, "ease", result.Warnings[0].Path)
	assert.Contains(t, textErrors, result.Warnings[0].Message)
	assert.Empty(t, result.Errors)
	assert.Empty(t, result.Failures)
}
func TestBuildJSONCheckAndUnchangedBuild(t *testing.T) {
	dir := figmaBuildProject(t)
	code, stdout, stderr := run("--root", dir, "build", "--json", "--check", "--platform", "design")
	require.Equal(t, ExitFindings, code, stderr)
	result := readBuildJSON(t, stdout)
	assert.True(t, result.Check)
	assert.Equal(t, code, result.ExitCode)
	assert.Equal(t, []string{"fg/IMPORT.md", "fg/Primitives/Value.tokens.json"}, result.Stale)
	assert.Empty(t, result.Written)
	assert.NoDirExists(t, filepath.Join(dir, "fg"))
	code, stdout, stderr = run("--root", dir, "build", "--json", "--platform", "design")
	require.Equal(t, ExitOK, code, stderr)
	assert.Len(t, readBuildJSON(t, stdout).Written, 2)
	code, first, stderr := run("--root", dir, "build", "--json", "--platform", "design")
	require.Equal(t, ExitOK, code, stderr)
	assert.Empty(t, readBuildJSON(t, first).Written)
	code, second, stderr := run("--root", dir, "build", "--json", "--platform", "design")
	require.Equal(t, ExitOK, code, stderr)
	assert.Equal(t, first, second, "an unchanged build report is deterministic")
}
func TestBuildJSONReportsLoadAndEmitterErrors(t *testing.T) {
	code, stdout, stderr := run("--root", t.TempDir(), "build", "--json")
	require.Equal(t, ExitFindings, code, stderr)
	result := readBuildJSON(t, stdout)
	assert.NotEmpty(t, result.Errors)
	assert.Empty(t, result.Written)
	dir := figmaBuildProject(t)
	writeApp(t, dir, map[string]string{
		"airframe.yaml":                   "version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light, dark], base: light, binding: runtime, web: {attr: data-theme}}\nplatforms:\n  design: {emit: [figma], out: fg/, options: {modeLimit: 1}}\n  web: {emit: [css], out: css/tokens.css}\n",
		"ds/tokens/primitive.tokens.json": `{"n":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"appearance:dark":2}}}}}`,
	})
	code, stdout, stderr = run("--root", dir, "build", "--json")
	require.Equal(t, ExitFindings, code, stderr)
	result = readBuildJSON(t, stdout)
	assert.NotEmpty(t, result.Errors)
	assert.Equal(t, []string{"css/tokens.css"}, result.Written, "another format still builds after Figma fails: %s", stdout)
	assert.NoDirExists(t, filepath.Join(dir, "fg"))
}
func TestBuildJSONReportsIOFailure(t *testing.T) {
	dir := figmaBuildProject(t)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "css/tokens.css"), 0o755))
	code, stdout, stderr := run("--root", dir, "build", "--json")
	require.Equal(t, ExitUsage, code, stderr)
	result := readBuildJSON(t, stdout)
	require.NotEmpty(t, result.Failures)
	assert.Contains(t, result.Failures[0], "tokens.css")
	assert.Contains(t, result.Failures[0], "retry")
	assert.Equal(t, ExitUsage, result.ExitCode)
}
func TestBuildJSONReportsRemovedColorsets(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.CopyFS(dir, os.DirFS("../../testdata/apple")))
	code, _, stderr := run("--root", dir, "build")
	require.Equal(t, ExitOK, code, stderr)
	for _, file := range []string{"primitive", "semantic"} {
		name := filepath.Join(dir, "design-system/tokens", file+".tokens.json")
		data, err := os.ReadFile(name)
		require.NoError(t, err)
		data = []byte(strings.NewReplacer(`"vivid":`, `"brilliant":`, "{vivid}", "{brilliant}").Replace(string(data)))
		require.NoError(t, os.WriteFile(name, data, 0o644))
	}
	previousRemove := removeStale
	t.Cleanup(func() { removeStale = previousRemove })
	removeStale = func(*os.Root, string, []string) error { return fs.ErrPermission }
	code, stdout, stderr := run("--root", dir, "build", "--json")
	require.Equal(t, ExitUsage, code, stderr)
	failed := readBuildJSON(t, stdout)
	require.Len(t, failed.Failures, 2)
	assert.Contains(t, failed.Failures[0], "permission denied")
	assert.Contains(t, failed.Failures[0], "delete it by hand")
	assert.Empty(t, failed.Removed, "failed cleanup is never reported as removed")
	removeStale = previousRemove
	code, stdout, stderr = run("--root", dir, "build", "--json")
	require.Equal(t, ExitOK, code, stderr)
	result := readBuildJSON(t, stdout)
	assert.Equal(t, []string{"ios/notes/Assets.xcassets/Tokens/Vivid.colorset", "ios/tasks/Assets.xcassets/Tokens/Vivid.colorset"}, result.Removed)
}

type failedBuildOutput struct{}

func (failedBuildOutput) Write([]byte) (int, error) { return 0, errors.New("closed output") }
func TestBuildJSONFailedReportWriteExitsWithIOError(t *testing.T) {
	var stderr bytes.Buffer
	code := Main([]string{"--root", figmaBuildProject(t), "build", "--json"}, nil, failedBuildOutput{}, &stderr)
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr.String(), "closed output")
}

func TestBuildJSONPreservesProjectLoadWarnings(t *testing.T) {
	fixture := newExtendsFixture(t)
	t.Setenv("AIRFRAME_EXTENDS_DIR", localBase(t))
	writeApp(t, fixture.dir, map[string]string{
		"design-system/tokens/app.tokens.json": `{"chart-1":{"$type":"color","$value":{"colorSpace":"srgb","components":[0.2,0.3,0.4]},"$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`,
	})
	code, stdout, stderr := run("--root", fixture.dir, "build", "--json")
	require.Equal(t, ExitOK, code, stdout+stderr)
	require.Empty(t, stderr, "load warnings belong to the structured report")
	result := readBuildJSON(t, stdout)
	for _, rule := range []string{"extends-local", "override-unused"} {
		count := 0
		for _, warning := range result.Warnings {
			if warning.Rule == rule {
				count++
			}
		}
		assert.Equal(t, 1, count, rule)
	}
	code, _, stderr = run("--root", fixture.dir, "build")
	require.Equal(t, ExitOK, code, stderr)
	assert.Equal(t, 1, strings.Count(stderr, "extends-local"))
	assert.Equal(t, 1, strings.Count(stderr, "override-unused"))
	writeApp(t, fixture.dir, map[string]string{"design-system/tokens/app.tokens.json": "{"})
	code, stdout, stderr = run("--root", fixture.dir, "build", "--json")
	require.Equal(t, ExitFindings, code, stdout+stderr)
	require.Empty(t, stderr)
	result = readBuildJSON(t, stdout)
	assert.NotEmpty(t, result.Errors)
	assert.Contains(t, stdout, `"rule": "extends-local"`)
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/c65llc/airframe/internal/importer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaDiffReportsSameSnapshotAcrossFormats(t *testing.T) {
	dir := figmaBuildProject(t)
	code, _, stderr := run("--root", dir, "export", "figma")
	require.Equal(t, ExitOK, code, stderr)
	code, stdout, stderr := run("--root", dir, "figma", "diff", "--snapshot", "fg", "--format", "json")
	require.Equal(t, ExitOK, code, stderr)
	var report struct {
		Version int `json:"version"`
		importer.FigmaDriftReport
	}
	require.NoError(t, json.Unmarshal([]byte(stdout), &report))
	assert.Equal(t, 1, report.Version)
	assert.Equal(t, "fg", report.Snapshot)
	assert.Equal(t, 1, report.Compared)
	assert.NotNil(t, report.Differences)
	assert.Empty(t, report.Differences)

	file := filepath.Join(dir, "fg", "Primitives", "Value.tokens.json")
	data, err := os.ReadFile(file)
	require.NoError(t, err)
	var mode map[string]any
	require.NoError(t, json.Unmarshal(data, &mode))
	mode["n"].(map[string]any)["$value"] = 2.0
	data, err = json.Marshal(mode)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(file, data, 0644))
	for _, format := range []string{"text", "md", "json"} {
		code, stdout, stderr = run("--root", dir, "figma", "diff", "--snapshot", "fg", "--format", format)
		require.Equal(t, ExitFindings, code, stderr)
		assert.Contains(t, stdout, "changed")
		assert.Contains(t, stdout, "base")
		assert.Contains(t, stdout, "fg/Primitives/Value.tokens.json")
		if format == "json" {
			require.NoError(t, json.Unmarshal([]byte(stdout), &report))
			require.Len(t, report.Differences, 1)
			assert.Equal(t, "n", report.Differences[0].Token)
		}
	}
	unchanged, err := os.ReadFile(file)
	require.NoError(t, err)
	assert.Equal(t, data, unchanged, "diff is read-only")
}

func TestFigmaDiffUsesConfiguredSnapshotAndExplicitNativeOverride(t *testing.T) {
	dir := figmaBuildProject(t)
	code, _, stderr := run("--root", dir, "export", "figma")
	require.Equal(t, ExitOK, code, stderr)
	data, err := os.ReadFile(filepath.Join(dir, "fg/Primitives/Value.tokens.json"))
	require.NoError(t, err)
	writeApp(t, dir, map[string]string{
		"ds/compare/Primitives/Value.tokens.json": string(data),
		"airframe.yaml": "version: 1\ncontent: ds\nplatforms:\n  design: {emit: [figma], out: fg/}\n  other: {emit: [figma], out: other/}\nfigma:\n  snapshot: fg\n  platform: design\n",
	})
	code, stdout, stderr := run("--root", dir, "figma", "diff", "--snapshot", "ds/compare", "--platform", "design")
	require.Equal(t, ExitOK, code, stdout+stderr)
	assert.Contains(t, stdout, "ds/compare")
	writeApp(t, dir, map[string]string{"airframe.yaml": "version: 1\ncontent: ds\nplatforms:\n  design: {emit: [figma], out: fg/}\n  other: {emit: [figma], out: other/}\nfigma:\n  snapshot: ds/compare\n  platform: design\n"})
	code, stdout, stderr = run("--root", dir, "figma", "diff")
	require.Equal(t, ExitOK, code, stdout+stderr)
	assert.Contains(t, stdout, "ds/compare")
}

func TestFigmaDiffRefusesInvalidInputAndNeverFetchesBase(t *testing.T) {
	dir := figmaBuildProject(t)
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "figma.snapshot"},
		{[]string{"--snapshot", "../other"}, "project-relative"},
		{[]string{"--snapshot", "missing"}, "missing"},
		{[]string{"--snapshot", "fg", "--platform", "web"}, "does not emit figma"},
		{[]string{"--format", "html"}, "unknown format"},
		{[]string{"extra"}, "takes no arguments"},
	} {
		code, stdout, stderr := run(append([]string{"--root", dir, "figma", "diff"}, tc.args...)...)
		assert.Equal(t, ExitUsage, code, stdout+stderr)
		assert.Contains(t, stderr, tc.want)
		assert.Empty(t, stdout)
	}
	f := newExtendsFixture(t)
	code, stdout, stderr := run("--root", f.dir, "figma", "diff", "--snapshot", "snapshot")
	require.Equal(t, ExitUsage, code, stdout+stderr)
	assert.Contains(t, stderr, "extends-unavailable")
}

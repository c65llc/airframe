// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"encoding/json"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"testing"
)

func TestFigmaExportCommandWritesOnlyNativeFilesAndSameDiagnostics(t *testing.T) {
	dir := figmaBuildProject(t)
	code, stdout, stderr := run("--root", dir, "export", "figma", "--json")
	require.Equal(t, ExitOK, code, stderr)
	require.Empty(t, stderr)
	result := readBuildJSON(t, stdout)
	assert.Equal(t, []string{"fg/IMPORT.md", "fg/Primitives/Value.tokens.json"}, result.Written)
	require.Len(t, result.Warnings, 1)
	assert.Equal(t, "ease", result.Warnings[0].Path)
	assert.NoDirExists(t, filepath.Join(dir, "css"))
	data, err := os.ReadFile(filepath.Join(dir, "fg/Primitives/Value.tokens.json"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "var(--n)")
	code, stdout, stderr = run("--root", figmaBuildProject(t), "export", "figma")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, stdout, "wrote fg/IMPORT.md")
	assert.Contains(t, stderr, result.Warnings[0].Message)
	code, stdout, stderr = run("--root", dir, "export", "figma", "--json")
	require.Equal(t, ExitOK, code, stderr)
	assert.Empty(t, readBuildJSON(t, stdout).Written)
}

func TestFigmaExportCommandUsesExplicitFolderAndPreservesUnrelatedFiles(t *testing.T) {
	for _, absolute := range []bool{false, true} {
		t.Run(map[bool]string{false: "relative", true: "absolute"}[absolute], func(t *testing.T) {
			dir := figmaBuildProject(t)
			out := "review/figma"
			destination := filepath.Join(dir, out)
			if absolute {
				destination = t.TempDir()
				out = destination
			}
			require.NoError(t, os.MkdirAll(destination, 0755))
			require.NoError(t, os.WriteFile(filepath.Join(destination, "notes.txt"), []byte("keep"), 0644))
			code, stdout, stderr := run("--root", dir, "export", "figma", "--platform", "design", "--out", out, "--json")
			require.Equal(t, ExitOK, code, stderr)
			assert.Len(t, readBuildJSON(t, stdout).Written, 2)
			assert.FileExists(t, filepath.Join(destination, "Primitives/Value.tokens.json"))
			assert.FileExists(t, filepath.Join(destination, "notes.txt"))
			assert.NoDirExists(t, filepath.Join(dir, "fg"))
		})
	}
}

func TestFigmaExportCommandRequiresUnambiguousConfiguredPlatform(t *testing.T) {
	dir := figmaBuildProject(t)
	for _, name := range []string{"unknown", "web"} {
		code, _, stderr := run("--root", dir, "export", "figma", "--platform", name)
		assert.Equal(t, ExitUsage, code)
		assert.Contains(t, stderr, "does not emit figma")
	}
	writeApp(t, dir, map[string]string{"airframe.yaml": "version: 1\ncontent: ds\nplatforms:\n  first: {emit: [figma], out: first/}\n  second: {emit: [figma], out: second/, tokens: {include: [n]}}\n"})
	code, _, stderr := run("--root", dir, "export", "figma")
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr, "--platform")
	code, stdout, stderr := run("--root", dir, "export", "figma", "--platform", "second", "--json")
	require.Equal(t, ExitOK, code, stderr)
	assert.Empty(t, readBuildJSON(t, stdout).Warnings)
	assert.NoDirExists(t, filepath.Join(dir, "first"))
}

func TestFigmaExportCommandDefaultsAndFailures(t *testing.T) {
	dir := figmaBuildProject(t)
	writeApp(t, dir, map[string]string{"airframe.yaml": "version: 1\ncontent: ds\nplatforms:\n  web: {emit: [css], out: css/tokens.css}\n"})
	code, stdout, stderr := run("--root", dir, "export", "figma", "--json")
	require.Equal(t, ExitOK, code, stderr)
	assert.Len(t, readBuildJSON(t, stdout).Written, 2)
	assert.FileExists(t, filepath.Join(dir, "ds/generated/figma/IMPORT.md"))
	code, stdout, stderr = run("--root", dir, "export", "figma", "--json")
	require.Equal(t, ExitOK, code, stderr)
	assert.Empty(t, readBuildJSON(t, stdout).Written, "default exports remain usable on reload")
	code, stdout, stderr = run("--root", t.TempDir(), "export", "figma", "--json")
	assert.Equal(t, ExitFindings, code, stderr)
	assert.NotEmpty(t, readBuildJSON(t, stdout).Errors)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "blocked"), []byte("file"), 0644))
	code, stdout, stderr = run("--root", dir, "export", "figma", "--out", "blocked", "--json")
	assert.Equal(t, ExitUsage, code, stdout, stderr)
	result := readBuildJSON(t, stdout)
	require.NotEmpty(t, result.Failures)
	assert.Contains(t, result.Failures[0], "retry")
}

func TestFigmaExportCommandNeverFetchesMissingBase(t *testing.T) {
	f := newExtendsFixture(t)
	code, stdout, stderr := run("--root", f.dir, "export", "figma", "--json")
	require.Equal(t, ExitFindings, code, stderr)
	result := readBuildJSON(t, stdout)
	require.NotEmpty(t, result.Errors)
	assert.Contains(t, stdout, "extends-unavailable")
	assert.Empty(t, result.Written)
	// An explicit fetch populates the cache; export then reads the resolved base.
	code, _, stderr = run("--root", f.dir, "extends", "fetch")
	require.Equal(t, ExitOK, code, stderr)
	code, stdout, stderr = run("--root", f.dir, "export", "figma", "--json")
	require.Equal(t, ExitOK, code, stderr)
	assert.NotEmpty(t, readBuildJSON(t, stdout).Written)
}

func TestFigmaExportCommandRejectsEmitterFailureBeforeCreatingDestination(t *testing.T) {
	dir := figmaBuildProject(t)
	writeApp(t, dir, map[string]string{
		"airframe.yaml":                   "version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light, dark], base: light, binding: runtime, web: {attr: data-theme}}\nplatforms:\n  design: {emit: [figma], out: fg/, options: {modeLimit: 1}}\n",
		"ds/tokens/primitive.tokens.json": `{"n":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"appearance:dark":2}}}}}`,
	})
	code, stdout, stderr := run("--root", dir, "export", "figma", "--out", "review", "--json")
	require.Equal(t, ExitFindings, code, stderr)
	assert.NotEmpty(t, readBuildJSON(t, stdout).Errors)
	assert.NoDirExists(t, filepath.Join(dir, "review"))
}

func TestFigmaExportCommandRejectsExtraArguments(t *testing.T) {
	code, _, stderr := run("export", "figma", "extra")
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr, "takes no arguments")
}

func TestFigmaExportCommandCustomFolderUnderContentRemainsUsable(t *testing.T) {
	dir := figmaBuildProject(t)
	code, stdout, stderr := run("--root", dir, "export", "figma", "--out", "ds/review/figma", "--json")
	require.Equal(t, ExitOK, code, stderr)
	assert.Len(t, readBuildJSON(t, stdout).Written, 2)
	code, stdout, stderr = run("--root", dir, "export", "figma", "--out", "ds/review/figma", "--json")
	require.Equal(t, ExitOK, code, stdout, stderr)
	assert.Empty(t, readBuildJSON(t, stdout).Written)
}

func TestFigmaExportCommandRefusesAuthoredSourceCollisions(t *testing.T) {
	for _, kind := range []string{"configured", "explicit", "directory alias"} {
		t.Run(kind, func(t *testing.T) {
			dir := t.TempDir()
			source := `{"n":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`
			writeApp(t, dir, map[string]string{
				"airframe.yaml":                          "version: 1\ncontent: ds\nplatforms:\n  design: {emit: [figma], out: ds/native/}\n",
				"ds/native/Primitives/Value.tokens.json": source,
			})
			args := []string{"--root", dir, "export", "figma", "--json"}
			if kind == "explicit" {
				args = append(args, "--out", "ds/native")
			}
			if kind == "directory alias" {
				alias := filepath.Join(t.TempDir(), "destination")
				if err := os.Symlink(filepath.Join(dir, "ds/native"), alias); err != nil {
					t.Skipf("directory symlinks unavailable: %v", err)
				}
				args = append(args, "--out", alias)
			}
			code, stdout, stderr := run(args...)
			require.Equal(t, ExitUsage, code, stdout, stderr)
			result := readBuildJSON(t, stdout)
			assert.Empty(t, result.Written)
			require.NotEmpty(t, result.Failures)
			assert.Contains(t, result.Failures[0], "source")
			assert.Contains(t, result.Failures[0], "choose another")
			data, err := os.ReadFile(filepath.Join(dir, "ds/native/Primitives/Value.tokens.json"))
			require.NoError(t, err)
			assert.Equal(t, source, string(data))
			assert.NoFileExists(t, filepath.Join(dir, "ds/native/IMPORT.md"))
		})
	}
}

func TestFigmaExportCommandReportsSameProjectionsAsJSONAndText(t *testing.T) {
	input := `{"space":{"$type":"dimension","$value":{"value":0.5,"unit":"rem"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`
	roots := []string{figmaBuildProject(t), figmaBuildProject(t)}
	for _, root := range roots {
		writeApp(t, root, map[string]string{"ds/tokens/primitive.tokens.json": input})
	}
	code, stdout, stderr := run("--root", roots[0], "export", "figma", "--json")
	require.Equal(t, ExitOK, code, stderr)
	require.Empty(t, stderr)
	var report struct {
		Projections []emit.FigmaProjection `json:"projections"`
	}
	require.NoError(t, json.Unmarshal([]byte(stdout), &report))
	require.Len(t, report.Projections, 1)
	entry := report.Projections[0]
	assert.Equal(t, "space", entry.Token)
	assert.Equal(t, "dimension-unit", entry.Reason)
	code, _, stderr = run("--root", roots[1], "export", "figma")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, stderr, entry.Token)
	assert.Contains(t, stderr, entry.Reason)
	assert.Contains(t, stderr, entry.Collection+"/"+entry.Mode)
	assert.Contains(t, stderr, entry.Message)
	assert.Contains(t, stderr, `"value":8`)
	assert.Contains(t, stderr, `"unit":"px"`)
}

func TestFigmaExportProjectionWireKeepsBuildJSONUnchanged(t *testing.T) {
	dir := figmaBuildProject(t)
	code, stdout, stderr := run("--root", dir, "export", "figma", "--json")
	require.Equal(t, ExitOK, code, stderr)
	var exported map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(stdout), &exported))
	assert.JSONEq(t, `[]`, string(exported["projections"]))
	code, stdout, stderr = run("--root", dir, "build", "--platform", "design", "--json")
	require.Equal(t, ExitOK, code, stderr)
	var built map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(stdout), &built))
	assert.NotContains(t, built, "projections")
}

func TestFigmaExportProjectionsDoNotAddStrictLintWarnings(t *testing.T) {
	dir := t.TempDir()
	writeApp(t, dir, map[string]string{
		"airframe.yaml":                   "version: 1\ncontent: ds\nplatforms:\n  design: {emit: [figma], out: fg/}\n",
		"ds/tokens/primitive.tokens.json": `{"space":{"$type":"dimension","$value":{"value":0.5,"unit":"rem"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`,
	})
	code, _, stderr := run("--root", dir, "fmt")
	require.Equal(t, ExitOK, code, stderr)
	code, _, stderr = run("--root", dir, "build")
	require.Equal(t, ExitOK, code, stderr)
	code, lintOutput, stderr := run("--root", dir, "lint", "--strict")
	require.Equal(t, ExitOK, code, lintOutput, stderr)
	code, _, stderr = run("--root", dir, "export", "figma")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, stderr, "dimension-unit")
	code, _, stderr = run("--root", dir, "lint", "--strict")
	assert.Equal(t, ExitOK, code, stderr)
}

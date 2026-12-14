// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"testing"

	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlanFigmaImportComposesNativeValuesMetadataBuildAndProof(t *testing.T) {
	files := formattedFigmaImportFiles(t)
	files["airframe.yaml"] += "modes:\n  appearance: {values: [light, dark], base: light, binding: runtime, web: {attr: data-appearance}}\n"
	original := maps.Clone(files)
	result, err := PlanFigmaImport(files, os.DirFS("../importer/testdata/figma-designer"), FigmaImportOptions{Values: importer.FigmaValueOptions{Types: map[string]importer.FigmaTypeChoice{"spacing": {Type: "dimension", Unit: "rem"}}}}, ".")
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Len(t, result.Mappings, 4)
	require.NotNil(t, result.Proof)
	assert.NotEmpty(t, result.Edit.Outputs["generated.css"])
	assert.NotEmpty(t, result.Edit.Lint)
	assert.Equal(t, original, files)
	proposed := maps.Clone(files)
	for name, data := range result.Edit.Sources {
		proposed[name] = string(data)
	}
	after, ds, err := project.Load(proposed)
	require.NoError(t, err)
	require.Empty(t, ds)
	assert.Equal(t, "Designer-authored spacing baseline.", after.Tokens.Tokens["spacing"].Description)
	assert.Equal(t, []string{"ALL_SCOPES"}, after.Tokens.Tokens["spacing"].FigmaScopes)
	assert.Contains(t, proposed["ds/tokens/main.tokens.json"], "example.custom")
}

func TestPlanFigmaImportHandlesUnchangedAndMetadataOnlyImports(t *testing.T) {
	for _, description := range []string{"Keep this", "Changed"} {
		t.Run(description, func(t *testing.T) {
			files := formattedFigmaImportFiles(t)
			native := project.MemFS{"Tokens/Value.json": `{"original":{"$type":"number","$value":1,"$description":"` + description + `"},"$extensions":{"com.figma.modeName":"Value"}}`}
			result, err := PlanFigmaImport(files, native, FigmaImportOptions{}, ".")
			require.NoError(t, err)
			assert.NotEmpty(t, result.Edit.Lint)
			assert.NotEmpty(t, result.Edit.Outputs)
			if description == "Keep this" {
				assert.Empty(t, result.Edit.Sources)
			} else {
				assert.Contains(t, string(result.Edit.Sources["ds/tokens/main.tokens.json"]), "Changed")
			}
		})
	}
}

func TestPlanFigmaImportRefusesInvalidInputAndPlatformChoices(t *testing.T) {
	for _, name := range []string{"missing project", "bad native", "missing platform", "wrong platform", "ambiguous platform"} {
		t.Run(name, func(t *testing.T) {
			files := formattedFigmaImportFiles(t)
			native := project.MemFS{"Tokens/Value.json": `{"original":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`}
			options := FigmaImportOptions{}
			switch name {
			case "missing project":
				delete(files, "airframe.yaml")
			case "bad native":
				native["Tokens/Value.json"] = "{"
			case "missing platform":
				options.Platform = "missing"
			case "wrong platform":
				options.Platform = "web"
			case "ambiguous platform":
				files["airframe.yaml"] += "  a: {emit: [figma]}\n  b: {emit: [figma]}\n"
			}
			result, err := PlanFigmaImport(files, native, options, ".")
			require.Error(t, err)
			assert.Nil(t, result)
		})
	}
}

func formattedFigmaImportFiles(t *testing.T) project.MemFS {
	t.Helper()
	files := tokenBatchFiles()
	for name, source := range files {
		data, err := format.File(name, []byte(source))
		require.NoError(t, err)
		files[name] = string(data)
	}
	return files
}

func TestPlanFigmaImportUsesConfiguredProjectionPolicy(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		t.Run(fmt.Sprint(explicit), func(t *testing.T) {
			files := formattedFigmaImportFiles(t)
			files["ds/tokens/main.tokens.json"] = `{"original":{"$type":"dimension","$value":{"value":1,"unit":"rem"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`
			files["airframe.yaml"] += "  design: {emit: [figma], out: design/a, options: {remBase: 8}}\n"
			options := FigmaImportOptions{}
			if explicit {
				files["airframe.yaml"] += "  other: {emit: [figma], out: design/b, options: {remBase: 16}}\n"
				options.Platform = "design"
			}
			for name, source := range files {
				data, err := format.File(name, []byte(source))
				require.NoError(t, err)
				files[name] = string(data)
			}
			native := project.MemFS{"Tokens/Value.json": `{"original":{"$type":"number","$value":16},"$extensions":{"com.figma.modeName":"Value"}}`}
			result, err := PlanFigmaImport(files, native, options, ".")
			require.NoError(t, err)
			for name, data := range result.Edit.Sources {
				files[name] = string(data)
			}
			after, ds, err := project.Load(files)
			require.NoError(t, err)
			require.Empty(t, ds)
			assert.Equal(t, tokens.Dim{V: 2, Unit: "rem"}, after.Tokens.Tokens["original"].Default.Lit)
		})
	}
}

func TestPlanFigmaImportRefusesInvalidMetadataAndFinalLint(t *testing.T) {
	for _, issue := range []string{"scope", "mode metadata conflict", "unformatted source"} {
		t.Run(issue, func(t *testing.T) {
			files := formattedFigmaImportFiles(t)
			native := project.MemFS{"Tokens/Value.json": `{"original":{"$type":"number","$value":2,"$extensions":{"com.figma.scopes":["INVALID"]}},"$extensions":{"com.figma.modeName":"Value"}}`}
			switch issue {
			case "mode metadata conflict":
				files["airframe.yaml"] += "modes:\n  appearance: {values: [light, dark], base: light, binding: runtime, web: {attr: data-appearance}}\n"
				native = project.MemFS{"Appearance/light.json": `{"original":{"$type":"number","$value":2,"$description":"One"},"$extensions":{"com.figma.modeName":"light"}}`, "Appearance/dark.json": `{"original":{"$type":"number","$value":3,"$description":"Other"},"$extensions":{"com.figma.modeName":"dark"}}`}
			case "unformatted source":
				files["ds/tokens/main.tokens.json"] = `{"original":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`
				native["Tokens/Value.json"] = `{"original":{"$type":"number","$value":1},"$extensions":{"com.figma.modeName":"Value"}}`
			}
			before := maps.Clone(files)
			result, err := PlanFigmaImport(files, native, FigmaImportOptions{}, ".")
			require.Error(t, err)
			assert.Nil(t, result)
			assert.Equal(t, before, files)
		})
	}
}

type failingFigmaImportFS struct {
	fs.FS
	failAt, reads int
	cause         error
}

func (f *failingFigmaImportFS) Open(name string) (fs.File, error) {
	if name == "airframe.yaml" {
		f.reads++
		if f.reads == f.failAt {
			return nil, &fs.PathError{Op: "open", Path: name, Err: f.cause}
		}
	}
	return f.FS.Open(name)
}

func TestPlanFigmaImportPreservesIOFailuresThroughoutPreview(t *testing.T) {
	native := project.MemFS{"Tokens/Value.json": `{"original":{"$type":"number","$value":2,"$description":"New"},"$extensions":{"com.figma.modeName":"Value"}}`}
	cause := errors.New("test project read failure")
	// Inject failure at each successive project-config read, stopping when all
	// reads succeeded. This exercises I/O boundaries without granting any writes.
	for failAt := 1; failAt < 32; failAt++ {
		files := formattedFigmaImportFiles(t)
		before := maps.Clone(files)
		reader := &failingFigmaImportFS{FS: files, failAt: failAt, cause: cause}
		result, err := PlanFigmaImport(reader, native, FigmaImportOptions{}, ".")
		assert.Equal(t, before, files)
		if err == nil {
			require.NotNil(t, result)
			require.Greater(t, failAt, 1)
			return
		}
		require.ErrorIs(t, err, cause, "failure at read %d", failAt)
		require.Nil(t, result)
	}
	t.Fatal("preview performed unexpectedly many config reads")
}

func TestPlanFigmaImportRefusesAnInvalidOriginalProject(t *testing.T) {
	files := formattedFigmaImportFiles(t)
	files["ds/tokens/broken.tokens.json"] = `{"broken":{"$type":"number","$value":"invalid-number"}}`
	native := project.MemFS{"Tokens/Value.json": `{"original":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`}
	result, err := PlanFigmaImport(files, native, FigmaImportOptions{}, ".")
	require.ErrorContains(t, err, "original project has errors")
	assert.Nil(t, result)
}

type changingFigmaImportFS struct {
	files           project.MemFS
	changeAt, reads int
	change          func(project.MemFS)
}

func (f *changingFigmaImportFS) Open(name string) (fs.File, error) {
	if name == "airframe.yaml" {
		f.reads++
		if f.reads == f.changeAt {
			f.change(f.files)
		}
	}
	return f.files.Open(name)
}

func TestPlanFigmaImportRefusesCanonicalChangesDuringPreview(t *testing.T) {
	for _, test := range []struct {
		name        string
		at          int
		replacement string
		problem     string
	}{
		{"metadata before metadata planning", 2, `{"other":{"$type":"number","$value":5,"$description":"Changed","$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`, "value-only proposal changed canonical metadata"},
		{"metadata before final proof", 6, `{"other":{"$type":"number","$value":5,"$description":"Changed","$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`, "canonical metadata differs"},
		{"value before final proof", 6, `{"other":{"$type":"number","$value":9,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`, "shared fallback differs"},
		{"invalid source before proposal reload", 5, `{"other":{"$type":"number","$value":"bad"}}`, "proposed source cannot load"},
	} {
		t.Run(test.name, func(t *testing.T) {
			files := formattedFigmaImportFiles(t)
			files["ds/tokens/other.tokens.json"] = `{"other":{"$type":"number","$value":5,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`
			data, err := format.File("ds/tokens/other.tokens.json", []byte(files["ds/tokens/other.tokens.json"]))
			require.NoError(t, err)
			files["ds/tokens/other.tokens.json"] = string(data)
			reader := &changingFigmaImportFS{files: files, changeAt: test.at, change: func(files project.MemFS) { files["ds/tokens/other.tokens.json"] = test.replacement }}
			native := project.MemFS{"Tokens/Value.json": `{"original":{"$type":"number","$value":2,"$description":"New"},"$extensions":{"com.figma.modeName":"Value"}}`}
			result, err := PlanFigmaImport(reader, native, FigmaImportOptions{}, ".")
			require.Error(t, err)
			assert.Contains(t, err.Error(), test.problem)
			assert.Nil(t, result)
		})
	}
}

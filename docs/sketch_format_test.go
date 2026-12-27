// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package docs

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
)

const sketchFixtures = "specs/fixtures/sketch/"
const sketchPackageDigest = "c0eec578a7ece291a88aeac010fad8258c3ca3663b5e39c3c2baef8509beff6f"

func sketchSchemas(t *testing.T) map[string]*jsonschema.Schema {
	t.Helper()
	archive, err := os.ReadFile(sketchFixtures + "sketch-hq-sketch-file-format-6.5.0.tgz")
	require.NoError(t, err)
	require.Equal(t, sketchPackageDigest, fmt.Sprintf("%x", sha256.Sum256(archive)))
	zipped, err := gzip.NewReader(bytes.NewReader(archive))
	require.NoError(t, err)
	defer func() { require.NoError(t, zipped.Close()) }()
	reader := tar.NewReader(zipped)
	compiler := jsonschema.NewCompiler()
	urls := map[string]string{}
	for {
		entry, err := reader.Next()
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
		if !strings.HasSuffix(entry.Name, ".schema.json") {
			continue
		}
		name := strings.TrimSuffix(filepath.Base(entry.Name), ".schema.json")
		url := "https://unpkg.com/@sketch-hq/sketch-file-format@6.5.0/dist/" + name + ".schema.json"
		value, err := jsonschema.UnmarshalJSON(reader)
		require.NoError(t, err)
		require.NoError(t, compiler.AddResource(url, value))
		urls[name] = url
	}
	schemas := map[string]*jsonschema.Schema{}
	for _, name := range []string{"document", "page", "meta", "user"} {
		compiled, err := compiler.Compile(urls[name])
		require.NoError(t, err, name)
		schemas[name] = compiled
	}
	return schemas
}

func sketchArchive(t *testing.T, fixture string) map[string]any {
	t.Helper()
	archive, err := zip.OpenReader(sketchFixtures + fixture)
	require.NoError(t, err)
	defer func() { require.NoError(t, archive.Close()) }()
	return sketchArchiveEntries(t, &archive.Reader)
}

func sketchArchiveEntries(t *testing.T, archive *zip.Reader) map[string]any {
	t.Helper()
	entries := map[string]any{}
	for _, file := range archive.File {
		if !strings.HasSuffix(file.Name, ".json") {
			continue
		}
		require.NotContains(t, entries, file.Name)
		reader, err := file.Open()
		require.NoError(t, err)
		value, err := jsonschema.UnmarshalJSON(reader)
		require.NoError(t, reader.Close())
		require.NoError(t, err)
		entries[file.Name] = value
	}
	return entries
}

func TestSketchPortableFixturesValidateWithPublishedSchema(t *testing.T) {
	schemas := sketchSchemas(t)
	for _, fixture := range []string{"library-light.sketch", "library-dark.sketch", "document.sketch"} {
		t.Run(fixture, func(t *testing.T) {
			entries := sketchArchive(t, fixture)
			require.Len(t, entries, 4)
			for name, value := range entries {
				kind := strings.TrimSuffix(name, ".json")
				if strings.HasPrefix(kind, "pages/") {
					kind = "page"
				}
				require.Contains(t, schemas, kind)
				require.NoError(t, schemas[kind].Validate(value), name)
			}
			document := entries["document.json"].(map[string]any)
			pages := document["pages"].([]any)
			require.Len(t, pages, 1)
			ref := pages[0].(map[string]any)["_ref"].(string)
			require.Contains(t, entries, ref+".json")
		})
	}
}

func TestSketchModeResourcesRemainStableInNativeMigratedFiles(t *testing.T) {
	firstIDs := map[string]string{}
	for _, file := range []string{"library-light.sketch", "library-dark.sketch", "document.sketch", "native-197-library-light.sketch", "native-197-library-dark.sketch", "native-197-document.sketch"} {
		entries := sketchArchive(t, file)
		document := entries["document.json"].(map[string]any)
		for _, key := range []string{"sharedSwatches", "layerStyles", "layerTextStyles"} {
			objects := document[key].(map[string]any)["objects"].([]any)
			require.Len(t, objects, 1, "%s %s", file, key)
			id := objects[0].(map[string]any)["do_objectID"].(string)
			if existing, found := firstIDs[key]; found {
				assert.Equal(t, existing, id, "%s %s", file, key)
			} else {
				firstIDs[key] = id
			}
		}
		if strings.HasPrefix(file, "native-197-") {
			meta := entries["meta.json"].(map[string]any)
			assert.Equal(t, "2026.4.2", meta["appVersion"])
			assert.Equal(t, "197", fmt.Sprint(meta["version"]))
		}
	}
	assert.NotEqual(t, firstIDs["sharedSwatches"], firstIDs["layerStyles"])
	assert.NotEqual(t, firstIDs["layerStyles"], firstIDs["layerTextStyles"])
}

func TestSketchGeneratedStyleFixtureValidatesWithPublishedSchema(t *testing.T) {
	schemas := sketchSchemas(t)
	p, findings, err := project.Load(os.DirFS("../internal/emit/testdata/sketch-styles"))
	require.NoError(t, err)
	require.Empty(t, findings)
	files, diagnostics := emit.Build(p, nil)
	require.Empty(t, diagnostics)
	data := files["ds/generated/sketch/library-base.sketch"]
	require.NotEmpty(t, data)
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	for name, value := range sketchArchiveEntries(t, archive) {
		kind := strings.TrimSuffix(name, ".json")
		if strings.HasPrefix(kind, "pages/") {
			kind = "page"
		}
		require.NoError(t, schemas[kind].Validate(value), name)
	}
}

func TestSketchGeneratedAppDesignLibrariesValidateWithPublishedSchema(t *testing.T) {
	schemas := sketchSchemas(t)
	p, findings, err := project.Load(os.DirFS("../app-design"))
	require.NoError(t, err)
	require.Empty(t, findings)
	files, err := emit.Sketch(p, config.Platform{Name: "sketch", Options: map[string]any{
		"sketch": map[string]any{"projectID": "uijig.app-design"},
	}})
	require.NoError(t, err)
	count := 0
	for filename, data := range files {
		if !strings.HasSuffix(filename, ".sketch") {
			continue
		}
		archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		require.NoError(t, err)
		entries := sketchArchiveEntries(t, archive)
		require.Len(t, entries, 4)
		for name, value := range entries {
			kind := strings.TrimSuffix(name, ".json")
			if strings.HasPrefix(kind, "pages/") {
				kind = "page"
			}
			require.NoError(t, schemas[kind].Validate(value), filename, name)
		}
		count++
	}
	require.Equal(t, 2, count)
}

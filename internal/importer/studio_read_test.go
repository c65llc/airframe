// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"errors"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func TestStudioReaderPreservesSetOrderAndInheritedTypes(t *testing.T) {
	doc, err := readStudio(project.MemFS{"tokens.json": `{"second":{"$type":"number","x":{"$value":2}},"first":{"x":{"type":"number","value":1}},"$metadata":{"tokenSetOrder":["first"]}}`}, "tokens.json")
	require.NoError(t, err)
	assert.Equal(t, []string{"first", "second"}, doc.order)
	assert.Equal(t, "number", doc.sets["second"]["x"].Type)
}

func TestStudioReaderMultiFileThemesAndSourceFailures(t *testing.T) {
	doc, err := readStudio(project.MemFS{
		"export/global.json":  `{"x":{"type":"number","value":1}}`,
		"export/$themes.json": `[{"name":"light","selectedTokenSets":{"global":"enabled"}}]`,
		"export/README.md":    "ignored",
	}, "export")
	require.NoError(t, err)
	require.Len(t, doc.themes, 1)
	assert.Equal(t, "light", doc.themes[0].Name)
	_, err = readStudio(fstest.MapFS{"export/link.json": &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte("outside.json")}}, "export")
	require.ErrorContains(t, err, "symlink")
	_, err = readStudio(project.MemFS{"tokens.json": strings.Repeat(" ", 16<<20) + "{}"}, "tokens.json")
	require.ErrorContains(t, err, "16 MiB")
}

func TestStudioReaderKeepsLegacyMetadataNamesUsedAsGroups(t *testing.T) {
	doc, err := readStudio(project.MemFS{"tokens.json": `{"global":{"type":{"body":{"type":"fontSizes","value":"16px"}},"description":{"muted":{"type":"color","value":"#000"}}}}`}, "tokens.json")
	require.NoError(t, err)
	assert.Contains(t, doc.sets["global"], "type.body")
	assert.Contains(t, doc.sets["global"], "description.muted")
}

func TestStudioReaderPreservesTheSyntaxCause(t *testing.T) {
	_, err := readStudio(project.MemFS{"tokens.json": "{broken"}, "tokens.json")
	var problem *StudioError
	require.ErrorAs(t, err, &problem)
	require.NotNil(t, problem.Cause)
	assert.True(t, errors.Is(err, problem.Cause))
	assert.Contains(t, err.Error(), "fix the export and retry")
}

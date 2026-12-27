// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/require"
)

func studioReconcileFixture(t *testing.T) project.MemFS {
	t.Helper()
	files := project.MemFS{
		"airframe.yaml":                    "version: 1\nplatforms:\n  studio: {emit: [tokens-studio], out: ts/tokens.json, options: {singleFile: true}}\n",
		"design-system/tokens.tokens.json": `{"gap":{"$type":"dimension","$value":{"value":4,"unit":"px"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`,
	}
	p, findings, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, findings)
	outputs, findings := emit.Build(p, nil)
	require.Empty(t, findings)
	for name, data := range outputs {
		files[name] = string(data)
	}
	return files
}

func TestPreviewStudioReconcileIncludesBothValuesOnConflict(t *testing.T) {
	files := studioReconcileFixture(t)
	files["ts/tokens.json"] = strings.Replace(files["ts/tokens.json"], `"4px"`, `"8px"`, 1)
	files["design-system/tokens.tokens.json"] = strings.Replace(files["design-system/tokens.tokens.json"], `"value":4`, `"value":6`, 1)
	p, findings, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, findings)
	preview, err := PreviewStudioReconcile(p)
	require.NoError(t, err)
	require.Len(t, preview, 1)
	require.Len(t, preview[0].Changes, 1)
	change := preview[0].Changes[0]
	require.Equal(t, emit.StudioConflict, change.Kind)
	require.Equal(t, "gap", change.Token)
	require.Equal(t, map[string]any{"value": float64(6), "unit": "px"}, change.Source["$value"])
	require.Equal(t, map[string]any{"value": float64(8), "unit": "px"}, change.Designer["$value"])
}

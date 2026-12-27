// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"github.com/c65llc/airframe/internal/project"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func studioHashes(values map[string]string) StudioSnapshot {
	return StudioSnapshot{Out: "ts", Tokens: map[string]map[string]string{"semantic": values}, Files: map[string]string{"ts/semantic.json": "file"}, Metadata: map[string]string{"$themes": "themes"}}
}

func TestCompareStudioSnapshotsClassifiesOnlyUnreconciledDesignerChanges(t *testing.T) {
	baseline := studioHashes(map[string]string{"changed": "old", "deleted": "old", "conflict": "old", "converged": "old", "source-only": "old", "unchanged": "same"})
	source := studioHashes(map[string]string{"changed": "old", "deleted": "old", "conflict": "source", "converged": "both", "source-only": "source", "unchanged": "same", "source-added": "source"})
	design := studioHashes(map[string]string{"changed": "designer", "added": "designer", "conflict": "designer", "converged": "both", "source-only": "old", "unchanged": "same"})
	changes := CompareStudioSnapshots(baseline, source, design)
	require.Equal(t, []StudioChange{
		{Set: "semantic", Token: "added", Kind: StudioAdded},
		{Set: "semantic", Token: "changed", Kind: StudioChanged},
		{Set: "semantic", Token: "conflict", Kind: StudioConflict},
		{Set: "semantic", Token: "deleted", Kind: StudioDeleted},
	}, changes)
}

func TestCompareStudioSnapshotsDetectsConcurrentAdditionAndMetadataConflict(t *testing.T) {
	baseline := studioHashes(map[string]string{})
	source := studioHashes(map[string]string{"new": "source"})
	design := studioHashes(map[string]string{"new": "designer"})
	design.Metadata["$themes"] = "designer"
	require.Equal(t, []StudioChange{{Set: "semantic", Token: "new", Kind: StudioConflict}, {Metadata: "$themes", Kind: StudioMetadataChanged}}, CompareStudioSnapshots(baseline, source, design))
	source.Metadata["$themes"] = "source"
	require.Equal(t, []StudioChange{{Set: "semantic", Token: "new", Kind: StudioConflict}, {Metadata: "$themes", Kind: StudioConflict}}, CompareStudioSnapshots(baseline, source, design))
	source.Metadata["$themes"] = "designer"
	design.Tokens["semantic"]["new"] = "source"
	require.Empty(t, CompareStudioSnapshots(baseline, source, design))
	design.Files["ts/semantic.json"] = "formatting-only"
	require.Empty(t, CompareStudioSnapshots(baseline, source, design))
}

func studioReviewProject(t *testing.T, single bool) project.MemFS {
	t.Helper()
	output := "ts/"
	options := ""
	if single {
		output = "ts/tokens.json"
		options = ", options: {singleFile: true}"
	}
	files := project.MemFS{
		"airframe.yaml":                    "version: 1\nplatforms:\n  studio: {emit: [tokens-studio], out: " + output + options + "}\n",
		"design-system/tokens.tokens.json": `{"gap":{"$type":"dimension","$value":{"value":4,"unit":"px"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`,
	}
	built, findings := Build(loadFS(t, files), nil)
	require.Empty(t, findings)
	for name, data := range built {
		files[name] = string(data)
	}
	return files
}

func TestReviewStudioReadsCurrentSingleFileAndFolderAgainstAcceptedReceipt(t *testing.T) {
	for _, single := range []bool{false, true} {
		files := studioReviewProject(t, single)
		current := loadFS(t, files)
		review, err := ReviewStudio(current)
		require.NoError(t, err)
		require.Len(t, review, 1)
		require.Empty(t, review[0].Changes)
		name := "ts/primitive.json"
		if single {
			name = "ts/tokens.json"
		}
		require.Contains(t, files[name], `"4px"`)
		files[name] = strings.Replace(files[name], `"4px"`, `"8px"`, 1)
		review, err = ReviewStudio(loadFS(t, files))
		require.NoError(t, err)
		require.Equal(t, []StudioChange{{Set: "primitive", Token: "gap", Kind: StudioChanged}}, review[0].Changes)
		files["design-system/tokens.tokens.json"] = strings.Replace(files["design-system/tokens.tokens.json"], `"value":4`, `"value":6`, 1)
		review, err = ReviewStudio(loadFS(t, files))
		require.NoError(t, err)
		require.Equal(t, []StudioChange{{Set: "primitive", Token: "gap", Kind: StudioConflict}}, review[0].Changes)
	}
}

func TestReviewStudioDetectsRemovedAndNewSetAndRefusesMalformedOutput(t *testing.T) {
	files := studioReviewProject(t, false)
	delete(files, "ts/primitive.json")
	files["ts/extra.json"] = `{"fresh":{"$type":"number","$value":3}}`
	review, err := ReviewStudio(loadFS(t, files))
	require.NoError(t, err)
	require.Equal(t, []StudioChange{{Set: "extra", Token: "fresh", Kind: StudioAdded}, {Set: "primitive", Token: "gap", Kind: StudioDeleted}}, review[0].Changes)
	files["ts/extra.json"] = `{bad`
	_, err = ReviewStudio(loadFS(t, files))
	require.ErrorContains(t, err, "ts/extra.json")
}

func TestBuildRefusesUnreconciledDesignerChangesWithoutAdvancingReceipt(t *testing.T) {
	files := studioReviewProject(t, true)
	files["ts/tokens.json"] = strings.Replace(files["ts/tokens.json"], `"4px"`, `"8px"`, 1)
	current := loadFS(t, files)
	generated, findings := Build(current, nil)
	require.Empty(t, generated)
	require.Len(t, findings, 1)
	require.Equal(t, "tokens-studio-unreconciled", findings[0].Rule)
	require.Contains(t, findings[0].Message, "gap")
	expected, findings := BuildExpected(current, nil)
	require.Empty(t, findings)
	require.Contains(t, expected, LockFile)
	require.Contains(t, string(expected["ts/tokens.json"]), `"4px"`)
	// Advancing the source to the designer's same value has converged and
	// may generate the accepted receipt normally.
	files["design-system/tokens.tokens.json"] = strings.Replace(files["design-system/tokens.tokens.json"], `"value":4`, `"value":8`, 1)
	generated, findings = Build(loadFS(t, files), nil)
	require.Empty(t, findings)
	require.Contains(t, generated, LockFile)
}

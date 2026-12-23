// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"crypto/sha256"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStudioSnapshotRetainsFilesAndCanonicalTokenLeaves(t *testing.T) {
	files := map[string][]byte{
		"ts/primitive.json":       []byte(`{"space":{"unit":{"$type":"dimension","$value":"4px"}}}`),
		"ts/appearance/dark.json": []byte(`{"space":{"unit":{"$type":"dimension","$value":"8px"}}}`),
		"ts/$themes.json":         []byte(`[{"name":"dark","selectedTokenSets":{"appearance/dark":"enabled"}}]`),
		"ts/$metadata.json":       []byte(`{"tokenSetOrder":["primitive","appearance/dark"]}`),
	}
	snapshot, err := SnapshotTokensStudio(files, "ts", false)
	require.NoError(t, err)
	require.Equal(t, "ts", snapshot.Out)
	require.False(t, snapshot.SingleFile)
	require.Len(t, snapshot.Files, 4)
	for name, data := range files {
		require.Equal(t, fmt.Sprintf("%x", sha256.Sum256(data)), snapshot.Files[name])
	}
	require.Len(t, snapshot.Tokens, 2)
	require.Contains(t, snapshot.Tokens["primitive"], "space.unit")
	require.NotEqual(t, snapshot.Tokens["primitive"]["space.unit"], snapshot.Tokens["appearance/dark"]["space.unit"])
	require.Contains(t, snapshot.Metadata, "$themes")
	require.Contains(t, snapshot.Metadata, "$metadata")
	single := map[string][]byte{"ts/tokens.json": []byte(`{"primitive":{"space":{"unit":{"$value":"4px","$type":"dimension"}}},"appearance/dark":{"space":{"unit":{"$value":"8px","$type":"dimension"}}},"$metadata":{"tokenSetOrder":["primitive","appearance/dark"]},"$themes":[{"selectedTokenSets":{"appearance/dark":"enabled"},"name":"dark"}]}`)}
	receipt, err := SnapshotTokensStudio(single, "ts/tokens.json", true)
	require.NoError(t, err)
	require.True(t, receipt.SingleFile)
	require.Equal(t, snapshot.Tokens, receipt.Tokens)
	require.Equal(t, snapshot.Metadata, receipt.Metadata)
	require.Len(t, receipt.Files, 1)
}

func TestStudioSnapshotRefusesInvalidInputAndRecognizesLayoutMetadata(t *testing.T) {
	for _, fixture := range []struct{ file, contents string }{{"../outside.json", `{}`}, {"ts/unknown.txt", `{}`}, {"ts/base.json", `{"a":{"$value":1,"$value":2}}`}, {"ts/base.json", `[]`}, {"ts/base.json", `{"x": 42}`}} {
		_, err := SnapshotTokensStudio(map[string][]byte{fixture.file: []byte(fixture.contents)}, "ts", false)
		require.Error(t, err, fixture.file)
	}
	files := map[string][]byte{"ts/base.json": []byte("{\r\n \"space\": {\"$type\": \"number\", \"unit\": {\"$value\": 1.0}}\r\n}\r\n")}
	snapshot, err := SnapshotTokensStudio(files, "ts", false)
	require.NoError(t, err)
	require.Contains(t, snapshot.Tokens["base"], "space.unit")
	require.Contains(t, snapshot.Metadata, "base#space/$type")
	current := map[string][]byte{"ts/base.json": []byte("{\n \"space\": {\"$type\": \"number\", \"unit\": {\"$value\": 1.0}}\n}\n")}
	same, err := SnapshotTokensStudio(current, "ts", false)
	require.NoError(t, err)
	require.Equal(t, snapshot, same)
}

func TestStudioSnapshotActualEmitterProfiles(t *testing.T) {
	for _, platform := range []string{
		"studio: {emit: [tokens-studio], out: ts/}",
		"studio: {emit: [tokens-studio], out: ts/, options: {profile: penpot}}",
		"studio: {emit: [tokens-studio], out: ts/tokens.json, options: {singleFile: true}}",
	} {
		p := loadFS(t, withPlatform(t, memFS(t, appDesignDir), platform))
		var found bool
		for _, pl := range p.Config.Platforms {
			if pl.Name != "studio" {
				continue
			}
			found = true
			files, err := TokensStudio(p, pl)
			require.NoError(t, err)
			receipt, err := SnapshotTokensStudio(files, tsOutPath(p, pl), tsSingle(pl))
			require.NoError(t, err)
			require.Len(t, receipt.Files, len(files))
			require.NotEmpty(t, receipt.Tokens["semantic"])
			require.Contains(t, receipt.Metadata, "$themes")
			require.Contains(t, receipt.Metadata, "$metadata")
		}
		require.True(t, found)
	}
}

func TestStudioSnapshotRejectsWrongPathAndTokenSetShape(t *testing.T) {
	for _, fixture := range []struct {
		files  map[string][]byte
		out    string
		single bool
	}{
		{nil, "ts", false},
		{map[string][]byte{"other.json": []byte(`{}`)}, "ts/tokens.json", true},
		{map[string][]byte{"ts/tokens.json": []byte(`[]`)}, "ts/tokens.json", true},
		{map[string][]byte{"ts/tokens.json": []byte(`{"bad":1}`)}, "ts/tokens.json", true},
		{map[string][]byte{"ts/base.json": []byte(`{"$value":1}`)}, "ts", false},
		{map[string][]byte{"ts/base.json": []byte(`{"group.with.dot":{"$value":1}}`)}, "ts", false},
		{map[string][]byte{"other/base.json": []byte(`{}`)}, "ts", false},
	} {
		_, err := SnapshotTokensStudio(fixture.files, fixture.out, fixture.single)
		require.Error(t, err)
	}
}

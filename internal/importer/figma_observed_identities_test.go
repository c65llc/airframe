// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaObservedIdentitiesUseSealedNativeRecords(t *testing.T) {
	_, before := draftProject(t, `{}`)
	values, err := importer.PlanFigmaValues(os.DirFS("testdata/figma-designer"), before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	for i := range values.Mappings {
		values.Mappings[i].VariableID = "invented"
	}
	original := []byte(`{"version":1,"files":{"foreign":{"variables":{"foreign-token":{"id":"foreign-id","key":"foreignKey"}},"styles":{"keep":{"id":"style-id"}}}}}`)
	saved := string(original)
	planned, err := importer.PlanFigmaObservedIdentities(original, "selectedFile", values)
	require.NoError(t, err)
	index, err := importer.ReadFigmaIdentities(planned, "selectedFile")
	require.NoError(t, err)
	assert.Equal(t, "spacing", index["VariableID:1:3"])
	assert.Equal(t, "space-action", index["VariableID:1:4"])
	assert.NotContains(t, index, "invented")
	assert.Equal(t, saved, string(original))
	assert.Contains(t, string(planned), "style-id")
	foreign, err := importer.ReadFigmaIdentities(planned, "foreign")
	require.NoError(t, err)
	assert.Equal(t, "foreign-token", foreign["foreign-id"])
}

func observedIdentityDraft(t *testing.T, body string) *importer.FigmaValueDraft {
	t.Helper()
	_, before := draftProject(t, `{}`)
	input := project.MemFS{"Tokens/Value.json": body}
	values, err := importer.PlanFigmaValues(input, before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	return values
}

func TestFigmaObservedIdentitiesLearnPublishedKeysOnlyForIncludedLocalTargets(t *testing.T) {
	values := observedIdentityDraft(t, `{"base":{"$type":"number","$value":1,"$extensions":{"com.figma.variableId":"VariableID:1:3"}},"alias":{"$type":"number","$value":"{base}","$extensions":{"com.figma.variableId":"VariableID:1:4","com.figma.aliasData":{"targetVariableName":"base","targetVariableSetName":"Tokens","targetVariableId":"VariableID:publishedKey/-1:-1"}}},"$extensions":{"com.figma.modeName":"Value"}}`)
	planned, err := importer.PlanFigmaObservedIdentities(nil, "selectedFile", values)
	require.NoError(t, err)
	index, err := importer.ReadFigmaIdentities(planned, "selectedFile")
	require.NoError(t, err)
	assert.Equal(t, "base", index["VariableID:publishedKey/-1:-1"])
	assert.Equal(t, "base", index["VariableID:1:3"])
	assert.Equal(t, "alias", index["VariableID:1:4"])
	var document map[string]any
	require.NoError(t, json.Unmarshal(planned, &document))
	variables := document["files"].(map[string]any)["selectedFile"].(map[string]any)["variables"].(map[string]any)
	assert.Equal(t, "publishedKey", variables["base"].(map[string]any)["key"])
}

func TestFigmaObservedIdentitiesLeaveUnknownAndRemoteKeysUnclaimed(t *testing.T) {
	for _, hasLocalTargetID := range []bool{false, true} {
		t.Run(map[bool]string{false: "missing target ID", true: "remote target"}[hasLocalTargetID], func(t *testing.T) {
			_, before := draftProject(t, `{"remote":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`)
			input := project.MemFS{"Tokens/Value.json": `{"alias":{"$type":"number","$value":"{remote}","$extensions":{"com.figma.variableId":"VariableID:1:4","com.figma.aliasData":{"targetVariableName":"remote","targetVariableSetName":"Library","targetVariableId":"VariableID:remoteKey/-1:-1"}}},"$extensions":{"com.figma.modeName":"Value"}}`}
			options := importer.FigmaValueOptions{Identities: map[string]string{"VariableID:remoteKey/-1:-1": "remote"}}
			if !hasLocalTargetID {
				input["Library/Value.json"] = `{"remote":{"$type":"number","$value":1},"$extensions":{"com.figma.modeName":"Value"}}`
			}
			values, err := importer.PlanFigmaValues(input, before, config.Platform{Name: "figma"}, options, ".")
			require.NoError(t, err)
			original := []byte(`{"version":1,"files":{"library":{"variables":{"remote":{"id":"library-local-id","key":"remoteKey"}}}}}`)
			planned, err := importer.PlanFigmaObservedIdentities(original, "selectedFile", values)
			require.NoError(t, err)
			var document map[string]any
			require.NoError(t, json.Unmarshal(planned, &document))
			selected := document["files"].(map[string]any)["selectedFile"].(map[string]any)["variables"].(map[string]any)
			assert.NotContains(t, selected, "remote")
			assert.Contains(t, string(planned), "library-local-id")
		})
	}
}

func TestFigmaObservedIdentitiesRejectContradictoryOrPublishedLocalIDs(t *testing.T) {
	for _, test := range []struct{ name, body string }{
		{"published local ID", `{"base":{"$type":"number","$value":1,"$extensions":{"com.figma.variableId":"VariableID:publishedKey/-1:-1"}},"$extensions":{"com.figma.modeName":"Value"}}`},
		{"malformed published local ID", `{"base":{"$type":"number","$value":1,"$extensions":{"com.figma.variableId":"VariableID:bad!/-1:-1"}},"$extensions":{"com.figma.modeName":"Value"}}`},
		{"malformed target publish key", `{"base":{"$type":"number","$value":1,"$extensions":{"com.figma.variableId":"VariableID:1:3"}},"alias":{"$type":"number","$value":"{base}","$extensions":{"com.figma.aliasData":{"targetVariableName":"base","targetVariableSetName":"Tokens","targetVariableId":"VariableID:bad!/-1:-1"}}},"$extensions":{"com.figma.modeName":"Value"}}`},
		{"contradictory keys", `{"base":{"$type":"number","$value":1,"$extensions":{"com.figma.variableId":"VariableID:1:3"}},"one":{"$type":"number","$value":"{base}","$extensions":{"com.figma.aliasData":{"targetVariableName":"base","targetVariableSetName":"Tokens","targetVariableId":"VariableID:firstKey/-1:-1"}}},"two":{"$type":"number","$value":"{base}","$extensions":{"com.figma.aliasData":{"targetVariableName":"base","targetVariableSetName":"Tokens","targetVariableId":"VariableID:otherKey/-1:-1"}}},"$extensions":{"com.figma.modeName":"Value"}}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			values := observedIdentityDraft(t, test.body)
			planned, err := importer.PlanFigmaObservedIdentities(nil, "selectedFile", values)
			require.Error(t, err)
			assert.Nil(t, planned)
			var located *importer.FigmaError
			require.ErrorAs(t, err, &located)
			assert.NotEmpty(t, located.Problem)
		})
	}
}

func TestFigmaObservedIdentitiesDoNotInventMissingIDsOrLocalAliasKeys(t *testing.T) {
	for _, body := range []string{
		`{"base":{"$type":"number","$value":1},"$extensions":{"com.figma.modeName":"Value"}}`,
		`{"base":{"$type":"number","$value":1,"$extensions":{"com.figma.variableId":"base-id"}},"alias":{"$type":"number","$value":"{base}","$extensions":{"com.figma.variableId":"alias-id","com.figma.aliasData":{"targetVariableName":"base","targetVariableSetName":"Tokens","targetVariableId":"base-id"}}},"$extensions":{"com.figma.modeName":"Value"}}`,
	} {
		values := observedIdentityDraft(t, body)
		planned, err := importer.PlanFigmaObservedIdentities(nil, "selectedFile", values)
		require.NoError(t, err)
		if values.Mappings[0].VariableID == "" {
			assert.Nil(t, planned)
		} else {
			assert.NotContains(t, string(planned), `"key"`)
		}
		original := []byte("{\"version\":1,\"files\":{\"other\":{\"styles\":{\"keep\":true}}}}\n")
		if values.Mappings[0].VariableID == "" {
			planned, err = importer.PlanFigmaObservedIdentities(original, "selectedFile", values)
			require.NoError(t, err)
			assert.Equal(t, string(original), string(planned))
			planned[0] = 'x'
			assert.Equal(t, byte('{'), original[0])
		}
	}
}

func TestFigmaObservedIdentitiesRequireValidLockFileAndDraft(t *testing.T) {
	values := observedIdentityDraft(t, `{"base":{"$type":"number","$value":1},"$extensions":{"com.figma.modeName":"Value"}}`)
	for _, test := range []struct {
		data  []byte
		file  string
		draft *importer.FigmaValueDraft
	}{
		{nil, "", values}, {[]byte("{"), "selectedFile", values}, {nil, "selectedFile", nil}, {nil, "selectedFile", &importer.FigmaValueDraft{}},
	} {
		planned, err := importer.PlanFigmaObservedIdentities(test.data, test.file, test.draft)
		require.Error(t, err)
		assert.Nil(t, planned)
	}
}

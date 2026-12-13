// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/importer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaIdentityPlanPreservesForeignAndUnknownData(t *testing.T) {
	original := []byte(`{"version":1,"files":{"app":{"name":"App","collections":{"Appearance":{"id":"C:1","modes":{"light":"1:0"}}},"variables":{"x":{"id":"old-id","key":"kept-key","future":{"n":9007199254740993}}},"styles":{"shadow":{"id":"S:1"}}},"library":{"variables":{"base":{"id":"old-id","key":"library-key"}}}},"future":{"n":9007199254740993,"text":"[},\""}}`)
	snapshot := bytes.Clone(original)
	updates := []importer.FigmaVariableIdentity{{Token: "x", ID: "new-id"}, {Token: "created", ID: "created-id", Key: "created-key"}, {Token: "x", ID: "new-id"}}
	planned, err := importer.PlanFigmaIdentities(original, "app", updates)
	require.NoError(t, err)
	assert.Equal(t, snapshot, original)
	assert.Contains(t, string(planned), "9007199254740993")
	var tree map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(planned, &tree))
	var files map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(tree["files"], &files))
	assert.JSONEq(t, `{"variables":{"base":{"id":"old-id","key":"library-key"}}}`, string(files["library"]))
	var app map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(files["app"], &app))
	assert.JSONEq(t, `{"shadow":{"id":"S:1"}}`, string(app["styles"]))
	assert.JSONEq(t, `{"Appearance":{"id":"C:1","modes":{"light":"1:0"}}}`, string(app["collections"]))
	index, err := importer.ReadFigmaIdentities(planned, "app")
	require.NoError(t, err)
	assert.Equal(t, "x", index["new-id"])
	assert.Equal(t, "x", index["VariableID:kept-key/-1:-1"])
	assert.Equal(t, "created", index["created-id"])
	assert.True(t, bytes.HasSuffix(planned, []byte("\n")))
	same, err := importer.PlanFigmaIdentities(planned, "app", updates)
	require.NoError(t, err)
	assert.Equal(t, planned, same)
}
func TestFigmaIdentityPlanCreatesOnlyObservedIdentifiers(t *testing.T) {
	planned, err := importer.PlanFigmaIdentities(nil, "app", []importer.FigmaVariableIdentity{{Token: "x", ID: "VariableID:1:3"}, {Token: "x", Key: "published"}})
	require.NoError(t, err)
	index, err := importer.ReadFigmaIdentities(planned, "app")
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"VariableID:1:3": "x", "VariableID:published/-1:-1": "x"}, index)
	assert.NotContains(t, string(planned), "collections")
	assert.NotContains(t, string(planned), "styles")
	planned, err = importer.PlanFigmaIdentities(nil, "app", nil)
	require.NoError(t, err)
	assert.Nil(t, planned)
	original := []byte("  {\n \"version\":1, \"files\":{} }\n")
	planned, err = importer.PlanFigmaIdentities(original, "app", nil)
	require.NoError(t, err)
	assert.Equal(t, original, planned)
}
func TestFigmaIdentityPlanRefusesConflictsAndMalformedUpdates(t *testing.T) {
	original := []byte(`{"version":1,"files":{"app":{"variables":{"x":{"id":"existing","key":"published"}}}}}`)
	for _, updates := range [][]importer.FigmaVariableIdentity{
		{{Token: "x", ID: "a"}, {Token: "x", ID: "b"}},
		{{Token: "x", Key: "a"}, {Token: "x", Key: "b"}},
		{{Token: "other", ID: "existing"}}, {{Token: "other", Key: "published"}},
		{{Token: "bad/name", ID: "id"}}, {{Token: "x"}}, {{Token: "x", ID: " bad "}}, {{Token: "x", Key: "bad/key"}},
		make([]importer.FigmaVariableIdentity, 100001),
	} {
		planned, err := importer.PlanFigmaIdentities(original, "app", updates)
		require.Error(t, err)
		assert.Nil(t, planned)
	}
	planned, err := importer.PlanFigmaIdentities([]byte(`{`), "app", nil)
	require.Error(t, err)
	assert.Nil(t, planned)
}
func TestFigmaIdentityPlanBoundsFormattingExpansion(t *testing.T) {
	update := []importer.FigmaVariableIdentity{{Token: "x", ID: "id"}}
	for _, extra := range []string{
		strings.Repeat("[", 65) + "0" + strings.Repeat("]", 65),
		strings.Repeat("[", 63) + strings.Repeat("0,", 150000) + "0" + strings.Repeat("]", 63),
	} {
		original := []byte(`{"version":1,"files":{},"future":` + extra + `}`)
		planned, err := importer.PlanFigmaIdentities(original, "app", update)
		require.Error(t, err)
		assert.Nil(t, planned)
	}
	updates := make([]importer.FigmaVariableIdentity, 20000)
	for index := range updates {
		updates[index] = importer.FigmaVariableIdentity{Token: fmt.Sprintf("x-%05d", index), ID: strings.Repeat("a", 1024)}
	}
	planned, err := importer.PlanFigmaIdentities(nil, "app", updates)
	require.Error(t, err)
	assert.Nil(t, planned)
	assert.Contains(t, err.Error(), "16 MiB")
}

func TestFigmaIdentityPlanRejectsCaseAliasesBeforeEditing(t *testing.T) {
	var planned []byte
	var err error
	require.NotPanics(t, func() {
		planned, err = importer.PlanFigmaIdentities([]byte(`{"version":1,"Files":{}}`), "app", []importer.FigmaVariableIdentity{{Token: "x", ID: "id"}})
	})
	require.Error(t, err)
	assert.Nil(t, planned)
}

func TestFigmaIdentityPlanRejectsPublishKeyCollisionInForeignFile(t *testing.T) {
	original := []byte(`{"version":1,"files":{"app":{"variables":{"a":{"id":"local-a"}}},"library":{"variables":{"b":{"id":"VariableID:k/-1:-1"}}}}}`)
	for _, key := range []string{"app", "library"} {
		_, err := importer.ReadFigmaIdentities(original, key)
		require.NoError(t, err)
	}
	planned, err := importer.PlanFigmaIdentities(original, "app", []importer.FigmaVariableIdentity{{Token: "a", Key: "k"}})
	require.Error(t, err)
	assert.Nil(t, planned)
}

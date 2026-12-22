// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package figmarest

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const localMetadata = `{"variables":{
    "VariableID:1:1":{"id":"VariableID:1:1","name":"palette/blue","key":"blue","variableCollectionId":"VariableCollectionId:1:1","resolvedType":"COLOR","valuesByMode":{"1:0":{"r":0.2,"g":0.3,"b":0.9,"a":0.8}},"scopes":["ALL_FILLS"],"hiddenFromPublishing":true},
    "VariableID:2:1":{"id":"VariableID:2:1","name":"surface","key":"surface","variableCollectionId":"VariableCollectionId:2:1","resolvedType":"COLOR","valuesByMode":{"2:0":{"type":"VARIABLE_ALIAS","id":"VariableID:1:1"},"2:1":{"r":0.1,"g":0.1,"b":0.2}},"description":"Surface","scopes":["FRAME_FILL"],"codeSyntax":{"WEB":"--surface"}},
    "VariableID:2:2":{"id":"VariableID:2:2","name":"surface/alias","variableCollectionId":"VariableCollectionId:2:1","resolvedType":"COLOR","valuesByMode":{"2:0":{"type":"VARIABLE_ALIAS","id":"VariableID:2:1"},"2:1":{"type":"VARIABLE_ALIAS","id":"VariableID:2:1"}}},
    "VariableID:3:1":{"id":"VariableID:3:1","name":"units/gap","variableCollectionId":"VariableCollectionId:2:1","resolvedType":"FLOAT","valuesByMode":{"2:0":4,"2:1":8}},
    "VariableID:3:2":{"id":"VariableID:3:2","name":"family","variableCollectionId":"VariableCollectionId:2:1","resolvedType":"STRING","valuesByMode":{"2:0":"Inter","2:1":"Inter"}},
    "VariableID:3:3":{"id":"VariableID:3:3","name":"flag","variableCollectionId":"VariableCollectionId:2:1","resolvedType":"BOOLEAN","valuesByMode":{"2:0":true,"2:1":false}},
    "Deleted":{"id":"Deleted","name":"old","variableCollectionId":"VariableCollectionId:2:1","resolvedType":"FLOAT","deletedButReferenced":true},
    "RemoteID":{"id":"PublishedID","name":"remote","variableCollectionId":"RemoteCollection","resolvedType":"FLOAT","remote":true}
},"variableCollections":{
    "VariableCollectionId:1:1":{"id":"VariableCollectionId:1:1","name":"Primitives","key":"primitives","modes":[{"modeId":"1:0","name":"Value"}],"defaultModeId":"1:0","variableIds":["VariableID:1:1"]},
    "VariableCollectionId:2:1":{"id":"VariableCollectionId:2:1","name":"Appearance","key":"appearance","modes":[{"modeId":"2:0","name":"Light"},{"modeId":"2:1","name":"Dark"}],"defaultModeId":"2:0","variableIds":["VariableID:2:1","VariableID:2:2","VariableID:3:1","VariableID:3:2","VariableID:3:3","Deleted"]},
    "RemoteCollection":{"id":"PublishedCollection","name":"Remote","remote":true}
}}`

func TestLocalVariablesSnapshotPreservesAliasesAndNativeIdentities(t *testing.T) {
	client := localClient(t, func(w http.ResponseWriter, request *http.Request) {
		assert.Equal(t, http.MethodGet, request.Method)
		_, _ = fmt.Fprintf(w, `{"status":200,"error":false,"meta":%s}`, localMetadata)
	})
	raw, err := client.LocalVariables(context.Background(), "Design123")
	require.NoError(t, err)
	inventory, err := DecodeLocalVariables(raw)
	require.NoError(t, err)
	files, err := inventory.NativeSnapshot(nil)
	require.NoError(t, err)
	require.Len(t, files, 3)
	appearance := string(files["Appearance/Light.tokens.json"])
	assert.Contains(t, appearance, `"com.figma.modeName": "Light"`)
	assert.Contains(t, appearance, `"targetVariableId": "VariableID:1:1"`)
	assert.Contains(t, appearance, `"targetVariableSetId": "VariableCollectionId:1:1"`)
	assert.Contains(t, appearance, `"targetVariableName": "palette/blue"`)
	assert.Contains(t, appearance, `"$root"`)
	assert.Contains(t, appearance, `"$value": "{surface}"`)
	assert.Contains(t, appearance, `"$type": "boolean"`)
	assert.Contains(t, appearance, `"$value": true`)
	assert.Contains(t, appearance, `"$description": "Surface"`)
	assert.Contains(t, appearance, `"WEB": "--surface"`)
	assert.Contains(t, string(files["Primitives/Value.tokens.json"]), `"com.figma.hiddenFromPublishing": true`)
	assert.NotContains(t, appearance, `"old"`)
	assert.NotContains(t, appearance, `"remote"`)
	again, err := inventory.NativeSnapshot(nil)
	require.NoError(t, err)
	assert.Equal(t, files, again)
	_, err = inventory.NativeSnapshot([]string{"Appearance"})
	require.ErrorContains(t, err, "outside the selected collection")
	one, err := inventory.NativeSnapshot([]string{"Primitives"})
	require.NoError(t, err)
	assert.Len(t, one, 1)
}

func TestSnapshotRefusesMalformedMetadataAndUnrepresentableAliases(t *testing.T) {
	for _, tc := range []struct{ name, old, replacement, reason string }{
		{"envelope field alias", `"variables":{`, `"Variables":{`, "invalid Variables metadata"},
		{"collection field alias", `"defaultModeId":"1:0"`, `"DefaultModeID":"1:0"`, "invalid Variables metadata"},
		{"mode field alias", `"modeId":"1:0"`, `"ModeID":"1:0"`, "invalid Variables metadata"},
		{"duplicate", `"key":"blue"`, `"key":"blue","key":"other"`, "invalid Variables metadata"},
		{"case-fold duplicate", `"id":"VariableID:1:1"`, `"id":"VariableID:1:1","ID":"VariableID:1:1"`, "invalid Variables metadata"},
		{"unicode case-fold duplicate", `"scopes":["ALL_FILLS"]`, `"scopes":["ALL_FILLS"],"ſcopes":["FRAME_FILL"]`, "invalid Variables metadata"},
		{"bad mode", `"defaultModeId":"1:0"`, `"defaultModeId":"missing"`, "default mode"},
		{"bad folder", `"name":"Primitives"`, `"name":"../Primitives"`, "collection name"},
		{"missing cell", `"2:0":4,"2:1":8`, `"2:1":8`, "missing mode value"},
		{"cycle", `"id":"VariableID:1:1"},"2:1"`, `"id":"VariableID:2:2"},"2:1"`, "alias cycle"},
		{"remote alias", `"id":"VariableID:1:1"},"2:1"`, `"id":"RemoteID"},"2:1"`, "remote"},
		{"deleted alias", `"id":"VariableID:1:1"},"2:1"`, `"id":"Deleted"},"2:1"`, "deleted"},
		{"invented cell", `"2:0":4,"2:1":8`, `"2:0":4,"2:1":8,"unknown":9`, "unknown mode"},
		{"invalid color", `"r":0.2`, `"r":2`, "invalid COLOR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := strings.Replace(localMetadata, tc.old, tc.replacement, 1)
			inventory, err := DecodeLocalVariables(json.RawMessage(data))
			if err == nil {
				_, err = inventory.NativeSnapshot(nil)
			}
			require.ErrorContains(t, err, tc.reason)
		})
	}
	client := localClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"status":200,"error":false,"meta":{}}`)
	})
	metadata, err := client.LocalVariables(context.Background(), "Design123")
	require.NoError(t, err)
	_, err = DecodeLocalVariables(metadata)
	require.ErrorContains(t, err, "missing variables or collections")
}

func TestNativeSnapshotUsesExistingAirframeImporter(t *testing.T) {
	fsys := project.MemFS{
		"airframe.yaml":         "version: 1\ncontent: ds\n",
		"ds/tokens.tokens.json": `{"base":{"$type":"number","$value":4,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"gap":{"$type":"number","$value":"{base}","$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`,
	}
	p, diagnostics, err := project.Load(fsys)
	require.NoError(t, err)
	require.Empty(t, diagnostics)
	platform := config.Platform{Name: "figma", Emit: []string{"figma"}}
	raw := json.RawMessage(`{"variableCollections":{"C1":{"id":"C1","name":"Primitives","modes":[{"modeId":"M1","name":"Value"}],"defaultModeId":"M1","variableIds":["VariableID:1:1"]},"C2":{"id":"C2","name":"Tokens","modes":[{"modeId":"M2","name":"Value"}],"defaultModeId":"M2","variableIds":["VariableID:2:1"]}},"variables":{"VariableID:1:1":{"id":"VariableID:1:1","name":"base","variableCollectionId":"C1","resolvedType":"FLOAT","valuesByMode":{"M1":4}},"VariableID:2:1":{"id":"VariableID:2:1","name":"gap","variableCollectionId":"C2","resolvedType":"FLOAT","valuesByMode":{"M2":{"type":"VARIABLE_ALIAS","id":"VariableID:1:1"}}}}}`)
	inventory, err := DecodeLocalVariables(raw)
	require.NoError(t, err)
	output, err := inventory.NativeSnapshot(nil)
	require.NoError(t, err)
	for name, data := range output {
		fsys["snapshot/"+name] = string(data)
	}
	report, err := importer.CompareFigmaSnapshot(p, platform, "snapshot")
	require.NoError(t, err)
	assert.Equal(t, 2, report.Compared)
	assert.Empty(t, report.Differences)
}

func TestClientRejectsValidOversizeJSONBatchBeforeNetwork(t *testing.T) {
	client := localClient(t, func(w http.ResponseWriter, _ *http.Request) {
		t.Error("oversized request reached server")
		w.WriteHeader(http.StatusBadRequest)
	})
	batch := json.RawMessage(`{"data":"` + strings.Repeat("x", 4_000_000) + `"}`)
	_, err := client.ApplyVariables(context.Background(), "Design123", batch)
	require.ErrorContains(t, err, "4 MB")
}

func TestSnapshotInventoryBoundaries(t *testing.T) {
	for _, raw := range []string{`[]`, `{"variables":[],"variableCollections":{}}`, `{"variables":null,"variableCollections":{}}`, strings.Repeat(" ", maxResponseBytes+1)} {
		_, err := DecodeLocalVariables(json.RawMessage(raw))
		require.Error(t, err)
	}
	for _, tc := range []struct{ old, replacement, reason string }{
		{`"name":"Dark"`, `"name":"Light"`, "repeated mode"},
		{`"variableIds":["VariableID:1:1"]`, `"variableIds":["missing"]`, "missing or repeated variable"},
		{`"variableIds":["VariableID:1:1"]`, `"variableIds":[]`, "collection membership"},
		{`"resolvedType":"COLOR"`, `"resolvedType":"UNSUPPORTED"`, "unsupported REST type"},
		{`"name":"palette/blue"`, `"name":"palette/../blue"`, "invalid or repeated variable"},
		{`"name":"palette/blue"`, `"name":"palette/$root"`, "invalid or repeated variable"},
	} {
		_, err := DecodeLocalVariables(json.RawMessage(strings.Replace(localMetadata, tc.old, tc.replacement, 1)))
		require.ErrorContains(t, err, tc.reason)
	}
	inventory, err := DecodeLocalVariables(json.RawMessage(localMetadata))
	require.NoError(t, err)
	_, err = inventory.NativeSnapshot([]string{"missing"})
	require.ErrorContains(t, err, "absent or remote")
	_, err = (&Inventory{}).NativeSnapshot(nil)
	require.ErrorContains(t, err, "no local collections")
	inventory.Collections["extension"] = Collection{ID: "extension", Name: "Theme", Extension: true}
	_, err = inventory.NativeSnapshot(nil)
	require.ErrorContains(t, err, "is an extension")
	delete(inventory.Collections, "extension")
	inventory.Collections["duplicate"] = Collection{ID: "duplicate", Name: "PRIMITIVES"}
	_, err = inventory.NativeSnapshot(nil)
	require.ErrorContains(t, err, "collides")
	tooMany := &Inventory{Collections: map[string]Collection{}}
	for n := range 1025 {
		tooMany.Collections[fmt.Sprint(n)] = Collection{}
	}
	require.ErrorContains(t, tooMany.validate(), "record limit")
	oversized := &Inventory{Collections: map[string]Collection{"C": {ID: "C", Name: "Collection", Modes: make([]Mode, 41)}}}
	require.ErrorContains(t, oversized.validate(), "mode or variable limit")
}

func TestNativeLiteralRejectsUnsupportedAndPreservesPrimitiveValues(t *testing.T) {
	for _, invalid := range []struct{ kind, raw string }{
		{"FLOAT", "null"}, {"FLOAT", ""}, {"FLOAT", `"3"`}, {"COLOR", `{"r":1,"g":0,"b":0,"a":-1}`},
		{"COLOR", `{"color":{"type":"VARIABLE_ALIAS","id":"v"},"opacity":50}`}, {"COLOR", `{"r":0,"g":0,"b":0,"extra":1}`},
		{"STRING", `"{link}"`}, {"STRING", `12`}, {"BOOLEAN", `"true"`}, {"UNKNOWN", `1`},
	} {
		_, ok := nativeLiteral(invalid.kind, json.RawMessage(invalid.raw))
		assert.False(t, ok, "%v", invalid)
	}
	for _, valid := range []struct {
		kind, raw string
		expected  any
	}{
		{"BOOLEAN", `true`, true}, {"BOOLEAN", `false`, false}, {"FLOAT", `4.25`, 4.25}, {"STRING", `"Inter"`, "Inter"},
	} {
		value, ok := nativeLiteral(valid.kind, json.RawMessage(valid.raw))
		assert.True(t, ok, "%v", valid)
		assert.Equal(t, valid.expected, value)
	}
	assert.False(t, safeVariableName(strings.Repeat("group/", 65)+"leaf"))
}

func TestNativeAliasDepthAndTypeAreBounded(t *testing.T) {
	inventory := &Inventory{Variables: map[string]Variable{}}
	selected := map[string]Collection{"C": {ID: "C", DefaultModeID: "M"}}
	for n := range 130 {
		id := fmt.Sprint(n)
		inventory.Variables[id] = Variable{ID: id, Name: id, Type: "FLOAT", CollectionID: "C", Values: map[string]json.RawMessage{"M": json.RawMessage(fmt.Sprintf(`{"type":"VARIABLE_ALIAS","id":"%d"}`, n+1))}}
	}
	_, err := inventory.resolveLiteral(inventory.Variables["0"], "M", selected, map[variableCell]bool{})
	require.ErrorContains(t, err, "alias chain exceeds")
	target := inventory.Variables["1"]
	target.Type = "BOOLEAN"
	inventory.Variables["1"] = target
	_, err = inventory.resolveLiteral(inventory.Variables["0"], "M", selected, map[variableCell]bool{})
	require.ErrorContains(t, err, "different resolved type")
}

func TestNativeTreeRetainsRootTokenRegardlessOfInsertionOrder(t *testing.T) {
	scalar := map[string]any{"$value": 1}
	child := map[string]any{"$value": 2}
	first := map[string]any{}
	insertNativeRecord(first, []string{"parent"}, scalar)
	insertNativeRecord(first, []string{"parent", "child"}, child)
	second := map[string]any{}
	insertNativeRecord(second, []string{"parent", "child"}, child)
	insertNativeRecord(second, []string{"parent"}, scalar)
	assert.Equal(t, first, second)
	assert.Equal(t, map[string]any{"parent": map[string]any{"$root": scalar, "child": child}}, first)
}

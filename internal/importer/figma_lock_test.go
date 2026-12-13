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

func TestFigmaIdentityIndexKeepsLocalIDsFileScoped(t *testing.T) {
	data := []byte(`{"version":1,"files":{"app":{"variables":{"app-token":{"id":"VariableID:1:3","key":"app-key"}},"styles":{"shadow":{"id":"S:1"}},"custom":true},"library":{"variables":{"library-token":{"id":"VariableID:1:3","key":"library-key"}}}},"future":{"retained":true}}`)
	original := bytes.Clone(data)
	index, err := importer.ReadFigmaIdentities(data, "app")
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"VariableID:1:3": "app-token", "VariableID:app-key/-1:-1": "app-token", "VariableID:library-key/-1:-1": "library-token"}, index)
	index, err = importer.ReadFigmaIdentities(data, "library")
	require.NoError(t, err)
	assert.Equal(t, "library-token", index["VariableID:1:3"])
	index, err = importer.ReadFigmaIdentities(data, "fresh")
	require.NoError(t, err)
	assert.NotContains(t, index, "VariableID:1:3")
	assert.Equal(t, original, data)
}
func TestFigmaIdentityIndexDistinguishesAbsentAndMalformedLock(t *testing.T) {
	index, err := importer.ReadFigmaIdentities(nil, "app")
	require.NoError(t, err)
	assert.Empty(t, index)
	for _, data := range [][]byte{[]byte{}, []byte(`{`), []byte(`{"version":1,"version":1,"files":{}}`)} {
		index, err = importer.ReadFigmaIdentities(data, "app")
		require.Error(t, err)
		assert.Nil(t, index)
		var located *importer.FigmaError
		require.ErrorAs(t, err, &located)
		assert.Equal(t, "figma.lock.json", located.File)
		assert.NotNil(t, located.Unwrap())
		assert.Contains(t, err.Error(), "figma.lock.json")
		assert.NotContains(t, err.Error(), "collection folder")
	}
}
func TestFigmaIdentityIndexRejectsAmbiguousOrMalformedIdentity(t *testing.T) {
	for _, data := range []string{
		`null`, `[]`, `"lock"`, `{"version":2,"files":{}}`, `{"version":1}`, `{"version":1,"files":null}`,
		`{"version":1,"files":[]}`, `{"version":1,"files":{"app":null}}`,
		`{"version":1,"files":{"app":{"variables":{"invalid/name":{"id":"id"}}}}}`,
		`{"version":1,"files":{"app":{"variables":{"a":null}}}}`,
		`{"version":1,"files":{"app":{"variables":null}}}`,
		`{"version":1,"files":{"app":{"variables":{"a":{"id":null,"key":"published"}}}}}`,
		`{"version":1,"files":{"app":{"variables":{"a":{"id":"local","key":null}}}}}`,
		`{"version":1,"files":{"app":{"variables":{"a":{}}}}}`,
		`{"version":1,"files":{"app":{"variables":{"a":{"id":3}}}}}`,
		`{"version":1,"files":{"app":{"variables":{"a":{"id":" id "}}}}}`,
		`{"version":1,"files":{"app":{"variables":{"a":{"key":"bad/key"}}}}}`,
		`{"version":1,"files":{"app":{"variables":{"a":{"id":"same"},"b":{"id":"same"}}}}}`,
		`{"version":1,"files":{"app":{"variables":{"a":{"key":"same"}}},"library":{"variables":{"b":{"key":"same"}}}}}`,
		`{"version":1,"files":{"app":{"variables":{"a":{"id":"VariableID:same/-1:-1"},"b":{"key":"same"}}}}}`,
	} {
		t.Run(data, func(t *testing.T) {
			index, err := importer.ReadFigmaIdentities([]byte(data), "app")
			require.Error(t, err)
			assert.Nil(t, index)
		})
	}
	for _, key := range []string{"", " app ", "https://figma.com/file/app", "bad/key", strings.Repeat("a", 256)} {
		index, err := importer.ReadFigmaIdentities(nil, key)
		require.Error(t, err)
		assert.Nil(t, index)
	}
}
func TestFigmaIdentityIndexBoundsInput(t *testing.T) {
	index, err := importer.ReadFigmaIdentities(bytes.Repeat([]byte(" "), (16<<20)+1), "app")
	require.Error(t, err)
	assert.Nil(t, index)
	assert.Contains(t, err.Error(), "16 MiB")
	files := map[string]any{}
	for i := 0; i < 1025; i++ {
		files[strings.Repeat("a", i+1)] = map[string]any{}
	}
	raw, err := json.Marshal(map[string]any{"version": 1, "files": files})
	require.NoError(t, err)
	index, err = importer.ReadFigmaIdentities(raw, "app")
	require.Error(t, err)
	assert.Nil(t, index)
	assert.Contains(t, err.Error(), "1024")
}

func TestFigmaIdentityIndexBoundsVariableCountAndIDLength(t *testing.T) {
	variables := map[string]any{}
	for index := 0; index < 100001; index++ {
		variables[fmt.Sprintf("x-%06d", index)] = map[string]any{"id": fmt.Sprintf("id-%d", index)}
	}
	data, err := json.Marshal(map[string]any{"version": 1, "files": map[string]any{"app": map[string]any{"variables": variables}}})
	require.NoError(t, err)
	require.Less(t, len(data), 16<<20)
	index, err := importer.ReadFigmaIdentities(data, "app")
	require.Error(t, err)
	assert.Nil(t, index)
	assert.Contains(t, err.Error(), "100000")
	data, err = json.Marshal(map[string]any{"version": 1, "files": map[string]any{"app": map[string]any{"variables": map[string]any{"x": map[string]any{"id": strings.Repeat("x", 1025)}}}}})
	require.NoError(t, err)
	index, err = importer.ReadFigmaIdentities(data, "app")
	require.Error(t, err)
	assert.Nil(t, index)
	assert.Contains(t, err.Error(), "1024 bytes")
}
func TestFigmaIdentityIndexAllowsSharedPublishedIdentityForSameToken(t *testing.T) {
	index, err := importer.ReadFigmaIdentities([]byte(`{"version":1,"files":{"app":{"variables":{"x":{"id":"VariableID:1:3","key":"shared"}}},"library":{"variables":{"x":{"id":"VariableID:1:4","key":"shared"}}}}}`), "app")
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"VariableID:1:3": "x", "VariableID:shared/-1:-1": "x"}, index)
	index, err = importer.ReadFigmaIdentities([]byte(`{"version":1,"files":{}}`), "app")
	require.NoError(t, err)
	assert.Empty(t, index)
}

func TestFigmaIdentityIndexRejectsMisCasedIdentityFieldsWithoutPanicking(t *testing.T) {
	for _, data := range []string{
		`{"version":1,"Files":{"app":{"variables":{"x":{"id":"id"}}}}}`,
		`{"Version":1,"files":{}}`,
		`{"version":1,"files":{"app":{"Variables":{"x":{"id":"id"}}}}}`,
		`{"version":1,"files":{"app":{"variables":{"x":{"ID":"id","key":"published"}}}}}`,
		`{"version":1,"files":{"app":{"variables":{"x":{"id":"id","KEY":"published"}}}}}`,
		`{"version":1,"files":{},"FILES":{}}`,
	} {
		t.Run(data, func(t *testing.T) {
			var index map[string]string
			var err error
			require.NotPanics(t, func() { index, err = importer.ReadFigmaIdentities([]byte(data), "app") })
			require.Error(t, err)
			assert.Nil(t, index)
			var located *importer.FigmaError
			require.ErrorAs(t, err, &located)
		})
	}
}

func TestFigmaIdentityIndexAcceptsStyleOnlyFileWithoutVariables(t *testing.T) {
	index, err := importer.ReadFigmaIdentities([]byte(`{"version":1,"files":{"app":{"collections":{},"styles":{"shadow":{"id":"S:1"}}}}}`), "app")
	require.NoError(t, err)
	assert.Empty(t, index)
}

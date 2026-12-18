// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func contrastAuthoringFiles() Files {
	return Files{
		"airframe.yaml":              "version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light, dark], base: light, binding: runtime}\nplatforms:\n  web: {emit: [css], out: {css: generated.css}}\n",
		"ds/tokens/main.tokens.json": `{"ink":{"$type":"color","$value":{"colorSpace":"srgb","components":[0,0,0]}},"surface":{"$type":"color","$value":{"colorSpace":"srgb","components":[1,1,1]}}}`,
	}
}

func TestContrastRuleBridgeCreatesReopensAndRemovesWithoutWritingInputs(t *testing.T) {
	files := contrastAuthoringFiles()
	before := maps.Clone(files)
	fields := map[string]any{"fg": "ink", "bg": []string{"surface"}, "min": 4.5, "forEach": []string{"appearance"}}
	var result struct {
		Files, Generated Files
		Refused          string
	}
	mustCall(t, "contrastRuleSet", map[string]any{"files": files, "id": "error-text", "create": true, "set": fields}, &result)
	require.Empty(t, result.Refused)
	require.Contains(t, result.Files, "ds/invariants.yaml")
	require.Contains(t, result.Generated, "generated.css")
	assert.Equal(t, before, files)
	for name, data := range result.Files {
		files[name] = data
	}
	var rules []struct {
		ID, File, RecordVersion string
		Inherited               bool
		Set                     map[string]json.RawMessage
	}
	mustCall(t, "contrastRules", map[string]any{"files": files}, &rules)
	require.Len(t, rules, 1)
	assert.Equal(t, "error-text", rules[0].ID)
	assert.False(t, rules[0].Inherited)
	assert.NotEmpty(t, rules[0].RecordVersion)
	assert.JSONEq(t, `["surface"]`, string(rules[0].Set["bg"]))
	assert.JSONEq(t, `["appearance"]`, string(rules[0].Set["forEach"]))
	var cells []struct {
		Invariant, Context string
		Pass               bool
	}
	mustCall(t, "matrix", map[string]any{"files": files}, &cells)
	require.Len(t, cells, 2)
	for _, cell := range cells {
		assert.Equal(t, "error-text", cell.Invariant)
		assert.True(t, cell.Pass)
	}
	result.Files = nil
	mustCall(t, "contrastRuleSet", map[string]any{"files": files, "id": "error-text", "remove": true, "baseVersion": rules[0].RecordVersion}, &result)
	require.Empty(t, result.Refused)
	for name, data := range result.Files {
		files[name] = data
	}
	mustCall(t, "contrastRules", map[string]any{"files": files}, &rules)
	assert.Empty(t, rules)
}

func TestContrastRuleBridgeRefusesInvalidInputWithoutPartialWrites(t *testing.T) {
	files := contrastAuthoringFiles()
	before := maps.Clone(files)
	var result struct {
		Files, Generated Files
		Refused          string
	}
	mustCall(t, "contrastRuleSet", map[string]any{"files": files, "id": "broken", "create": true, "set": map[string]any{"fg": "ink", "bg": "surface", "min": "large"}}, &result)
	assert.NotEmpty(t, result.Refused)
	assert.Empty(t, result.Generated)
	assert.Equal(t, before, files)
	ok, _, message := call(t, "contrastRuleSet", map[string]any{"files": files, "id": "missing", "remove": true})
	assert.False(t, ok)
	assert.Contains(t, message, "does not exist")
	assert.Equal(t, before, files)
}

func TestContrastRuleBridgeRejectsAdditionalYAMLDocumentsWithoutWrites(t *testing.T) {
	for _, suffix := range []string{"---\n- id: preserve-this\n  kind: max-chroma\n  only: [surface]\n  max: 0.1\n", "---\n", "---\n[unterminated\n"} {
		files := contrastAuthoringFiles()
		files["ds/invariants.yaml"] = "- id: body\n  kind: contrast\n  fg: ink\n  bg: surface\n  min: 4.5\n" + suffix
		before := maps.Clone(files)
		ok, _, message := call(t, "contrastRuleSet", map[string]any{"files": files, "id": "new-policy", "create": true, "set": map[string]any{"fg": "ink", "bg": "surface", "min": 4.5}})
		assert.False(t, ok)
		assert.Contains(t, message, "ds/invariants.yaml")
		assert.Contains(t, message, "fix the policy file")
		assert.Equal(t, before, files)
	}
}

func TestContrastRuleBridgeReportsInvalidSourceOnRead(t *testing.T) {
	files := contrastAuthoringFiles()
	files["ds/invariants.yaml"] = "- id: body\n  kind: contrast\n  fg: ink\n  bg: surface\n  min: large\n"
	before := maps.Clone(files)
	ok, _, message := call(t, "contrastRules", map[string]any{"files": files})
	assert.False(t, ok)
	assert.Contains(t, message, "ds/invariants.yaml")
	assert.Contains(t, message, "fix the policy file")
	assert.Equal(t, before, files)
}

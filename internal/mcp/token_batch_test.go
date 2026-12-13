// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"maps"
	"math"
	"testing"

	"github.com/c65llc/airframe/internal/ojson"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func tokenBatchFiles() project.MemFS {
	return project.MemFS{
		"airframe.yaml":              "version: 1\ncontent: ds\nplatforms:\n  web: {emit: [css], out: {css: generated.css}}\n",
		"ds/tokens/main.tokens.json": `{"original":{"$type":"number","$value":1,"$description":"Keep this","$extensions":{"com.c65llc.airframe":{"tier":"primitive"},"example.custom":{"keep":true}}}}`,
	}
}
func batchCreate(name, value, tier string) TokenSetArgs {
	return TokenSetArgs{Name: name, Create: true, File: "ds/tokens/main.tokens.json", Set: map[string]json.RawMessage{"$type": json.RawMessage(`"number"`), "$value": json.RawMessage(value), "tier": json.RawMessage(`"` + tier + `"`)}}
}
func TestPlanTokenBatchPreservesSharedSourcesAndAllowsForwardAliases(t *testing.T) {
	files := tokenBatchFiles()
	before := maps.Clone(files)
	plan, err := PlanTokenBatch(files, []TokenSetArgs{batchCreate("action", `"{new-base}"`, "semantic"), batchCreate("new-base", "12", "primitive"), {Name: "original", Set: map[string]json.RawMessage{"$value": json.RawMessage("2")}}})
	require.NoError(t, err)
	require.Empty(t, plan.Refused, "%s", plan.Lint)
	assert.Empty(t, plan.RecordVersion)
	assert.Equal(t, before, files)
	for name, data := range plan.Sources {
		files[name] = string(data)
	}
	p, ds, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, ds)
	value, err := p.Tokens.Resolve("action", nil)
	require.NoError(t, err)
	assert.Equal(t, float64(12), value.Lit)
	assert.Equal(t, float64(2), p.Tokens.Tokens["original"].Default.Lit)
	assert.Contains(t, files["ds/tokens/main.tokens.json"], "example.custom")
	assert.Contains(t, files["ds/tokens/main.tokens.json"], "Keep this")
	assert.NotEmpty(t, plan.Outputs["generated.css"])
}
func TestPlanTokenBatchRefusesInvalidFinalProjectAndReturnsNoPartialErrors(t *testing.T) {
	files := tokenBatchFiles()
	before := maps.Clone(files)
	plan, err := PlanTokenBatch(files, []TokenSetArgs{batchCreate("a", `"{b}"`, "semantic"), batchCreate("b", `"{a}"`, "semantic")})
	require.NoError(t, err)
	require.NotEmpty(t, plan.Refused)
	assert.Empty(t, plan.Outputs)
	assert.Equal(t, before, files)
	for _, edits := range [][]TokenSetArgs{
		nil,
		{{Name: "original", Set: map[string]json.RawMessage{"$value": json.RawMessage("2")}}, {Name: "original", Set: map[string]json.RawMessage{"$value": json.RawMessage("3")}}},
		{batchCreate("valid", "2", "primitive"), {Name: "original", Set: map[string]json.RawMessage{"unknown": json.RawMessage("3")}}},
		{batchCreate("same", "2", "primitive"), batchCreate("same", "3", "primitive")},
	} {
		plan, err = PlanTokenBatch(files, edits)
		require.Error(t, err)
		assert.Nil(t, plan)
		assert.Equal(t, before, files)
	}
}

func TestBatchFormattingPreservesCauseAndSafeToolMessage(t *testing.T) {
	files, err := formattedTokenDocuments(map[string]*ojson.Node{"bad.tokens.json": {Kind: ojson.Number, Num: math.NaN()}})
	assert.Nil(t, files)
	require.Error(t, err)
	var cause *ojson.SyntaxError
	assert.ErrorAs(t, err, &cause)
	assert.Equal(t, "the edited token file cannot be written in canonical form; check the values you set", public(err, nil))
}

func TestPlanTokenBatchSharesNewModeFilesAndConfinesDestinations(t *testing.T) {
	files := tokenBatchFiles()
	files["airframe.yaml"] += "modes:\n  appearance: {values: [light, dark, sepia], base: light, binding: runtime, web: {attr: data-appearance}}\n"
	files["ds/themes/dark.tokens.json"] = `{"$extensions":{"com.c65llc.airframe":{"mode":"appearance:dark"}},"original":{"$value":2}}`
	a, b := batchCreate("a", "1", "primitive"), batchCreate("b", "2", "primitive")
	a.Set["modes.appearance:sepia"] = json.RawMessage("4")
	b.Set["modes.appearance:sepia"] = json.RawMessage("5")
	plan, err := PlanTokenBatch(files, []TokenSetArgs{a, b})
	require.NoError(t, err)
	require.Empty(t, plan.Refused, "%s", plan.Lint)
	require.Contains(t, plan.Sources, "ds/themes/sepia.tokens.json")
	for name, data := range plan.Sources {
		files[name] = string(data)
	}
	p, ds, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, ds)
	assert.Equal(t, float64(4), p.Tokens.Tokens["a"].Modes["appearance:sepia"].Lit)
	assert.Equal(t, float64(5), p.Tokens.Tokens["b"].Modes["appearance:sepia"].Lit)
	outside := batchCreate("outside", "2", "primitive")
	outside.File = "../outside.tokens.json"
	plan, err = PlanTokenBatch(files, []TokenSetArgs{outside})
	require.Error(t, err)
	assert.Nil(t, plan)
	plan, err = PlanTokenBatch(files, make([]TokenSetArgs, 4097))
	require.Error(t, err)
	assert.Nil(t, plan)
	plan, err = PlanTokenBatch(project.MemFS{}, []TokenSetArgs{a})
	require.Error(t, err)
	assert.Nil(t, plan)
	// Different caller spellings for one existing canonical token still conflict.
	files["ds/tokens/nested.tokens.json"] = `{"group":{"item":{"$type":"number","$value":1}}}`
	plan, err = PlanTokenBatch(files, []TokenSetArgs{{Name: "group.item", Set: map[string]json.RawMessage{"$value": json.RawMessage("2")}}, {Name: "group-item", Set: map[string]json.RawMessage{"$value": json.RawMessage("3")}}})
	require.Error(t, err)
	assert.Nil(t, plan)
	bad := batchCreate("bad", `"not a number"`, "primitive")
	plan, err = PlanTokenBatch(files, []TokenSetArgs{bad})
	require.NoError(t, err)
	require.NotEmpty(t, plan.Refused)
	assert.Empty(t, plan.Outputs)
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"fmt"
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func figmaCellProject(t *testing.T) *project.Project {
	t.Helper()
	p, ds, err := project.Load(project.MemFS{
		"airframe.yaml": `version: 1
content: ds
modes:
  density: {values: [standard, touch], base: standard, binding: runtime}
  unrelated: {values: [a, b], base: a, binding: runtime}
platforms:
  native: {emit: [json]}
`, "ds/tokens/main.tokens.json": `{
 "gap":{"$type":"dimension","$value":{"value":1,"unit":"rem"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"density:touch":{"value":32,"unit":"px"}}}}},
 "delay":{"$type":"duration","$value":{"value":250,"unit":"ms"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"density:touch":{"value":1,"unit":"s"}}}}},
 "relay":{"$type":"dimension","$value":"{gap}","$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}},
 "base":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},
 "x":{"$type":"number","$value":"{base}","$extensions":{"com.c65llc.airframe":{"tier":"semantic","modes":{"density:touch":2}}}}
}`})
	require.NoError(t, err)
	require.Empty(t, ds)
	return p
}
func TestFigmaCellPartitionKeepsContextualUnitsAndSourceConstraints(t *testing.T) {
	p := figmaCellProject(t)
	baseline, err := projectFigmaValues(p, config.Platform{Name: "figma"})
	require.NoError(t, err)
	input := figmaTypedRecord("gap", "number", "64", "", "")
	original := figmaNormalizedRecord{figmaMappedVariable: input, Type: "dimension", Value: &tokens.Value{Lit: tokens.Dim{V: 4, Unit: "rem"}}}
	cells, err := partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{original}, figmaNormalizationOptions{RemBase: 16})
	require.NoError(t, err)
	require.Len(t, cells, 2)
	assert.Equal(t, config.ModeKey("density:standard"), cells[0].Context)
	assert.Equal(t, tokens.Dim{V: 4, Unit: "rem"}, cells[0].Value.Lit)
	assert.Equal(t, config.ModeKey("density:touch"), cells[1].Context)
	assert.Equal(t, tokens.Dim{V: 64, Unit: "px"}, cells[1].Value.Lit)
	assert.Empty(t, original.Context)
	assert.Equal(t, tokens.Dim{V: 4, Unit: "rem"}, original.Value.Lit)
	fixed := original
	fixed.Context = "density:touch"
	cells, err = partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{fixed}, figmaNormalizationOptions{RemBase: 16})
	require.NoError(t, err)
	require.Len(t, cells, 1)
	assert.Equal(t, tokens.Dim{V: 64, Unit: "px"}, cells[0].Value.Lit)
}
func TestFigmaCellPartitionPreservesUnchangedFlattenedAliasPerCell(t *testing.T) {
	p := figmaCellProject(t)
	platform := config.Platform{Name: "figma"}
	platform.Tokens.Exclude = []string{"base"}
	baseline, err := projectFigmaValues(p, platform)
	require.NoError(t, err)
	original := figmaNormalizedRecord{figmaMappedVariable: figmaTypedRecord("x", "number", "1", "", ""), Type: "number", Value: &tokens.Value{Lit: float64(1)}}
	cells, err := partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{original}, figmaNormalizationOptions{RemBase: 16})
	require.NoError(t, err)
	projected, err := reconcileFigmaProjection(baseline, cells)
	require.NoError(t, err)
	require.Len(t, projected, 2)
	assert.True(t, projected[0].IsValueUnchanged)
	assert.False(t, projected[1].IsValueUnchanged)
	plan, err := planFigmaValues(p.Config, p.Tokens.Tokens["x"], projected)
	require.NoError(t, err)
	assert.False(t, plan.HasDefault)
	assert.Equal(t, float64(1), plan.Modes["density:touch"].Lit)
}
func TestFigmaCellPartitionFollowsUnitDependenciesAndRetainsAliasEdges(t *testing.T) {
	p := figmaCellProject(t)
	baseline, err := projectFigmaValues(p, config.Platform{})
	require.NoError(t, err)
	literal := figmaNormalizedRecord{figmaMappedVariable: figmaTypedRecord("relay", "number", "64", "", ""), Type: "dimension", Value: &tokens.Value{Lit: tokens.Dim{V: 4, Unit: "rem"}}}
	cells, err := partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{literal}, figmaNormalizationOptions{RemBase: 16})
	require.NoError(t, err)
	require.Len(t, cells, 2)
	assert.Equal(t, tokens.Dim{V: 64, Unit: "px"}, cells[1].Value.Lit)
	alias := literal
	alias.Alias = "gap"
	alias.Value = &tokens.Value{Alias: "gap"}
	cells, err = partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{alias}, figmaNormalizationOptions{RemBase: 16})
	require.NoError(t, err)
	require.Len(t, cells, 2)
	assert.Equal(t, "gap", cells[1].Value.Alias)
}

func TestFigmaCellPartitionHandlesDurationUnitsNewTokensAndConditionalCycles(t *testing.T) {
	p := figmaCellProject(t)
	baseline, err := projectFigmaValues(p, config.Platform{})
	require.NoError(t, err)
	delay := figmaNormalizedRecord{figmaMappedVariable: figmaTypedRecord("delay", "number", "0.5", "", ""), Type: "duration", Value: &tokens.Value{Lit: tokens.Duration{V: 500, Unit: "ms"}}}
	fresh := figmaNormalizedRecord{figmaMappedVariable: figmaTypedRecord("fresh", "number", "1", "", ""), Type: "number", Value: &tokens.Value{Lit: float64(1)}}
	cells, err := partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{delay, fresh}, figmaNormalizationOptions{})
	require.NoError(t, err)
	require.Len(t, cells, 3)
	assert.Equal(t, tokens.Duration{V: 500, Unit: "ms"}, cells[0].Value.Lit)
	assert.Equal(t, tokens.Duration{V: 0.5, Unit: "s"}, cells[1].Value.Lit)
	assert.Empty(t, cells[2].Context)
	// The union graph cycles, while standard and touch each resolve without one.
	p.Tokens.Tokens["base"].Modes = map[config.ModeKey]*tokens.Value{"density:touch": {Alias: "x"}}
	assert.Empty(t, p.Tokens.Check())
	baseline, err = projectFigmaValues(p, config.Platform{})
	require.NoError(t, err)
	x := fresh
	x.Token = "x"
	cells, err = partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{x}, figmaNormalizationOptions{})
	require.NoError(t, err)
	assert.Len(t, cells, 2)
}
func TestFigmaCellPartitionRefusesInvalidContextsUnitsAndKeepsCauses(t *testing.T) {
	p := figmaCellProject(t)
	baseline, err := projectFigmaValues(p, config.Platform{})
	require.NoError(t, err)
	record := figmaNormalizedRecord{figmaMappedVariable: figmaTypedRecord("gap", "number", "64", "", ""), Type: "dimension", Value: &tokens.Value{Lit: tokens.Dim{V: 4, Unit: "rem"}}}
	cells, err := partitionFigmaContexts(nil, baseline, []figmaNormalizedRecord{record}, figmaNormalizationOptions{})
	require.Error(t, err)
	assert.Nil(t, cells)
	cells, err = partitionFigmaContexts(p, nil, []figmaNormalizedRecord{record}, figmaNormalizationOptions{})
	require.Error(t, err)
	assert.Nil(t, cells)
	invalid := record
	invalid.Context = "density:unknown"
	cells, err = partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{invalid}, figmaNormalizationOptions{})
	require.Error(t, err)
	assert.Nil(t, cells)
	cells, err = partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{record}, figmaNormalizationOptions{RemBase: 16, Types: map[string]figmaTypeChoice{"gap": {Unit: "rem"}}})
	require.Error(t, err)
	assert.Nil(t, cells)
	assert.ErrorContains(t, err, "density:touch")
	p.Tokens.Tokens["gap"].Modes["density:touch"] = &tokens.Value{Alias: "missing"}
	cells, err = partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{record}, figmaNormalizationOptions{RemBase: 16})
	require.Error(t, err)
	assert.Nil(t, cells)
	var located *FigmaError
	require.ErrorAs(t, err, &located)
	require.NotNil(t, located.Cause)
	assert.ErrorContains(t, located.Cause, "not defined")
	p.Tokens.Tokens["gap"].Modes["density:touch"] = &tokens.Value{Lit: tokens.Duration{V: 1, Unit: "s"}}
	cells, err = partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{record}, figmaNormalizationOptions{RemBase: 16})
	require.Error(t, err)
	assert.Nil(t, cells)
	assert.ErrorContains(t, err, "compatible unit")
	p.Tokens.Tokens["gap"].Modes["density:touch"] = &tokens.Value{Lit: tokens.Dim{V: 1, Unit: "rem"}}
	record.Source.Value = []byte("1e-323")
	record.Context = "density:touch"
	cells, err = partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{record}, figmaNormalizationOptions{RemBase: 16})
	require.Error(t, err)
	assert.Nil(t, cells)
	assert.ErrorContains(t, err, "underflows")
	p.Tokens.Tokens["gap"].Modes["unknown:a"] = &tokens.Value{Lit: tokens.Dim{V: 1, Unit: "rem"}}
	cells, err = partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{record}, figmaNormalizationOptions{RemBase: 16})
	require.Error(t, err)
	assert.Nil(t, cells)
	assert.ErrorContains(t, err, "named axis")
}
func TestFigmaCellPartitionBoundsBeforeAllocatingContextProduct(t *testing.T) {
	p := figmaCellProject(t)
	p.Config.Axes = nil
	old := p.Tokens.Tokens["x"]
	old.Modes = map[config.ModeKey]*tokens.Value{}
	var names []string
	for i := 0; i < 13; i++ {
		name := fmt.Sprintf("axis%d", i)
		names = append(names, name)
		p.Config.Axes = append(p.Config.Axes, config.Axis{Name: name, Values: []string{"a", "b"}, Base: "a"})
		old.Modes[config.ModeKey(name+":b")] = &tokens.Value{Lit: float64(2)}
	}
	record := figmaNormalizedRecord{figmaMappedVariable: figmaTypedRecord("x", "number", "3", "", ""), Type: "number", Value: &tokens.Value{Lit: float64(3)}}
	baseline := &figmaProjection{}
	cells, err := partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{record}, figmaNormalizationOptions{})
	require.Error(t, err)
	assert.Nil(t, cells)
	assert.ErrorContains(t, err, "4096")
	// Fully constrained source cells need no Cartesian expansion here.
	var pairs []string
	for _, name := range names {
		pairs = append(pairs, name+":b")
	}
	record.Context, _ = p.Config.ParseModeKey(strings.Join(pairs, "+"))
	cells, err = partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{record}, figmaNormalizationOptions{})
	require.NoError(t, err)
	require.Len(t, cells, 1)
	record.Context = ""
	p.Config.Axes = p.Config.Axes[:12]
	delete(old.Modes, "axis12:b")
	records := make([]figmaNormalizedRecord, 25)
	for i := range records {
		name := fmt.Sprintf("expanded%d", i)
		token := *old
		token.Name = name
		p.Tokens.Tokens[name] = &token
		records[i] = record
		records[i].Token = name
		records[i].Source.Name = name
	}
	cells, err = partitionFigmaContexts(p, baseline, records, figmaNormalizationOptions{})
	require.Error(t, err)
	assert.Nil(t, cells)
	assert.ErrorContains(t, err, "100000")
	p.Config.Axes[0].Values = nil
	cells, err = partitionFigmaContexts(p, baseline, []figmaNormalizedRecord{record}, figmaNormalizationOptions{})
	require.Error(t, err)
	assert.Nil(t, cells)
}

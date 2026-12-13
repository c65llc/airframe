// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"fmt"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func figmaEditRecord(context config.ModeKey, value *tokens.Value, unchanged bool) figmaProjectedRecord {
	return figmaProjectedRecord{figmaNormalizedRecord: figmaNormalizedRecord{figmaMappedVariable: figmaMappedVariable{Token: "x", Context: context, File: "Appearance/dark.json", Source: figmaVariable{Name: "x"}}, Type: "number", Value: value}, IsValueUnchanged: unchanged}
}
func figmaEditNumber(value float64) *tokens.Value { return &tokens.Value{Lit: value} }
func figmaEditConfig() *config.Config {
	return &config.Config{Axes: []config.Axis{
		{Name: "appearance", Values: []string{"light", "dark"}, Base: "light", Web: config.WebMode{Attr: "data-appearance"}},
		{Name: "density", Values: []string{"standard", "touch"}, Base: "standard", Web: config.WebMode{Attr: "data-density"}},
	}}
}
func TestFigmaContextEditsPreserveEveryUnselectedAuthoredValue(t *testing.T) {
	cfg := figmaEditConfig()
	old := &tokens.Token{Name: "x", Default: figmaEditNumber(1), Modes: map[config.ModeKey]*tokens.Value{"appearance:dark": figmaEditNumber(2), "appearance:dark+density:touch": {Alias: "primitive"}}}
	for _, test := range []struct {
		context  config.ModeKey
		expected []any
	}{
		{"appearance:dark+density:standard", []any{float64(1), float64(1), float64(9), "primitive"}},
		{"appearance:light+density:standard", []any{float64(9), float64(1), float64(2), "primitive"}},
		{"appearance:dark", []any{float64(1), float64(1), float64(9), float64(9)}},
		{"", []any{float64(9), float64(9), float64(9), float64(9)}},
	} {
		t.Run(string(test.context), func(t *testing.T) {
			plan, err := planFigmaValues(cfg, old, []figmaProjectedRecord{figmaEditRecord(test.context, figmaEditNumber(9), false)})
			require.NoError(t, err)
			proposed := *old
			proposed.Modes = map[config.ModeKey]*tokens.Value{}
			for k, v := range old.Modes {
				proposed.Modes[k] = v
			}
			if plan.HasDefault {
				proposed.Default = plan.Default
			}
			for k, v := range plan.Modes {
				proposed.Modes[k] = v
			}
			set := &tokens.Set{Tokens: map[string]*tokens.Token{"x": &proposed}}
			for i, ctx := range cfg.Contexts([]string{"appearance", "density"}) {
				v, _ := set.ValueFor("x", ctx)
				if alias, ok := test.expected[i].(string); ok {
					assert.Equal(t, alias, v.Alias)
				} else {
					assert.Equal(t, test.expected[i], v.Lit)
				}
			}
			assert.Equal(t, float64(1), old.Default.Lit)
			assert.Equal(t, "primitive", old.Modes["appearance:dark+density:touch"].Alias)
			for k := range plan.Modes {
				_, _, restricted := cfg.RestrictedBasePair(k)
				assert.False(t, restricted, k)
			}
		})
	}
}
func TestFigmaContextEditsKeepUnchangedProjectionAndNewTokenFallback(t *testing.T) {
	cfg := figmaEditConfig()
	old := &tokens.Token{Name: "x", Default: &tokens.Value{Alias: "original"}, Modes: map[config.ModeKey]*tokens.Value{}}
	plan, err := planFigmaValues(cfg, old, []figmaProjectedRecord{figmaEditRecord("", figmaEditNumber(5), true)})
	require.NoError(t, err)
	assert.False(t, plan.HasDefault)
	assert.Empty(t, plan.Modes)
	plan, err = planFigmaValues(cfg, nil, []figmaProjectedRecord{figmaEditRecord("appearance:light", figmaEditNumber(5), false)})
	require.NoError(t, err)
	assert.True(t, plan.HasDefault)
	assert.Equal(t, float64(5), plan.Default.Lit)
	assert.Empty(t, plan.Modes)
	for _, records := range [][]figmaProjectedRecord{
		{figmaEditRecord("appearance:dark", figmaEditNumber(5), false)},
		{figmaEditRecord("", figmaEditNumber(5), true)},
	} {
		plan, err = planFigmaValues(cfg, nil, records)
		require.Error(t, err)
		assert.Nil(t, plan)
	}
}

func TestFigmaContextEditsRejectInvalidAndConflictingPlans(t *testing.T) {
	cfg := figmaEditConfig()
	old := &tokens.Token{Name: "x", Default: figmaEditNumber(1)}
	for _, test := range []struct {
		name    string
		cfg     *config.Config
		old     *tokens.Token
		records []figmaProjectedRecord
	}{
		{"missing config", nil, old, []figmaProjectedRecord{figmaEditRecord("", figmaEditNumber(2), false)}},
		{"missing records", cfg, old, nil},
		{"missing token name", cfg, old, []figmaProjectedRecord{{}}},
		{"wrong existing token", cfg, &tokens.Token{Name: "other"}, []figmaProjectedRecord{figmaEditRecord("", figmaEditNumber(2), false)}},
		{"invalid existing mode", cfg, &tokens.Token{Name: "x", Modes: map[config.ModeKey]*tokens.Value{"unknown:bad": figmaEditNumber(2)}}, []figmaProjectedRecord{figmaEditRecord("", figmaEditNumber(2), false)}},
		{"missing value", cfg, old, []figmaProjectedRecord{figmaEditRecord("", nil, false)}},
		{"invalid incoming mode", cfg, old, []figmaProjectedRecord{figmaEditRecord("appearance:sepia", figmaEditNumber(2), false)}},
		{"noncanonical mode", cfg, old, []figmaProjectedRecord{figmaEditRecord("density:touch+appearance:dark", figmaEditNumber(2), false)}},
		{"base conflict", cfg, old, []figmaProjectedRecord{figmaEditRecord("", figmaEditNumber(2), false), figmaEditRecord("appearance:light", figmaEditNumber(3), false)}},
		{"nonbase conflict", cfg, old, []figmaProjectedRecord{figmaEditRecord("appearance:dark", figmaEditNumber(2), false), figmaEditRecord("density:touch", figmaEditNumber(3), false)}},
		{"unchanged guard conflict", cfg, old, []figmaProjectedRecord{figmaEditRecord("", figmaEditNumber(2), false), figmaEditRecord("appearance:dark", figmaEditNumber(1), true)}},
		{"missing existing context", cfg, &tokens.Token{Name: "x", Modes: map[config.ModeKey]*tokens.Value{"appearance:light": figmaEditNumber(1)}}, []figmaProjectedRecord{figmaEditRecord("appearance:light", figmaEditNumber(2), false)}},
		{"inherited write", cfg, &tokens.Token{Name: "x", Layer: tokens.LayerBase, Default: figmaEditNumber(1)}, []figmaProjectedRecord{figmaEditRecord("", figmaEditNumber(2), false)}},
	} {
		t.Run(test.name, func(t *testing.T) {
			plan, err := planFigmaValues(test.cfg, test.old, test.records)
			require.Error(t, err)
			assert.Nil(t, plan)
			assert.ErrorContains(t, err, "retry")
		})
	}
	mismatched := figmaEditRecord("", figmaEditNumber(2), false)
	mismatched.Token = "other"
	plan, err := planFigmaValues(cfg, old, []figmaProjectedRecord{figmaEditRecord("", figmaEditNumber(2), false), mismatched})
	require.Error(t, err)
	assert.Nil(t, plan)
}
func TestFigmaContextEditsBoundExpansionBeforeAllocating(t *testing.T) {
	cfg := figmaEditConfig()
	cfg.Axes[0].Values = make([]string, 4097)
	plan, err := planFigmaValues(cfg, &tokens.Token{Name: "x", Default: figmaEditNumber(1), Modes: map[config.ModeKey]*tokens.Value{"appearance:light": figmaEditNumber(2)}}, []figmaProjectedRecord{figmaEditRecord("", figmaEditNumber(2), false)})
	// The existing constraint must be valid before exercising the product limit.
	assert.Nil(t, plan)
	require.Error(t, err)
	cfg.Axes[0].Values[0] = "light"
	plan, err = planFigmaValues(cfg, &tokens.Token{Name: "x", Default: figmaEditNumber(1), Modes: map[config.ModeKey]*tokens.Value{"appearance:light": figmaEditNumber(2)}}, []figmaProjectedRecord{figmaEditRecord("", figmaEditNumber(2), false)})
	assert.Nil(t, plan)
	assert.ErrorContains(t, err, "4096")
	records := make([]figmaProjectedRecord, 32769)
	for i := range records {
		records[i] = figmaEditRecord("", figmaEditNumber(2), false)
	}
	plan, err = planFigmaValues(figmaEditConfig(), nil, records)
	assert.Nil(t, plan)
	assert.ErrorContains(t, err, "65536")
}
func TestFigmaContextEditsPreserveDerivedAndNativeBaseDefinitions(t *testing.T) {
	p := figmaProjectionProject(t)
	old := p.Tokens.Tokens["derived"]
	before := old.Default
	record := figmaEditRecord("appearance:dark", &tokens.Value{Alias: "wide"}, false)
	record.Token = "derived"
	plan, err := planFigmaValues(p.Config, old, []figmaProjectedRecord{record})
	require.NoError(t, err)
	assert.False(t, plan.HasDefault)
	assert.Same(t, before, old.Default)
	assert.NotNil(t, before.Derive)
	assert.Nil(t, plan.Modes["appearance:dark"].Derive)
	cfg := figmaEditConfig()
	cfg.Axes[0].Web = config.WebMode{}
	cfg.Axes[1].Web = config.WebMode{}
	native := &tokens.Token{Name: "x", Default: figmaEditNumber(1), Modes: map[config.ModeKey]*tokens.Value{"appearance:light+density:standard": figmaEditNumber(2)}}
	plan, err = planFigmaValues(cfg, native, []figmaProjectedRecord{figmaEditRecord("appearance:light+density:standard", figmaEditNumber(9), false)})
	require.NoError(t, err)
	assert.False(t, plan.HasDefault)
	require.Len(t, plan.Modes, 1)
	assert.Equal(t, float64(9), plan.Modes["appearance:light+density:standard"].Lit)
	assert.Equal(t, float64(1), native.Default.Lit)
	native.Layer = tokens.LayerBase
	plan, err = planFigmaValues(cfg, native, []figmaProjectedRecord{figmaEditRecord("", figmaEditNumber(9), true)})
	require.NoError(t, err)
	assert.Empty(t, plan.Modes)
	// Base values need not be the first configured values.
	cfg = figmaEditConfig()
	cfg.Axes[0].Values = []string{"dark", "light"}
	plan, err = planFigmaValues(cfg, nil, []figmaProjectedRecord{figmaEditRecord("appearance:light", figmaEditNumber(9), false), figmaEditRecord("appearance:dark", figmaEditNumber(2), false)})
	require.NoError(t, err)
	assert.Equal(t, float64(9), plan.Default.Lit)
	assert.Equal(t, float64(2), plan.Modes["appearance:dark"].Lit)
	assert.True(t, sameFigmaAuthoredValue(nil, nil))
	assert.False(t, sameFigmaAuthoredValue(nil, before))
	assert.True(t, sameFigmaAuthoredValue(&tokens.Value{Lit: float64(2), Line: 1}, &tokens.Value{Lit: float64(2), Line: 100}))
}

func TestFigmaContextEditsBoundExistingAndGuardComparisons(t *testing.T) {
	cfg := &config.Config{Axes: []config.Axis{{Name: "variant", Base: "v0"}}}
	old := &tokens.Token{Name: "x", Default: figmaEditNumber(1), Modes: map[config.ModeKey]*tokens.Value{}}
	for i := 0; i < 200; i++ {
		name := fmt.Sprintf("v%d", i)
		cfg.Axes[0].Values = append(cfg.Axes[0].Values, name)
		old.Modes[config.ModeKey("variant:"+name)] = figmaEditNumber(2)
	}
	plan, err := planFigmaValues(cfg, old, []figmaProjectedRecord{figmaEditRecord("", figmaEditNumber(3), false)})
	assert.Nil(t, plan)
	require.Error(t, err)
	assert.ErrorContains(t, err, "65536")
}

func TestFigmaContextEditsGuardEqualSpecificityIntersections(t *testing.T) {
	cfg := figmaEditConfig()
	old := &tokens.Token{Name: "x", Default: figmaEditNumber(1), Modes: map[config.ModeKey]*tokens.Value{"appearance:dark": figmaEditNumber(2)}}
	plan, err := planFigmaValues(cfg, old, []figmaProjectedRecord{figmaEditRecord("appearance:light+density:standard", figmaEditNumber(9), false)})
	require.NoError(t, err)
	proposed := *old
	proposed.Default = plan.Default
	proposed.Modes = map[config.ModeKey]*tokens.Value{}
	for k, v := range old.Modes {
		proposed.Modes[k] = v
	}
	for k, v := range plan.Modes {
		proposed.Modes[k] = v
	}
	set := &tokens.Set{Tokens: map[string]*tokens.Token{"x": &proposed}, Order: []string{"x"}}
	assert.Empty(t, set.Check(), "the plan must preserve a valid mode graph")
	require.Contains(t, plan.Modes, config.ModeKey("appearance:dark+density:touch"))
	assert.Equal(t, float64(2), plan.Modes["appearance:dark+density:touch"].Lit)
}

func TestFigmaContextEditsPreserveValidGraphsAcrossConstraintMatrix(t *testing.T) {
	for _, nativeAppearance := range []bool{false, true} {
		for _, nativeDensity := range []bool{false, true} {
			cfg := figmaEditConfig()
			if nativeAppearance {
				cfg.Axes[0].Web = config.WebMode{}
			}
			if nativeDensity {
				cfg.Axes[1].Web = config.WebMode{}
			}
			for _, modes := range []map[config.ModeKey]*tokens.Value{
				{}, {"appearance:dark": figmaEditNumber(2)}, {"density:touch": figmaEditNumber(3)},
				{"appearance:dark": figmaEditNumber(2), "density:touch": figmaEditNumber(2)},
				{"appearance:dark": figmaEditNumber(2), "density:touch": figmaEditNumber(3), "appearance:dark+density:touch": figmaEditNumber(4)},
			} {
				for _, constraint := range []config.ModeKey{"", "appearance:light", "appearance:dark", "density:standard", "density:touch", "appearance:light+density:standard", "appearance:light+density:touch", "appearance:dark+density:standard", "appearance:dark+density:touch"} {
					old := &tokens.Token{Name: "x", Default: figmaEditNumber(1), Modes: modes}
					plan, err := planFigmaValues(cfg, old, []figmaProjectedRecord{figmaEditRecord(constraint, figmaEditNumber(9), false)})
					require.NoError(t, err)
					proposed := *old
					proposed.Modes = map[config.ModeKey]*tokens.Value{}
					for k, v := range modes {
						proposed.Modes[k] = v
					}
					for k, v := range plan.Modes {
						proposed.Modes[k] = v
					}
					if plan.HasDefault {
						proposed.Default = plan.Default
					}
					before := &tokens.Set{Tokens: map[string]*tokens.Token{"x": old}}
					after := &tokens.Set{Tokens: map[string]*tokens.Token{"x": &proposed}, Order: []string{"x"}}
					require.Empty(t, after.Check(), "native=%v/%v source=%v constraint=%s", nativeAppearance, nativeDensity, modes, constraint)
					for _, context := range cfg.Contexts([]string{"appearance", "density"}) {
						want, _ := before.ValueFor("x", context)
						if constraint.Matches(context) {
							want = figmaEditNumber(9)
						}
						got, _ := after.ValueFor("x", context)
						assert.True(t, tokens.SameValue(want, got), "context=%v constraint=%s", context, constraint)
					}
				}
			}
		}
	}
}

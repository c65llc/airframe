// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"encoding/json"
	"fmt"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

const calculatedSource = `{
 "unit":{"$type":"dimension","$value":{"value":2,"unit":"px"},"$extensions":{"com.c65llc.airframe":{"modes":{"appearance:dark":{"value":4,"unit":"px"}}}}},
 "step":{"$type":"dimension","$value":{"from":"{unit}","expression":"value * 2"}},
 "large":{"$type":"dimension","$value":{"from":"{step}","expression":"value * 3"}},
 "alias":{"$type":"dimension","$value":"{large}"},
 "delay":{"$type":"duration","$value":{"value":200,"unit":"ms"}},
 "fast":{"$type":"duration","$value":{"from":"{delay}","expression":"value / 2"}},
 "ratio":{"$type":"number","$value":0.5},
 "full":{"$type":"number","$value":{"from":"{ratio}","expression":"min(1, value * 2)"}}
}`

func TestCalculatedSourcesResolveAcrossModes(t *testing.T) {
	set := mustParse(t, map[string]string{"a.tokens.json": calculatedSource})
	require.Empty(t, set.Check())
	for _, tc := range []struct {
		mode string
		want float64
	}{{"light", 12}, {"dark", 24}} {
		value, err := set.Resolve("alias", config.Context{"appearance": tc.mode})
		require.NoError(t, err)
		assert.Equal(t, Dim{tc.want, "px"}, value.Lit)
		again, err := set.Resolve("alias", config.Context{"appearance": tc.mode})
		require.NoError(t, err)
		assert.Same(t, value, again)
	}
	value, err := set.Resolve("fast", nil)
	require.NoError(t, err)
	assert.Equal(t, Duration{100, "ms"}, value.Lit)
	value, err = set.Resolve("full", nil)
	require.NoError(t, err)
	assert.Equal(t, 1.0, value.Lit)
	source := set.Tokens["step"].Default
	require.NotNil(t, source.Calculate)
	assert.Equal(t, "unit", source.Alias)
	require.Len(t, source.Refs(), 1)
	var doc any
	require.NoError(t, json.Unmarshal([]byte(calculatedSource), &doc))
	assert.Empty(t, schema.Validate("tokens", doc))
}

func TestCalculatedSourceValidationAndEquality(t *testing.T) {
	for _, tc := range []struct{ old, replacement, rule string }{
		{`"{unit}"`, `"{missing}"`, "alias-unresolved"},
		{`"{unit}"`, `"{ratio}"`, "alias-type-mismatch"},
		{`"{unit}"`, `"{step}"`, "alias-cycle"},
		{`"value * 2"`, `"value / 0"`, "schema-invalid"},
		{`"value * 2"`, `"value + 2"`, "schema-invalid"},
	} {
		t.Run(tc.rule+tc.replacement, func(t *testing.T) {
			set := mustParse(t, map[string]string{"a.tokens.json": strings.Replace(calculatedSource, tc.old, tc.replacement, 1)})
			assert.Contains(t, strings.Join(rules(set.Check()), ","), tc.rule)
		})
	}
	a := mustParse(t, map[string]string{"a.tokens.json": calculatedSource}).Tokens["step"].Default
	b := mustParse(t, map[string]string{"a.tokens.json": strings.Replace(calculatedSource, "value * 2", "value * 3", 1)}).Tokens["step"].Default
	assert.True(t, SameValue(a, a))
	assert.False(t, SameValue(a, b))
	assert.False(t, SameValue(a, &Value{Alias: "unit"}))
}

func TestCalculatedChecksModeSpecificFailuresAndBounds(t *testing.T) {
	set := mustParse(t, map[string]string{"a.tokens.json": strings.Replace(calculatedSource, `"value":4`, `"value":0`, 1)})
	calculation := calculationForTest(t, "dimension", "value / value * value")
	set.Tokens["step"].Default.Calculate = calculation
	assert.Contains(t, strings.Join(rules(set.Check()), ","), "schema-invalid")
	for i := 0; i < 13; i++ {
		name := fmt.Sprintf("axis%d", i)
		set.axes = append(set.axes, config.Axis{Name: name, Values: []string{"one", "two"}})
		set.Tokens["unit"].Modes[config.ModeKey(name+":two")] = &Value{Lit: Dim{2, "px"}}
	}
	findings := set.calculationProblems()
	require.NotEmpty(t, findings)
	assert.Contains(t, findings[0].Message, "4096")
}

func TestCalculatedRecipesCannotHideInsideCompositeProperties(t *testing.T) {
	source := `{"b":{"$type":"border","$value":{"color":{"colorSpace":"oklch","components":[0,0,0]},"width":{"from":"{unit}","expression":"value * 2"},"style":"solid"}}}`
	_, findings := parse(t, map[string]string{"a.tokens.json": source})
	require.NotEmpty(t, findings)
	assert.Contains(t, findings[0].Message, "alias a calculated token")
}

func TestCalculatedValidationChecksPartialExporterContexts(t *testing.T) {
	set := mustParse(t, map[string]string{"a.tokens.json": `{
 "source":{"$type":"number","$value":0,"$extensions":{"com.c65llc.airframe":{"modes":{"density:compact":2,"density:standard":3,"density:relaxed":4}}}},
 "result":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"modes":{"appearance:dark":{"from":"{source}","expression":"1 / value"}}}}}
 }`})
	findings := set.Check()
	require.NotEmpty(t, findings)
	assert.Contains(t, strings.Join(rules(findings), ","), "schema-invalid")
	assert.Contains(t, findings[0].Message, "appearance:dark")
	assert.Contains(t, findings[0].Message, "division by zero")
}

func TestCalculatedContextClosureIncludesPartialsAndKeepsItsBound(t *testing.T) {
	set := mustParse(t, map[string]string{"a.tokens.json": `{"source":{"$type":"number","$value":1},"result":{"$type":"number","$value":{"from":"{source}","expression":"value * 2"}}}`})
	source := set.Tokens["source"]
	for i := 0; i < 6; i++ {
		for _, option := range []string{"one", "two", "three"} {
			source.Modes[config.ModeKey(fmt.Sprintf("axis%d:%s", i, option))] = &Value{Lit: float64(1)}
		}
	}
	source.Modes["axis0:one+axis1:one"] = &Value{Lit: float64(1)}
	contexts, bounded := set.calculationContexts("result")
	require.True(t, bounded)
	assert.Len(t, contexts, 4096)
	require.Empty(t, set.calculationProblems())
	source.Modes["extra:one"] = &Value{Lit: float64(1)}
	findings := set.calculationProblems()
	require.Len(t, findings, 1)
	assert.Contains(t, findings[0].Message, "4096")
}

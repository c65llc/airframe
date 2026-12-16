// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/css"
	"github.com/c65llc/airframe/internal/diag"
)

func planFixture(t *testing.T, sheet string) CSSPlan {
	t.Helper()
	dir := filepath.Join("..", "..", "testdata", "import")
	cfgData, err := os.ReadFile(filepath.Join(dir, "airframe.yaml"))
	require.NoError(t, err)
	if sheet == "" {
		data, err := os.ReadFile(filepath.Join(dir, "theme.css"))
		require.NoError(t, err)
		sheet = string(data)
	}
	sh, ds := css.Parse("theme.css", []byte(sheet))
	return PlanCSS(loadConfig(t, string(cfgData)), cfgData, []*css.Sheet{sh}, ds)
}

func TestPlanCSSProvesTheFixtureEquivalent(t *testing.T) {
	plan := planFixture(t, "")
	assert.False(t, plan.Failed)
	assert.Regexp(t, `^imported \d+ tokens from \d+ declarations \(\d+ non-custom ignored\); equivalent in \d+ environments across \d+ properties$`, plan.Summary)
	assert.Contains(t, plan.Files, "design-system/tokens/primitive.tokens.json")
	for _, d := range plan.Diagnostics {
		assert.NotEqual(t, diag.Error, d.Severity, d.Message)
	}
}

func TestPlanCSSStopsAtImportErrors(t *testing.T) {
	plan := planFixture(t, ":root { --a: var(--missing); }\n")
	assert.True(t, plan.Failed)
	assert.Contains(t, plan.Summary, "equivalence not checked (import errors)")
	assert.NotEmpty(t, plan.Diagnostics)
}

func TestCSSLeftoversNamesExistingAndStaleTargets(t *testing.T) {
	there := map[string]bool{"ds/tokens/primitive.tokens.json": true, "ds/tokens/semantic.tokens.json": true}
	exists := func(name string) (bool, error) { return there[name], nil }
	existing, stale, err := CSSLeftovers("ds", map[string][]byte{"ds/tokens/primitive.tokens.json": nil}, exists)
	require.NoError(t, err)
	assert.Equal(t, []string{"ds/tokens/primitive.tokens.json", "ds/tokens/semantic.tokens.json"}, existing)
	assert.Equal(t, []string{"ds/tokens/semantic.tokens.json"}, stale)

	existing, stale, err = CSSLeftovers("ds", nil, func(name string) (bool, error) { return name == "ds/tokens/semantic.tokens.json", nil })
	require.NoError(t, err)
	assert.Equal(t, []string{"ds/tokens/semantic.tokens.json"}, existing)
	assert.Equal(t, existing, stale)

	_, _, err = CSSLeftovers("ds", nil, func(string) (bool, error) { return false, errors.New("denied") })
	assert.EqualError(t, err, "denied")
}

func planYAML(t *testing.T, yaml, sheet string) CSSPlan {
	t.Helper()
	sh, ds := css.Parse("theme.css", []byte(sheet))
	return PlanCSS(loadConfig(t, yaml), []byte(yaml), []*css.Sheet{sh}, ds)
}

func TestPlanCSSSaysWhyTheCheckFailed(t *testing.T) {
	const modes = "version: 1\ncontent: design-system\nmodes:\n  appearance: {values: [light, dark], binding: runtime, web: {light: \":root\", dark: [\"@media (prefers-color-scheme: dark) :root:not([data-theme='light'])\", \":root[data-theme='dark']\"]}}\n"
	const sheet = ":root { --ink: #000; }\n:root[data-theme='dark'] { --ink: #fff; }\n"
	differs := planYAML(t, modes+"platforms:\n  web: {emit: css}\n", sheet)
	assert.True(t, differs.Failed)
	assert.Regexp(t, `; not equivalent: compared \d+ environments across 1 properties$`, differs.Summary)

	nothing := planYAML(t, modes+"platforms:\n  json: {emit: [json]}\n", sheet)
	assert.True(t, nothing.Failed)
	assert.Contains(t, nothing.Summary, "; equivalence not checked (check errors)")
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func contrastRuleFiles() project.MemFS {
	return project.MemFS{
		"airframe.yaml":              "version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light, dark], base: light, binding: runtime}\nplatforms:\n  web: {emit: [css], out: {css: generated.css}}\n",
		"ds/tokens/main.tokens.json": `{"ink":{"$type":"color","$value":{"colorSpace":"srgb","components":[0,0,0]}},"surface":{"$type":"color","$value":{"colorSpace":"srgb","components":[1,1,1]}}}`,
		"ds/invariants.yaml":         "# keep the policy comment\n- id: body\n  kind: contrast\n  fg: ink\n  bg: surface # keep the background comment\n  min: 4.5\n  forEach: appearance\n- id: neutral\n  kind: max-chroma\n  only: [surface]\n  max: 0.1\n",
	}
}

func contrastRuleSet() map[string]json.RawMessage {
	return map[string]json.RawMessage{"fg": json.RawMessage(`"ink"`), "bg": json.RawMessage(`"surface"`), "min": json.RawMessage(`4.5`), "forEach": json.RawMessage(`["appearance"]`)}
}

func TestContrastRulePlansCreateEditRemoveWithoutMutatingTheirInputs(t *testing.T) {
	files := contrastRuleFiles()
	original := maps.Clone(files)
	plan, err := PlanContrastRuleSet(files, ContrastRuleSetArgs{ID: "error-text", Create: true, Set: contrastRuleSet()})
	require.NoError(t, err)
	require.Empty(t, plan.Refused, "%s", plan.Lint)
	assert.Equal(t, original, files)
	require.Contains(t, plan.Sources, "ds/invariants.yaml")
	assert.Contains(t, string(plan.Sources["ds/invariants.yaml"]), "# keep the policy comment")
	assert.Contains(t, string(plan.Sources["ds/invariants.yaml"]), "# keep the background comment")
	assert.NotEmpty(t, plan.Outputs["generated.css"])
	for name, data := range plan.Sources {
		files[name] = string(data)
	}
	rules, err := ContrastRules(files)
	require.NoError(t, err)
	require.Len(t, rules, 2)
	assert.Equal(t, "body", rules[0].ID)
	assert.Equal(t, "error-text", rules[1].ID)
	assert.Equal(t, "ds/invariants.yaml", rules[1].File)
	assert.False(t, rules[1].Inherited)
	assert.NotEmpty(t, rules[1].RecordVersion)
	assert.Equal(t, rules[1].RecordVersion, plan.RecordVersion, "A planned edit returns the same record version a reopen reads")
	plan, err = PlanContrastRuleSet(files, ContrastRuleSetArgs{ID: "body", Set: map[string]json.RawMessage{"min": json.RawMessage(`7`)}})
	require.NoError(t, err)
	require.Empty(t, plan.Refused)
	assert.Contains(t, string(plan.Sources["ds/invariants.yaml"]), "forEach: appearance")
	for name, data := range plan.Sources {
		files[name] = string(data)
	}
	plan, err = PlanContrastRuleSet(files, ContrastRuleSetArgs{ID: "error-text", Remove: true})
	require.NoError(t, err)
	require.Empty(t, plan.Refused)
	assert.Empty(t, plan.RecordVersion, "A removed rule has no live version")
	for name, data := range plan.Sources {
		files[name] = string(data)
	}
	loaded, diagnostics, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, diagnostics)
	require.Len(t, loaded.Invariants, 2)
	assert.Equal(t, "body", loaded.Invariants[0].ID)
	assert.Equal(t, float64(7), loaded.Invariants[0].Min)
	assert.Equal(t, "neutral", loaded.Invariants[1].ID)
	assert.Equal(t, "max-chroma", loaded.Invariants[1].Kind)
}

func TestContrastRulePlansRefuseInvalidOrAmbiguousEdits(t *testing.T) {
	for _, args := range []ContrastRuleSetArgs{
		{ID: "body", Create: true, Set: contrastRuleSet()},
		{ID: "missing", Set: contrastRuleSet()},
		{ID: "missing", Remove: true},
		{ID: "neutral", Remove: true},
		{ID: "body", Remove: true, Set: contrastRuleSet()},
		{ID: "body", Set: map[string]json.RawMessage{"min": json.RawMessage(`"large"`)}},
		{ID: "body", Set: map[string]json.RawMessage{"fg": json.RawMessage(`"missing"`)}},
		{ID: "body", Set: map[string]json.RawMessage{"bg": json.RawMessage(`[]`)}},
		{ID: "body", Set: map[string]json.RawMessage{"forEach": json.RawMessage(`["unknown"]`)}},
		{ID: "body", Set: map[string]json.RawMessage{"kind": json.RawMessage(`"max-chroma"`)}},
	} {
		t.Run(string(args.ID)+"/"+stringMustJSON(t, args), func(t *testing.T) {
			files := contrastRuleFiles()
			before := maps.Clone(files)
			plan, err := PlanContrastRuleSet(files, args)
			if err == nil {
				require.NotNil(t, plan)
				assert.NotEmpty(t, plan.Refused)
				assert.Empty(t, plan.Outputs)
			}
			assert.Equal(t, before, files)
		})
	}
}

func stringMustJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	require.NoError(t, err)
	return string(data)
}

func TestContrastRuleVersionsIgnoreUnrelatedRulesAndRejectStaleEdits(t *testing.T) {
	files := contrastRuleFiles()
	rules, err := ContrastRules(files)
	require.NoError(t, err)
	version := rules[0].RecordVersion
	plan, err := PlanContrastRuleSet(files, ContrastRuleSetArgs{ID: "error-text", Create: true, Set: contrastRuleSet()})
	require.NoError(t, err)
	for name, data := range plan.Sources {
		files[name] = string(data)
	}
	rules, err = ContrastRules(files)
	require.NoError(t, err)
	assert.Equal(t, version, rules[0].RecordVersion)
	plan, err = PlanContrastRuleSet(files, ContrastRuleSetArgs{ID: "body", BaseVersion: version, Set: map[string]json.RawMessage{"min": json.RawMessage(`7`)}})
	require.NoError(t, err)
	require.Empty(t, plan.Refused)
	for name, data := range plan.Sources {
		files[name] = string(data)
	}
	before := maps.Clone(files)
	plan, err = PlanContrastRuleSet(files, ContrastRuleSetArgs{ID: "body", BaseVersion: version, Remove: true})
	require.ErrorContains(t, err, "conflict")
	assert.Nil(t, plan)
	assert.Equal(t, before, files)
}

func TestContrastRuleCreationHandlesMissingFileAndRetainsFailingLint(t *testing.T) {
	files := contrastRuleFiles()
	delete(files, "ds/invariants.yaml")
	fields := contrastRuleSet()
	fields["fg"] = json.RawMessage(`"surface"`)
	plan, err := PlanContrastRuleSet(files, ContrastRuleSetArgs{ID: "error-text", Create: true, Set: fields})
	require.NoError(t, err)
	require.Empty(t, plan.Refused)
	assert.Contains(t, string(plan.Lint), "contrast-below")
	assert.Contains(t, string(plan.Sources["ds/invariants.yaml"]), "kind: contrast")
	_, exists := files["ds/invariants.yaml"]
	assert.False(t, exists)
}

func TestContrastRuleReaderMarksInheritedRulesAndPlannerRefusesBaseWrites(t *testing.T) {
	base := contrastRuleFiles()
	delete(base, "generated.css")
	previous := project.DefaultBase
	project.DefaultBase = memBase{base}
	t.Cleanup(func() { project.DefaultBase = previous })
	files := project.MemFS{
		"airframe.yaml":               "version: 1\ncontent: ds\nextends: {name: foundation, repo: 'https://github.com/c65llc/airframe', commit: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa}\nplatforms:\n  web: {emit: [css], out: {css: generated.css}}\n",
		"ds/tokens/local.tokens.json": `{"local":{"$type":"number","$value":1}}`,
	}
	before := maps.Clone(files)
	baseBefore := maps.Clone(base)
	rules, err := ContrastRules(files)
	require.NoError(t, err)
	require.Len(t, rules, 1)
	assert.True(t, rules[0].Inherited)
	assert.Equal(t, "body", rules[0].ID)
	assert.JSONEq(t, `"surface"`, string(rules[0].Set["bg"]))
	plan, err := PlanContrastRuleSet(files, ContrastRuleSetArgs{ID: "body", Set: map[string]json.RawMessage{"min": json.RawMessage(`7`)}})
	require.ErrorContains(t, err, "inherited")
	assert.Nil(t, plan)
	assert.Equal(t, before, files)
	assert.Equal(t, baseBefore, base)
}

func TestContrastRuleRenamePreservesOtherPoliciesAndGuardsTheNewIdentity(t *testing.T) {
	files := contrastRuleFiles()
	before := maps.Clone(files)
	rules, err := ContrastRules(files)
	require.NoError(t, err)
	plan, err := PlanContrastRuleSet(files, ContrastRuleSetArgs{ID: "body", BaseVersion: rules[0].RecordVersion, Set: map[string]json.RawMessage{"id": json.RawMessage(`"error-café"`), "min": json.RawMessage(`7`)}})
	require.NoError(t, err)
	require.Empty(t, plan.Refused)
	assert.Equal(t, before, files)
	for name, data := range plan.Sources {
		files[name] = string(data)
	}
	renamed, err := ContrastRules(files)
	require.NoError(t, err)
	require.Len(t, renamed, 1)
	assert.Equal(t, "error-café", renamed[0].ID)
	assert.Equal(t, renamed[0].RecordVersion, plan.RecordVersion)
	assert.Contains(t, files["ds/invariants.yaml"], "# keep the background comment")
	assert.Contains(t, files["ds/invariants.yaml"], "id: neutral")
	for _, value := range []string{`"neutral"`, `""`, `null`, `7`} {
		stable := maps.Clone(files)
		refused, err := PlanContrastRuleSet(files, ContrastRuleSetArgs{ID: "error-café", Set: map[string]json.RawMessage{"id": json.RawMessage(value)}})
		if err == nil {
			require.NotNil(t, refused)
			assert.NotEmpty(t, refused.Refused)
		}
		assert.Equal(t, stable, files)
	}
}

func TestContrastRulePreservationFixtureStartsWithValidPolicies(t *testing.T) {
	plan, err := PlanContrastRuleSet(contrastRuleFiles(), ContrastRuleSetArgs{ID: "body", Set: map[string]json.RawMessage{"min": json.RawMessage(`4.5`)}})
	require.NoError(t, err)
	require.Empty(t, plan.Refused)
	assert.NotContains(t, string(plan.Lint), "schema-invalid", "Unrelated-policy preservation must exercise a valid policy, not silently carry an invalid fixture")
}

func TestContrastRulePlansRejectAdditionalYAMLDocumentsWithoutDroppingSource(t *testing.T) {
	for name, suffix := range map[string]string{
		"valid second document":     "---\n- id: preserve-this\n  kind: max-chroma\n  only: [surface]\n  max: 0.1\n",
		"empty second document":     "---\n",
		"malformed second document": "---\n[unterminated\n",
	} {
		for operation, request := range map[string]ContrastRuleSetArgs{
			"create": {ID: "new-policy", Create: true, Set: contrastRuleSet()},
			"edit":   {ID: "body", Set: map[string]json.RawMessage{"min": json.RawMessage(`7`)}},
			"remove": {ID: "body", Remove: true},
		} {
			t.Run(name+"/"+operation, func(t *testing.T) {
				files := contrastRuleFiles()
				files["ds/invariants.yaml"] += suffix
				before := maps.Clone(files)
				plan, err := PlanContrastRuleSet(files, request)
				require.ErrorContains(t, err, "fix the policy file")
				assert.Nil(t, plan, "Never return a truncated source proposal")
				assert.Equal(t, before, files)
			})
		}
	}
}

func TestContrastRuleCreationPreservesCommentsInAnOtherwiseEmptyPolicyFile(t *testing.T) {
	files := contrastRuleFiles()
	files["ds/invariants.yaml"] = "# Keep the project policy notes\n# Link to the design review\n"
	before := maps.Clone(files)
	plan, err := PlanContrastRuleSet(files, ContrastRuleSetArgs{ID: "new-policy", Create: true, Set: contrastRuleSet()})
	require.NoError(t, err)
	require.Empty(t, plan.Refused)
	assert.Contains(t, string(plan.Sources["ds/invariants.yaml"]), "# Keep the project policy notes")
	assert.Contains(t, string(plan.Sources["ds/invariants.yaml"]), "# Link to the design review")
	assert.Equal(t, before, files)
	reopened := maps.Clone(files)
	for name, data := range plan.Sources {
		reopened[name] = string(data)
	}
	removed, err := PlanContrastRuleSet(reopened, ContrastRuleSetArgs{ID: "new-policy", Remove: true})
	require.NoError(t, err)
	require.Empty(t, removed.Refused)
	assert.Contains(t, string(removed.Sources["ds/invariants.yaml"]), "# Keep the project policy notes")
	assert.Contains(t, string(removed.Sources["ds/invariants.yaml"]), "# Link to the design review")
}

func TestContrastRuleRemovalPreservesFileLeadingNotesBeforeOtherPolicies(t *testing.T) {
	files := contrastRuleFiles()
	before := maps.Clone(files)
	plan, err := PlanContrastRuleSet(files, ContrastRuleSetArgs{ID: "body", Remove: true})
	require.NoError(t, err)
	require.Empty(t, plan.Refused)
	source := string(plan.Sources["ds/invariants.yaml"])
	assert.Contains(t, source, "# keep the policy comment")
	assert.Contains(t, source, "id: neutral")
	assert.NotContains(t, source, "id: body")
	assert.Equal(t, before, files)
}

func TestContrastRuleReaderReportsInvalidSourceRatherThanHidingPolicies(t *testing.T) {
	for name, source := range map[string]string{
		"second document":      "- id: body\n  kind: contrast\n  fg: ink\n  bg: surface\n  min: 4.5\n---\n[]\n",
		"invalid minimum type": "- id: body\n  kind: contrast\n  fg: ink\n  bg: surface\n  min: large\n",
		"malformed YAML":       "- id: body\n  bg: [unterminated\n",
	} {
		t.Run(name, func(t *testing.T) {
			files := contrastRuleFiles()
			files["ds/invariants.yaml"] = source
			before := maps.Clone(files)
			rules, err := ContrastRules(files)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "ds/invariants.yaml")
			assert.Contains(t, err.Error(), "fix the policy file")
			assert.Nil(t, rules)
			assert.Equal(t, before, files)
		})
	}
}

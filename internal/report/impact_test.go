// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"fmt"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/project"
)

func impactProject(t *testing.T) *project.Project {
	t.Helper()
	p, _, err := project.Load(project.MemFS{
		"airframe.yaml": "version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light, dark], base: light, web: {light: ':root', dark: ':root[data-theme=dark]'}}\nplatforms:\n  web: {emit: [css], consumers: ['web/*.css']}\n",
		"ds/a.tokens.json": `{
  "root": {"$type":"dimension", "$value":{"value":4,"unit":"px"}},
  "other": {"$type":"dimension", "$value":{"value":8,"unit":"px"}},
  "a": {"$type":"dimension", "$value":"{root}", "$extensions":{"com.c65llc.airframe":{"modes":{"appearance:dark":"{other}"}}}},
  "b": {"$type":"dimension", "$value":"{root}"},
  "leaf": {"$type":"dimension", "$value":"{a}"},
  "edge": {"$type":"border", "$value":{"color":{"colorSpace":"oklch","components":[0,0,0]},"width":"{leaf}","style":"solid"}}
}`,
		"web/a.css": "a { padding: var(--leaf); border: var(--edge); }\n",
	})
	require.NoError(t, err)
	require.NotNil(t, p)
	return p
}

func TestImpactFollowsEffectiveReferencesAndCompositeParts(t *testing.T) {
	p := impactProject(t)
	got, err := DescribeImpact(p, p.Tokens.Tokens["root"], "", "")
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "appearance:light", got[0].Context)
	assert.Equal(t, []string{"a", "b", "edge", "leaf"}, impactNames(got[0]))
	assert.Equal(t, []string{"root", "a", "leaf", "edge"}, got[0].Tokens[2].Chain)
	require.Len(t, got[0].Tokens[2].References, 1)
	assert.Equal(t, "web/a.css", got[0].Tokens[2].References[0].File)
	assert.Equal(t, "appearance:dark", got[1].Context)
	assert.Equal(t, []string{"b"}, impactNames(got[1]))
}

func TestImpactContextFilterAndEmptyArrays(t *testing.T) {
	p := impactProject(t)
	got, err := DescribeImpact(p, p.Tokens.Tokens["root"], "", "appearance:dark")
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, []string{"b"}, impactNames(got[0]))
	assert.Equal(t, []UsageRef{}, got[0].Tokens[0].References)
	got, err = DescribeImpact(p, p.Tokens.Tokens["edge"], "", "")
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Empty(t, got[0].Tokens)
	assert.NotNil(t, got[0].Tokens)
	_, err = DescribeImpact(p, p.Tokens.Tokens["root"], "", "appearance:unknown")
	require.ErrorContains(t, err, "unknown value")
}

func impactNames(c UsageImpact) []string {
	out := make([]string, 0, len(c.Tokens))
	for _, token := range c.Tokens {
		out = append(out, token.Name)
	}
	return out
}

func TestImpactRelativeColorsAndPlatformFilter(t *testing.T) {
	p := derivedProject(t)
	got, err := DescribeImpact(p, p.Tokens.Tokens["brand"], "", "")
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, []string{"accent", "accent-hover"}, impactNames(got[0]))
	assert.Equal(t, []string{"brand", "accent", "accent-hover"}, got[0].Tokens[1].Chain)
	p = impactProject(t)
	got, err = DescribeImpact(p, p.Tokens.Tokens["root"], "other", "appearance:light")
	require.NoError(t, err)
	for _, token := range got[0].Tokens {
		assert.Empty(t, token.References)
	}
}

func TestImpactCyclesTerminateAndChooseShortestChain(t *testing.T) {
	p := impactProject(t)
	p.Tokens.Tokens["a"].Default.Alias = "leaf"
	p.Tokens.Tokens["leaf"].Default.Alias = "a"
	got, err := DescribeImpact(p, p.Tokens.Tokens["a"], "", "appearance:light")
	require.NoError(t, err)
	assert.Equal(t, []string{"edge", "leaf"}, impactNames(got[0]))
	assert.Equal(t, []string{"a", "leaf", "edge"}, got[0].Tokens[0].Chain)
	p.Tokens.Tokens["a"].Default.Alias = "root"
	p.Tokens.Tokens["leaf"].Default.Alias = "root"
	got, err = DescribeImpact(p, p.Tokens.Tokens["root"], "", "appearance:light")
	require.NoError(t, err)
	assert.Equal(t, []string{"root", "leaf", "edge"}, got[0].Tokens[2].Chain)
}

func TestImpactBoundsRelevantContextsAndAcceptsNarrowing(t *testing.T) {
	p := impactProject(t)
	var narrow []string
	for i := range 13 {
		axis := fmt.Sprintf("axis%d", i)
		p.Config.Axes = append(p.Config.Axes, config.Axis{Name: axis, Values: []string{"base", "large"}, Base: "base"})
		p.Tokens.Tokens["b"].Modes[config.ModeKey(axis+":large")] = p.Tokens.Tokens["b"].Default
		narrow = append(narrow, axis+":base")
	}
	_, err := DescribeImpact(p, p.Tokens.Tokens["root"], "", "")
	require.ErrorContains(t, err, "4096")
	got, err := DescribeImpact(p, p.Tokens.Tokens["root"], "", strings.Join(narrow, "+"))
	require.NoError(t, err)
	assert.Len(t, got, 2)
	got, err = DescribeImpact(p, p.Tokens.Tokens["edge"], "", "")
	require.NoError(t, err)
	assert.Len(t, got, 1, "unrelated axes must not multiply the report")
}

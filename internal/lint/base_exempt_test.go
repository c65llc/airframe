// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// noHue is a base invariant that allows colour in loud alone.
const noHue = "- {id: no-hue, kind: hue-reserved, hue: 0, tolerance: 180, only: [loud]}\n- {id: floor, kind: min-dimension, match: \"*-h\", min: 22}\n"

// An app token that aliases an allowed token passes the base's no-hue
// rule; one with a colour of its own fails it, unless the app exempts it
// with a reason, which the gate lists.
func TestBaseInvariantAliasAndExempt(t *testing.T) {
	files := map[string]string{"app.tokens.json": `{
  "alert": { "$type": "color", "$value": "{loud}", ` + ext(`"tier": "semantic"`) + ` },
  "brand-red": { "$type": "color", "$value": ` + lch(0.55, 0.2, 25) + `, ` + ext(`"tier": "semantic"`) + ` },
  "brand-h": { "$type": "dimension", "$value": {"value": 16, "unit": "px"}, ` + ext(`"tier": "semantic"`) + ` }
}`}
	p, ds := extLoad(t, "", files, extBase("", noHue))
	require.Empty(t, ds)
	res := Run(p, ds, Options{})
	hits := withRule(res.Diagnostics, "hue-reserved")
	require.Len(t, hits, 1, "%v", hits)
	assert.Contains(t, hits[0].Message, "brand-red has hue", "alert aliases loud, which only allows")
	require.Len(t, withRule(res.Diagnostics, "dimension-below"), 1)

	exempt := "  exempt:\n    - {invariant: no-hue, tokens: [brand-*], reason: The start screen's brand mark.}\n" +
		"    - {invariant: floor, tokens: [brand-h], reason: \"A label, not a control.\"}\n"
	p, ds = extLoad(t, exempt, files, extBase("", noHue))
	require.Empty(t, ds)
	res = Run(p, ds, Options{})
	assert.Empty(t, withRule(res.Diagnostics, "hue-reserved"))
	assert.Empty(t, withRule(res.Diagnostics, "dimension-below"))
	assert.Equal(t, []Exemption{
		{Rule: "hue-reserved", File: appTokens, Line: 3, Marker: "extends.exempt", Reason: "The start screen's brand mark."},
		{Rule: "dimension-below", File: appTokens, Line: 4, Marker: "extends.exempt", Reason: "A label, not a control."},
	}, res.Exemptions)

	// An exemption names a base invariant that selects tokens by name.
	for entry, want := range map[string]string{
		"{invariant: nope, tokens: [x], reason: r}":           `base "reef-ui" has no invariant "nope"`,
		"{invariant: ink-on-surface, tokens: [x], reason: r}": `invariant "ink-on-surface" is contrast, which names its tokens`,
		"{invariant: no-hue, tokens: [\"[\"], reason: r}":     `bad pattern "["`,
	} {
		_, ds = extLoad(t, "  exempt:\n    - "+entry+"\n", files, extBase("", noHue))
		require.Len(t, ds, 1, entry)
		assert.Equal(t, "extends-invalid", ds[0].Rule)
		assert.Equal(t, "extends.exempt", ds[0].Path)
		assert.Contains(t, ds[0].Message, want)
	}
}

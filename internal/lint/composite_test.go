// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// compositePrimitives is a scale composites alias: a width, a stroke style
// and moss-1.
const compositePrimitives = primitives + `,
  "thin": { "$type": "dimension", "$value": { "value": 1, "unit": "px" }, ` + `"$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } },
  "solid": { "$type": "strokeStyle", "$value": "solid", ` + `"$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } }`

func TestTierViolationCompositeParts(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		wants []string
	}{
		{"primitive_parts_alias_primitives_ok", `
  "edge": { "$type": "border", "$value": { "color": "{moss.1}", "width": "{thin}", "style": "{solid}" }, ` + ext(`"tier": "primitive", "emit": ["css"]`) + ` }`,
			nil},
		{"primitive_part_reads_semantic", `
  "ground": { "$type": "color", "$value": "{moss.1}", ` + ext(`"tier": "semantic"`) + ` },
  "edge": { "$type": "border", "$value": { "color": "{ground}", "width": "{thin}", "style": "{solid}" }, ` + ext(`"tier": "primitive", "emit": ["css"]`) + ` }`,
			[]string{`primitive token "edge" color aliases "ground"; a primitive composite's parts may alias only other primitives`}},
		{"component_parts_read_primitives", `
  "ground": { "$type": "color", "$value": "{moss.1}", ` + ext(`"tier": "semantic"`) + ` },
  "card-edge": { "$type": "border", "$value": { "color": "{ground}", "width": "{thin}", "style": "solid" }, ` + ext(`"tier": "component", "component": "card", "emit": ["css"]`) + ` }`,
			[]string{`component token "card-edge" (card) width aliases "thin" (primitive); a component token may read semantic tokens, its own component's tokens or shared tokens`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := load(t, map[string]string{"a.tokens.json": "{ " + compositePrimitives + "," + tc.body + "\n}"})
			ds, _ := ruleFindings(t, p, "tier-violation")
			assert.Equal(t, tc.wants, messages(ds))
		})
	}
}

func TestLiteralInSemanticCompositeParts(t *testing.T) {
	p := load(t, map[string]string{"a.tokens.json": `{ ` + compositePrimitives + `,
  "edge": { "$type": "border", "$value": { "color": "{moss.1}", "width": { "value": 2, "unit": "px" }, "style": "solid" }, ` + ext(`"tier": "semantic", "emit": ["css"]`) + ` },
  "hairline": { "$type": "border", "$value": { "color": "{moss.1}", "width": "{thin}", "style": "{solid}" }, ` + ext(`"tier": "semantic", "emit": ["css"]`) + ` }
}`})
	ds, _ := ruleFindings(t, p, "literal-in-semantic")
	assert.Equal(t, []string{
		`semantic token "edge" has a literal width; alias a primitive instead`,
		`semantic token "edge" has a literal style; alias a primitive instead`,
	}, messages(ds), "each literal part is a finding; a composite of aliases is none")
	assert.Equal(t, 5, ds[0].Line, "at the part")
}

func TestRetiredUsedThroughPart(t *testing.T) {
	p := load(t, map[string]string{"a.tokens.json": `{ ` + compositePrimitives + `,
  "old": { "$type": "dimension", "$value": { "value": 1, "unit": "px" }, ` + ext(`"tier": "primitive", "retired": true`) + ` },
  "edge": { "$type": "border", "$value": { "color": "{moss.1}", "width": "{old}", "style": "{solid}" }, ` + ext(`"tier": "primitive", "emit": ["css"]`) + ` }
}`})
	ds, _ := ruleFindings(t, p, "retired-used")
	assert.Equal(t, []string{
		`token edge width aliases retired token old; a retired token is kept only while code migrates off it, so alias what replaced it`,
	}, messages(ds))
}

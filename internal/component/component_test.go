// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package component

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const file = "design-system/components/tabstrip.yaml"

func mustParse(t *testing.T, src string) *Component {
	t.Helper()
	c, ds := Parse(file, []byte(src))
	require.Empty(t, ds, src)
	require.NotNil(t, c)
	return c
}

func TestComponentLoad(t *testing.T) {
	c := mustParse(t, `id: tabstrip
noun: Tab strip
tokens: [tabstrip-h, tabstrip-gap]
owners: [web/src/tabstrip/**, "ios/**/TabStrip*.swift"]
hostedBy: shell
implementations: { web: web/src/tabstrip/TabStrip.tsx, android: "n/a: phone only" }
`)
	assert.Equal(t, "tabstrip", c.ID)
	assert.Equal(t, file, c.File)
	assert.Equal(t, 1, c.Line)
	assert.Equal(t, []string{"tabstrip-h", "tabstrip-gap"}, c.Tokens)
	assert.Equal(t, []string{"web/src/tabstrip/**", "ios/**/TabStrip*.swift"}, c.Owners)
	assert.False(t, c.Shared)
	assert.Equal(t, "Tab strip", c.Noun)
	assert.Equal(t, "shell", c.HostedBy)
	assert.Equal(t, map[string]string{"web": "web/src/tabstrip/TabStrip.tsx", "android": "n/a: phone only"}, c.Implementations)

	// description, a list of rulings, and variants naming owned tokens.
	c = mustParse(t, `id: tabstrip
description: The row of tabs above a document.
ruling: ["@ruling:tab-strip", "@ruling:chrome-toolbar"]
tokens: [tabstrip-h, tabstrip-gap]
variants:
  - id: compact
    description: Shorter tabs for a dense window.
    tokens: [tabstrip-h]
  - id: plain
owners: [x/**]
`)
	assert.Equal(t, "The row of tabs above a document.", c.Description)
	assert.Equal(t, []string{"@ruling:tab-strip", "@ruling:chrome-toolbar"}, c.Rulings)
	assert.Equal(t, []Variant{{ID: "compact", Description: "Shorter tabs for a dense window.", Tokens: []string{"tabstrip-h"}}, {ID: "plain"}}, c.Variants)
	f, line, at := c.RulingAt(1)
	assert.Equal(t, file, f)
	assert.Equal(t, 3, line)
	assert.Equal(t, "ruling.1", at)
	c = mustParse(t, "id: tabstrip\nowners: [x/**]\nruling: \"@ruling:a\"\n")
	assert.Equal(t, []string{"@ruling:a"}, c.Rulings)
	_, line, at = c.RulingAt(0)
	assert.Equal(t, 3, line)
	assert.Equal(t, "ruling", at)

	// shared: true needs no owners; hostedBy may be null.
	c = mustParse(t, "id: tabstrip\nshared: true\nhostedBy: null\n")
	assert.True(t, c.Shared)
	assert.Empty(t, c.Owners)
	assert.Equal(t, "", c.HostedBy)

	for _, tc := range []struct{ label, src, path, msg string }{
		{"id is not the basename", "id: tabs\nowners: [x/**]\n", "id", "must equal the file's basename (tabstrip)"},
		{"id missing", "owners: [x/**]\n", "", "id"},
		{"id number", "id: 5\nowners: [x/**]\n", "id", "string"},
		{"owners missing", "id: tabstrip\n", "owners", "owners is required"},
		{"owners empty", "id: tabstrip\nowners: []\n", "owners", "owners is required"},
		{"owners missing, shared false", "id: tabstrip\nshared: false\n", "owners", "owners is required"},
		{"shared string", "id: tabstrip\nshared: 'true'\nowners: [x/**]\n", "shared", "boolean"},
		{"unknown field", "id: tabstrip\nowners: [x/**]\ncolour: red\n", "colour", "unknown key"},
		{"implementations a list", "id: tabstrip\nowners: [x/**]\nimplementations: [web]\n", "implementations", "object"},
		{"implementations value a number", "id: tabstrip\nowners: [x/**]\nimplementations: { web: 5 }\n", "implementations.web", "string"},
		{"implementations value a timestamp", "id: tabstrip\nowners: [x/**]\nimplementations: { web: 2026-01-01 }\n", "implementations.web", "must be a string"},
		{"noun a number", "id: tabstrip\nowners: [x/**]\nnoun: 5\n", "noun", "string"},
		{"ruling a map", "id: tabstrip\nowners: [x/**]\nruling: {a: b}\n", "ruling", "string"},
		{"ruling an empty list", "id: tabstrip\nowners: [x/**]\nruling: []\n", "ruling", ""},
		{"ruling a list with a number", "id: tabstrip\nowners: [x/**]\nruling: ['@ruling:a', 5]\n", "ruling.1", "string"},
		{"ruling a list with a duplicate", "id: tabstrip\nowners: [x/**]\nruling: ['@ruling:a', '@ruling:a']\n", "ruling", ""},
		{"description a number", "id: tabstrip\nowners: [x/**]\ndescription: 5\n", "description", "string"},
		{"variants a map", "id: tabstrip\nowners: [x/**]\nvariants: {a: b}\n", "variants", "array"},
		{"variant without an id", "id: tabstrip\nowners: [x/**]\nvariants: [{description: x}]\n", "variants.0", "id"},
		{"variant id not kebab-case", "id: tabstrip\nowners: [x/**]\nvariants: [{id: Primary}]\n", "variants.0.id", ""},
		{"variant unknown key", "id: tabstrip\nowners: [x/**]\nvariants: [{id: a, colour: red}]\n", "variants.0.colour", "unknown key"},
		{"variant listed twice", "id: tabstrip\nowners: [x/**]\nvariants: [{id: a}, {id: a}]\n", "variants.1.id", "listed twice"},
		{"variant reads a token the component does not own", "id: tabstrip\nowners: [x/**]\ntokens: [tabstrip-h]\nvariants: [{id: a, tokens: [tabstrip-gap]}]\n", "variants.0.tokens", "does not list"},
		{"hostedBy a bool", "id: tabstrip\nowners: [x/**]\nhostedBy: true\n", "hostedBy", ""},
		{"tokens a string", "id: tabstrip\nowners: [x/**]\ntokens: tabstrip-h\n", "tokens", "array"},
		{"tokens duplicate", "id: tabstrip\nowners: [x/**]\ntokens: [a, a]\n", "tokens", ""},
		{"owner escapes the root", "id: tabstrip\nowners: [../x/**]\n", "owners.0", "repo-relative glob"},
		{"owner absolute", "id: tabstrip\nowners: [/x/**]\n", "owners.0", "repo-relative glob"},
		{"owner backslash", "id: tabstrip\nowners: ['x\\y']\n", "owners.0", "repo-relative glob"},
		{"owner bad glob", "id: tabstrip\nowners: ['x/[a']\n", "owners.0", "not a valid glob"},
		{"owner dot-slash", "id: tabstrip\nowners: [./x/**]\n", "owners.0", "not a clean path (x/**)"},
		{"owner double slash", "id: tabstrip\nowners: ['x//y/**']\n", "owners.0", "not a clean path (x/y/**)"},
		{"owner trailing slash", "id: tabstrip\nowners: [x/]\n", "owners.0", "not a clean path (x)"},
		{"owner dot-dot inside", "id: tabstrip\nowners: [x/../y/**]\n", "owners.0", "not a clean path (y/**)"},
		{"empty file", "", "", "object"},
		{"a list", "- id: tabstrip\n", "", "object"},
	} {
		c, ds := Parse(file, []byte(tc.src))
		assert.Nil(t, c, tc.label)
		require.Len(t, ds, 1, tc.label)
		assert.Equal(t, "schema-invalid", ds[0].Rule, tc.label)
		assert.Equal(t, file, ds[0].File, tc.label)
		assert.Equal(t, tc.path, ds[0].Path, tc.label)
		assert.Contains(t, ds[0].Message, tc.msg, tc.label)
	}

	_, ds := Parse(file, []byte("id: [\n"))
	require.Len(t, ds, 1)
	assert.Equal(t, "yaml-syntax", ds[0].Rule)
	assert.Equal(t, file, ds[0].File)
}

func TestComponentLoadLines(t *testing.T) {
	_, ds := Parse(file, []byte("# a tab strip\nid: tabs\nowners: [x/**]\n"))
	require.Len(t, ds, 1)
	assert.Equal(t, 2, ds[0].Line)
	_, ds = Parse(file, []byte("id: tabstrip\nowners:\n  - x/**\n  - ../y\n"))
	require.Len(t, ds, 1)
	assert.Equal(t, 4, ds[0].Line)
}

// LineOf locates the fields the component rules report on.
func TestComponentLineOf(t *testing.T) {
	c := mustParse(t, "id: tabstrip\nowners: [x/**]\nruling: \"@ruling:tabs\"\nhostedBy: shell\nimplementations:\n  web: a.tsx\n  apple: b.swift\n")
	assert.Equal(t, 3, c.LineOf("ruling"))
	assert.Equal(t, 4, c.LineOf("hostedBy"))
	assert.Equal(t, 5, c.LineOf("implementations"))
	assert.Equal(t, 7, c.LineOf("implementations.apple"))
	assert.Equal(t, 1, c.LineOf("implementations.android"), "unset: the record's line")
}

func TestSpec63ComponentExampleLoads(t *testing.T) {
	data, err := os.ReadFile("../../docs/specs/2026-11-27-airframe-design.md")
	require.NoError(t, err)
	_, after, ok := strings.Cut(string(data), "**Component** (`components/tabstrip.yaml`")
	require.True(t, ok)
	_, after, ok = strings.Cut(after, "```yaml\n")
	require.True(t, ok)
	block, _, ok := strings.Cut(after, "```")
	require.True(t, ok)

	c := mustParse(t, block)
	assert.Equal(t, "tabstrip", c.ID)
	assert.Equal(t, []string{"@ruling:tab-strip"}, c.Rulings)
	assert.Equal(t, []string{"tabstrip-h", "tabstrip-max-w", "tabstrip-gap"}, c.Tokens)
	assert.Len(t, c.Owners, 2)
	assert.Equal(t, "", c.HostedBy)
	assert.Len(t, c.Implementations, 4)
}

func TestMergeKeyRejected(t *testing.T) {
	c, ds := Parse("design-system/components/button.yaml", []byte("id: button\nruling: \"@ruling:button\"\nowners: [\"web/**\"]\nimplementations:\n  <<: {web: web/Button.tsx}\n"))
	assert.Nil(t, c)
	require.Len(t, ds, 1)
	assert.Equal(t, "schema-invalid", ds[0].Rule)
	assert.Equal(t, "YAML merge keys (<<) are not supported", ds[0].Message)
	assert.Equal(t, "implementations.<<", ds[0].Path)
	assert.Equal(t, 5, ds[0].Line)
}

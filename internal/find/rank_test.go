// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package find

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/project"
)

// rankToken is one token of the Rank fixture: a top-level name (dashes
// stand for nesting), tier, component, and description.
type rankToken struct{ name, tier, component, desc string }

var rankTokens = []rankToken{
	{"muted", "semantic", "", ""},                   // whole segment
	{"mutedness", "semantic", "", ""},               // a segment starts with the word
	{"plain", "semantic", "", "Muted body text."},   // a whole description word
	{"other", "semantic", "", "Mutedly coloured."},  // a description word starts with it
	{"subtle", "semantic", "", ""},                  // a synonym of muted, one lower
	{"both-muted", "semantic", "", "Muted, twice."}, // segment and description add up
	{"tie", "primitive", "", ""},
	{"b-tie", "semantic", "", ""},
	{"a-tie", "semantic", "", ""},
	{"widget-tie", "component", "widget", ""}, // the noun "widget" earns 1 too
	{"lone-tie", "component", "panel", ""},
}

func rankProject(t *testing.T) *project.Project {
	t.Helper()
	var leaves []string
	for _, tk := range rankTokens {
		ext := fmt.Sprintf(`"tier": %q`, tk.tier)
		if tk.component != "" {
			ext += fmt.Sprintf(`, "component": %q`, tk.component)
		}
		desc := ""
		if tk.desc != "" {
			desc = fmt.Sprintf(`"$description": %q, `, tk.desc)
		}
		leaf := fmt.Sprintf(`{ "$type": "dimension", %s"$value": { "value": 1, "unit": "px" }, "$extensions": { "com.c65llc.airframe": { %s } } }`, desc, ext)
		parts := strings.Split(tk.name, "-")
		for i := len(parts) - 1; i > 0; i-- {
			leaf = fmt.Sprintf(`{ %q: %s }`, parts[i], leaf)
		}
		leaves = append(leaves, fmt.Sprintf(`%q: %s`, parts[0], leaf))
	}
	fsys := project.MemFS{
		"airframe.yaml":                   "version: 1\ncontent: design-system\n",
		"design-system/all.tokens.json":   "{\n" + strings.Join(leaves, ",\n") + "\n}\n",
		"design-system/components/x.yaml": "id: widget\nnoun: Widget\ntokens: [widget-tie]\nshared: true\n",
		"design-system/components/y.yaml": "id: panel\nnoun: Panel\ntokens: [lone-tie]\nshared: true\n",
	}
	p, _, err := project.Load(fsys)
	require.NoError(t, err)
	require.NotNil(t, p)
	require.NotNil(t, p.Tokens)
	return p
}

// scores maps each hit's name to its score.
func scores(hits []Hit) map[string]int {
	m := map[string]int{}
	for _, h := range hits {
		m[h.Name] = h.Score
	}
	return m
}

func TestRankWeights(t *testing.T) {
	p := rankProject(t)
	got := scores(Rank(p, "muted", Options{Limit: 100}))
	assert.Equal(t, map[string]int{
		"muted":      wholeSegment,             // 3
		"mutedness":  segmentStart,             // 2
		"plain":      wholeDesc,                // 2
		"other":      descStart,                // 1
		"subtle":     wholeSegment - 1,         // 2: synonym, one lower
		"both-muted": wholeSegment + wholeDesc, // 5
	}, got)

	// The component noun earns nounWord on top of a segment match.
	got = scores(Rank(p, "widget", Options{Limit: 100}))
	assert.Equal(t, map[string]int{"widget-tie": wholeSegment + nounWord}, got)
}

func TestRankTieOrder(t *testing.T) {
	p := rankProject(t)
	var names []string
	for _, h := range Rank(p, "tie", Options{Limit: 100}) {
		names = append(names, h.Name)
	}
	// Equal scores: semantic, then component, then primitive; then name.
	assert.Equal(t, []string{"a-tie", "b-tie", "lone-tie", "widget-tie", "tie"}, names)
}

func TestRankStopwords(t *testing.T) {
	p := rankProject(t)
	assert.Equal(t, []string{"muted"}, Words("the muted of a"))
	assert.Equal(t, Rank(p, "muted", Options{}), Rank(p, "the muted for a", Options{}))
	assert.Empty(t, Words("the of a"))
	assert.Nil(t, Rank(p, "the of a", Options{}))
}

func TestRankLimit(t *testing.T) {
	p := rankProject(t)
	assert.Len(t, Rank(p, "tie", Options{Limit: 2}), 2)
	assert.Len(t, Rank(p, "tie muted", Options{}), DefaultLimit) // 11 match
}

// TestStems: a plural loses its ending, and a word whose s is not a plural
// one, or that is too short to have one, is left alone.
func TestStems(t *testing.T) {
	for _, tc := range []struct {
		word string
		want []string
	}{
		{"borders", []string{"border"}},
		{"colours", []string{"colour"}},
		{"shadows", []string{"shadow"}},
		{"ties", []string{"tie"}},
		{"opacities", []string{"opacity", "opacitie", "opaciti"}},
		{"boxes", []string{"boxe", "box"}},
		{"sizes", []string{"size", "siz"}},
		{"radius", nil},
		{"status", nil},
		{"focus", nil},
		{"glass", nil},
		{"emboss", nil},
		{"axis", nil},
		{"gas", nil},
		{"border", nil},
		{"muted", nil},
		{"spacing", nil},
	} {
		assert.Equal(t, tc.want, stems(tc.word), tc.word)
	}
}

// TestRankStemming: a plural query word matches its singular segment at
// full weight, and reaches that segment's synonyms one lower, as the
// singular does.
func TestRankStemming(t *testing.T) {
	p := rankProject(t)
	assert.Equal(t, scores(Rank(p, "muted", Options{Limit: 100})), scores(Rank(p, "muteds", Options{Limit: 100})))
	assert.Equal(t, map[string]int{
		"a-tie": wholeSegment, "b-tie": wholeSegment, "tie": wholeSegment,
		"lone-tie": wholeSegment, "widget-tie": wholeSegment,
	}, scores(Rank(p, "ties", Options{Limit: 100})))
	assert.Equal(t, scores(Rank(p, "subtle", Options{Limit: 100})), scores(Rank(p, "subtles", Options{Limit: 100})))
	assert.Equal(t, wholeSegment-1, scores(Rank(p, "subtles", Options{Limit: 100}))["muted"], "through the stem's synonym")
}

// TestSays: the query's words count as a phrase only side by side and in
// order, stopwords aside; one word is never a phrase.
func TestSays(t *testing.T) {
	x := text{desc: split("Secondary text: species names, the time of day.")}
	assert.Equal(t, phraseFirst, x.says([]string{"secondary", "text"}))
	assert.Equal(t, phrase, x.says([]string{"time", "day"}))
	assert.Zero(t, x.says([]string{"text", "secondary"}))
	assert.Zero(t, x.says([]string{"secondary", "names"}))
	assert.Zero(t, x.says([]string{"secondary"}))
}

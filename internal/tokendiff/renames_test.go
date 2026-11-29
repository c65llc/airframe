// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokendiff

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// pairwiseRenames is renames as it was before candidates were bucketed:
// every removed token against every added one. It is the reference the
// bucketed renames must agree with.
func pairwiseRenames(as, bs *tokens.Set, removed, added []Token) []Rename {
	type candidate struct {
		from, to string
		shared   int
	}
	var cands []candidate
	for _, r := range removed {
		ta := as.Tokens[r.Name]
		for _, n := range added {
			tb := bs.Tokens[n.Name]
			if ta.Type != tb.Type || ta.Tier != tb.Tier || ta.Component != tb.Component || !sameEverywhere(as, ta, bs, tb) {
				continue
			}
			cands = append(cands, candidate{r.Name, n.Name, sharedSegments(ta, tb)})
		}
	}
	slices.SortFunc(cands, func(x, y candidate) int {
		return cmp.Or(cmp.Compare(y.shared, x.shared), cmp.Compare(x.from, y.from), cmp.Compare(x.to, y.to))
	})
	var out []Rename
	taken := map[string]bool{}
	for _, c := range cands {
		if taken["from\x00"+c.from] || taken["to\x00"+c.to] {
			continue
		}
		taken["from\x00"+c.from], taken["to\x00"+c.to] = true, true
		out = append(out, Rename{From: c.from, To: c.to})
	}
	slices.SortFunc(out, func(x, y Rename) int { return cmp.Compare(x.From, y.From) })
	return out
}

// generated is a pair of projects of n tokens each, removed under the
// prefix old and added under new, drawn from two types, three tiers, two
// components and values of each type: the fewer values, the more tokens
// collide. Some have a dark value that tells apart tokens of the same base
// value, and names share segments across the sides. Each side is drawn
// from its own seed, so the same seed twice is a namespace rename, and the
// same seeds give the same set every run.
func generated(t testing.TB, n, values int, seedA, seedB uint64) (*project.Project, *project.Project) {
	t.Helper()
	words := []string{"gap", "pad", "card", "button", "wide", "tight", "edge", "fill"}
	side := func(prefix string, seed uint64) map[string]string {
		r := rand.New(rand.NewPCG(seed, 0))
		var base, dark []string
		comps := map[string][]string{}
		for i := range n {
			name := fmt.Sprintf("%s-%s-%s-%d", prefix, words[r.IntN(len(words))], words[r.IntN(len(words))], i)
			ext := `"tier": "semantic"`
			switch r.IntN(3) {
			case 1:
				ext = `"tier": "primitive"`
			case 2:
				comp := []string{"button", "card"}[r.IntN(2)]
				ext = `"tier": "component", "component": "` + comp + `"`
				comps[comp] = append(comps[comp], name)
			}
			v := r.IntN(values)
			if r.IntN(2) == 0 {
				base = append(base, fmt.Sprintf(`%q: {"$type": "dimension", "$value": {"value": %d, "unit": "px"}, "$extensions": {"com.c65llc.airframe": {%s}}}`, name, v, ext))
				if r.IntN(3) == 0 {
					dark = append(dark, fmt.Sprintf(`%q: {"$value": {"value": %d, "unit": "px"}}`, name, r.IntN(3)))
				}
				continue
			}
			base = append(base, fmt.Sprintf(`%q: {"$type": "color", "$value": {"colorSpace": "oklch", "components": [0.5, 0.%04d, 250]}, "$extensions": {"com.c65llc.airframe": {%s}}}`, name, v, ext))
		}
		files := map[string]string{
			"ds/tokens/base.tokens.json": "{" + strings.Join(base, ",\n") + "}",
			"ds/themes/dark.tokens.json": `{"$extensions": {"com.c65llc.airframe": {"mode": "appearance:dark"}}` + func() string {
				if len(dark) == 0 {
					return ""
				}
				return ",\n" + strings.Join(dark, ",\n")
			}() + "}",
		}
		for comp, names := range comps {
			files["ds/components/"+comp+".yaml"] = "id: " + comp + "\ntokens: [" + strings.Join(names, ", ") + "]\nshared: true\n"
		}
		return files
	}
	return loadTB(t, side("old", seedA)), loadTB(t, side("new", seedB))
}

// loadTB is load for a test or a benchmark.
func loadTB(t testing.TB, files map[string]string) *project.Project {
	t.Helper()
	m := project.MemFS{"airframe.yaml": testConfig}
	for k, v := range files {
		m[k] = v
	}
	p, _, err := project.Load(m)
	require.NoError(t, err)
	require.NotNil(t, p)
	require.NotNil(t, p.Tokens)
	return p
}

// TestRenamesMatchPairwise: bucketing the candidates changes nothing. On
// generated sets where most tokens collide on type, tier and value, renames
// pairs exactly as the pairwise reference does.
func TestRenamesMatchPairwise(t *testing.T) {
	for seed := range uint64(8) {
		a, b := generated(t, 120, 6, seed, seed+100)
		d := Compare(a, b)
		require.NotEmpty(t, d.Renamed, "seed %d pairs something", seed)
		assert.Equal(t, pairwiseRenames(a.Tokens, b.Tokens, d.Removed, d.Added), d.Renamed, "seed %d", seed)
	}
}

// BenchmarkRenames renames a 3000-token namespace: every token removed
// under one prefix and added, otherwise the same, under another.
func BenchmarkRenames(b *testing.B) {
	pa, pb := generated(b, 3000, 1000, 1, 1)
	d := Compare(pa, pb)
	b.Run("bucketed", func(b *testing.B) {
		for b.Loop() {
			renames(pa.Tokens, pb.Tokens, d.Removed, d.Added)
		}
	})
	b.Run("pairwise", func(b *testing.B) {
		for b.Loop() {
			pairwiseRenames(pa.Tokens, pb.Tokens, d.Removed, d.Added)
		}
	})
}

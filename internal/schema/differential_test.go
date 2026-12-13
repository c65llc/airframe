// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package schema

import (
	"fmt"
	"io/fs"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/rogpeppe/go-internal/txtar"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"github.com/c65llc/airframe/internal/diag"
)

// The differential test is the safety net under Airframe's own JSON Schema
// evaluator: every document the repository carries, and thousands of
// mutations of them, must get exactly the diagnostics the general-purpose
// library gave (libValidate, kept for this test only).
//
// The comparison ignores order. The library visits an object's keys in Go's
// randomised map order, so the order it reports two findings under
// different keys in was never stable; within that, Airframe's evaluator
// visits keys sorted. Messages, paths, lines and the set of findings,
// deduplicated as before, must match exactly.

func TestCompileEveryKind(t *testing.T) {
	for _, kind := range Kinds {
		_, err := compile(kind)
		require.NoError(t, err, kind)
	}
}

func TestCompileRefusesWhatItCannotCheck(t *testing.T) {
	for _, src := range []string{
		`{"type": "string", "maxLength": 3}`,
		`{"properties": {"a": {"format": "email"}}}`,
		`{"$defs": {"x": {"exclusiveMinimum": 0}}}`,
		`{"$id": "https://example.com/s"}`,
		`{"$ref": "other.json#/a"}`,
		`{"$ref": "#/$defs/missing"}`,
		`{"$ref": "#"}`,
		`{"$defs": {"a": {"$ref": "#/$defs/b"}, "b": {"allOf": [{"$ref": "#/$defs/a"}]}}}`,
		`{"type": "decimal"}`,
		`{"pattern": "("}`,
		`{"minItems": -1}`,
		`{"anyOf": []}`,
	} {
		_, err := compileSchema([]byte(src))
		assert.Error(t, err, src)
	}
	// Descending into the value is not a cycle.
	_, err := compileSchema([]byte(`{"$defs": {"a": {"items": {"$ref": "#/$defs/a"}}}, "$ref": "#/$defs/a"}`))
	assert.NoError(t, err)
}

func TestNumbersPrintAsBefore(t *testing.T) {
	p := message.NewPrinter(language.English)
	ints := []int{0, 1, -1, 12, 999, 1000, -1000, 12345, 123456, 1234567, math.MaxInt64, math.MinInt64}
	floats := []float64{
		0, math.Copysign(0, -1), 1, -1, 0.5, 0.1, 1.0 / 3, 360, 1000, 1001, 1234.5678, -1234.5,
		99999, 100000, 999999.5, 1e6, 123456789.123, 1e15, 1e20, 1e21, 2e21, 1e-4, 1e-5, 1e-7,
		5e-324, 2e-310, math.MaxFloat64, -math.MaxFloat64, 1.5e300, -1e-9,
	}
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 2000; i++ {
		ints = append(ints, int(r.Int63())>>r.Intn(63)*(1-2*r.Intn(2)))
		floats = append(floats,
			math.Float64frombits(r.Uint64()),
			(r.Float64()-0.5)*math.Pow(10, float64(r.Intn(40)-20)),
			float64(r.Intn(2000000)-1000000)/float64(1+r.Intn(1000)))
	}
	for _, i := range ints {
		require.Equal(t, p.Sprintf("%d", i), groupInt(i), i)
	}
	for _, f := range floats {
		if math.IsNaN(f) || math.IsInf(f, 0) {
			continue
		}
		require.Equal(t, p.Sprintf("%v", f), formatFloat(f), "%v", f)
	}
}

// corpusDoc is one document and the kind it is validated as.
type corpusDoc struct {
	name, kind string
	data       []byte
}

// routeKind is the kind the CLI validates a file as, by its path; "" when it
// validates none. *.tokens.json is not schema-checked by the CLI, which
// parses tokens itself, but its schema is served, so it is checked here.
func routeKind(name string) string {
	base := filepath.Base(name)
	switch {
	case base == "airframe.yaml":
		return "config"
	case base == "invariants.yaml":
		return "invariants"
	case base == "retired.yaml":
		return "retired"
	case strings.HasSuffix(base, ".tokens.json"):
		return "tokens"
	case filepath.Base(filepath.Dir(name)) == "components" && strings.HasSuffix(base, ".yaml"):
		return "component"
	}
	return ""
}

// guessKind routes a txtar member a script copies into place under another
// name, by its shape.
func guessKind(root *yaml.Node) string {
	if root == nil || len(root.Content) == 0 {
		return ""
	}
	n := root.Content[0]
	has := func(m *yaml.Node, key string) bool {
		if m.Kind != yaml.MappingNode {
			return false
		}
		for i := 0; i < len(m.Content); i += 2 {
			if m.Content[i].Value == key {
				return true
			}
		}
		return false
	}
	switch {
	case has(n, "version") && (has(n, "tiers") || has(n, "platforms") || has(n, "content")):
		return "config"
	case has(n, "id") && (has(n, "tokens") || has(n, "owners") || has(n, "shared")):
		return "component"
	case n.Kind == yaml.SequenceNode && len(n.Content) > 0 && has(n.Content[0], "spellings"):
		return "retired"
	case n.Kind == yaml.SequenceNode && len(n.Content) > 0 && has(n.Content[0], "kind"):
		return "invariants"
	}
	return ""
}

// seeds are documents for the kinds no file in the repository is (the JSON
// outputs of airframe find, usages and diff, and airframe.lock.json), and
// documents that take every branch of the other schemas. All are valid but
// usages-both, whose reference has both owner and shared, which only not
// forbids.
var seeds = []corpusDoc{
	{"seed/find.json", "find", []byte(`[
  {"name": "gap-sm", "tier": "primitive", "type": "dimension", "value": "4px", "description": "", "score": 12, "why": "owner"},
  {"name": "gap-lg", "tier": "", "type": "", "value": "", "description": "big", "score": 1, "layer": "reef-ui"}
]`)},
	{"seed/usages.json", "usages", []byte(`{
  "name": "accent", "tier": "semantic", "component": "", "layer": "reef-ui",
  "references": [
    {"platform": "web", "file": "a.css", "line": 1, "col": 3, "raw": "var(--accent)", "via": "direct", "owner": true},
    {"platform": "android", "file": "B.kt", "line": 20, "col": 1, "raw": "Accent", "via": "wrapper:AppTheme", "shared": true}
  ],
  "aliasedBy": [{"name": "button-bg", "key": "default", "file": "c.tokens.json", "line": 0}]
}`)},
	{"seed/usages-both.json", "usages", []byte(`{
  "name": "accent", "tier": "semantic", "component": "button",
  "references": [{"platform": "web", "file": "a.css", "line": 1, "col": 3, "raw": "x", "via": "direct", "owner": false, "shared": true}],
  "aliasedBy": []
}`)},
	{"seed/diff.json", "diff", []byte(`{
  "version": 1,
  "from": {"ref": "v1", "commit": "0123456789abcdef0123456789abcdef01234567", "missing": true},
  "to": {"workingTree": true},
  "added": [{"name": "a", "type": "color", "tier": "primitive", "component": "button", "value": {"value": "oklch(0.5 0.1 200)", "hex": "#aabbcc"}}],
  "removed": [{"name": "b", "type": "dimension", "value": {"error": "unresolved"}}],
  "renamed": [{"from": "b", "to": "a"}],
  "changed": [{"name": "c", "changes": [
    {"kind": "value", "context": "base", "before": {"value": "1px"}, "after": {"value": "2px", "hex": "#00112233"}},
    {"kind": "retired", "before": false, "after": true},
    {"kind": "tier", "before": "primitive", "after": "semantic"}
  ]}]
}`)},
	{"seed/extends-diff.json", "extends-diff", []byte(`{
  "version": 1,
  "base": "reef-ui",
  "repo": "https://github.com/dalbrecht/reef-ui.git",
  "from": {"ref": "pin", "commit": "254d15f0123456789abcdef0123456789abcdef0"},
  "to": {"ref": "main", "commit": "0123456789abcdef0123456789abcdef01234567"},
  "added": [{"name": "chart-1", "type": "color", "tier": "semantic", "value": {"value": "oklch(0.7 0.15 30)", "hex": "#aabbcc"}}],
  "removed": [{"name": "status-waiting-ink", "type": "color", "value": {"error": "unresolved"}}],
  "renamed": [{"from": "ink-navigation-muted", "to": "ink-nav-muted"}],
  "changed": [{"name": "c", "changes": [
    {"kind": "value", "context": "base", "before": {"value": "1px"}, "after": {"value": "2px"}},
    {"kind": "retired", "before": false, "after": true},
    {"kind": "tier", "before": "primitive", "after": "semantic"}
  ]}],
  "readers": {"status-waiting-ink": ["web/src/Badge.tsx:14"]},
  "overrides": ["page-inset: override no longer allowed; the base no longer marks it overridable"],
  "collisions": ["chart-1"]
}`)},
	{"seed/lock.json", "lock", []byte(`{
  "generated": "GENERATED by airframe — do not edit. Regenerate with ` + "`airframe build`" + `.",
  "version": 1,
  "extends": {"name": "reef-ui", "repo": "https://github.com/dalbrecht/reef-ui.git", "commit": "254d15f0123456789abcdef0123456789abcdef0"},
  "tokens": [
    {"name": "gray-900", "type": "color", "tier": "primitive"},
    {"name": "old-gap", "type": "dimension", "tier": "semantic", "retired": true},
    {"name": "surface", "type": "color", "tier": "semantic", "overridable": true}
  ]
}`)},
	{"seed/lock-local.json", "lock", []byte(`{"generated": "", "version": 1, "extends": {"name": "reef-ui", "repo": "../reef-ui", "commit": "local"}, "tokens": []}`)},
	{"seed/tokens.json", "tokens", []byte(`{
  "$description": "every value form",
  "$extensions": {"com.c65llc.airframe": {"mode": "appearance:dark+density:compact"}},
  "color": {"$type": "color",
    "ink": {"$value": {"colorSpace": "oklch", "components": [0.2, 0.01, 250], "alpha": 1, "hex": "#111111"},
      "$extensions": {"com.c65llc.airframe": {"tier": "primitive", "component": "button", "shared": true, "chrome": "bar",
        "modes": {"appearance:dark": "{color.paper}"}, "exempt": {"hue-reserved": "brand"}, "emit": ["css"],
        "names": {"css": "ink", "swift": "Ink"}, "retired": false}}},
    "paper": {"$value": "{color.ink}", "$deprecated": "use ink"},
    "hover": {"$value": {"colorSpace": "oklch", "from": "{color.ink}", "components": ["l - 0.08", 0.1, "h + 30"], "alpha": "alpha * 0.5"},
      "$extensions": {"com.c65llc.airframe": {"modes": {"appearance:dark": {"colorSpace": "oklch", "from": "{color.paper}", "components": ["l", "c", "h"]}}}}}},
  "size": {"$type": "dimension", "gap": {"$value": {"value": 4, "unit": "px"},
    "$extensions": {"com.c65llc.airframe": {"density": {"compact": 2}}}}},
  "n": {"$value": 1.5, "$type": "number"},
  "font": {"$value": ["Inter", "sans-serif"], "$type": "fontFamily"},
  "weight": {"$value": 700, "$type": "fontWeight"},
  "weight2": {"$value": "bold", "$type": "fontWeight"},
  "time": {"$value": {"value": 200, "unit": "ms"}, "$type": "duration"},
  "ease": {"$value": [0.4, 0, 0.2, 1], "$type": "cubicBezier"},
  "shadow": {"$type": "shadow", "$value": [{"color": {"colorSpace": "oklch", "components": [0, 0, 0], "alpha": 0.5},
    "offsetX": {"value": 0, "unit": "px"}, "offsetY": {"value": 1, "unit": "px"}, "blur": {"value": 2, "unit": "px"},
    "spread": {"value": 0, "unit": "rem"}, "inset": true}]}
}`)},
	{"seed/retired.yaml", "retired", []byte(`- id: old-blue
  ruling: '@ruling:blue'
  spellings:
    css: ['#0000ff']
    swift: [Color.blue]
    kotlin: [Color.Blue]
    xaml: [Blue]
    cs: [Colors.Blue]
  marker: legacy-ok
`)},
	{"seed/invariants.yaml", "invariants", []byte(`- id: one
  kind: contrast
  fg: ink
  bg: paper
  min: 4.5
  forEach: [appearance]
  densities: compact
- id: two
  kind: min-dimension
  tokens: [gap]
  min: 2
  match: '^gap'
  forEach: appearance
  densities: [compact, relaxed]
- id: three
  kind: hue-reserved
  hue: 250
  tolerance: 10
  only: [accent]
`)},
	{"seed/component.yaml", "component", []byte(`id: button
noun: button
ruling: '@ruling:button'
tokens: [button-bg, button-ink]
owners: ['src/**/button.*']
shared: false
hostedBy: null
implementations: {web: src/button.tsx}
`)},
	{"seed/airframe.yaml", "config", []byte(`version: 1
content: design-system
gantry: gantry.yaml
tiers:
  primitive: {readableBy: [semantic]}
modes:
  appearance:
    values: [light, dark]
    base: light
    binding: runtime
    group: look
    web: {attr: data-theme, also: {dark: '.dark'}, dark: [a, b], light: x}
  density:
    values: from tokens
accentGroups: {required: [accent]}
platforms:
  web:
    emit: [css, json]
    out: {css: a.css}
    consumers: ['src/**']
    externalProperties: ['--radix-*']
    fanOut: modes
    options: {x: 1}
    wrappers:
      - root: AppTheme.spacing
        generated: true
        map: {small: gap-sm}
        patterns: [{match: 'x(\d)', token: 'gap-{1}'}]
    names: kebab
  apple: {emit: swift, out: Sources}
naming: {css: '{path}'}
lint: {rules: {contrast: warn, hue-reserved: off}}
`)},
}

// collectCorpus gathers every document under the repository that the CLI
// would validate, from plain files and from txtar archives, deduplicated.
func collectCorpus(t *testing.T) []corpusDoc {
	root, err := filepath.Abs("../..")
	require.NoError(t, err)
	_, err = os.Stat(filepath.Join(root, "go.mod"))
	require.NoError(t, err)
	var docs []corpusDoc
	seen := map[string]bool{}
	addDoc := func(d corpusDoc) {
		key := d.kind + "\x00" + string(d.data)
		if d.kind == "" || seen[key] {
			return
		}
		seen[key] = true
		docs = append(docs, d)
	}
	err = filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if e.IsDir() {
			switch e.Name() {
			// dist holds generated outputs: a JSON contract is named
			// *.tokens.json but is not a token file, and the CLI never
			// reads one as tokens.
			case ".git", "node_modules", "web", "website", "site", "bin", "dist":
				return filepath.SkipDir
			}
			// The figma goldens are Figma's import files, also named
			// *.tokens.json, and no more Airframe token files than dist's.
			if filepath.ToSlash(rel) == "internal/emit/testdata/figma" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(path, ".txtar") {
			ar, err := txtar.ParseFile(path)
			if err != nil {
				return err
			}
			for _, f := range ar.Files {
				kind := routeKind(f.Name)
				if kind == "" && (strings.HasSuffix(f.Name, ".yaml") || strings.HasSuffix(f.Name, ".json")) {
					if n, bad := DecodeYAML(f.Data); bad == nil {
						kind = guessKind(&n)
					}
				}
				addDoc(corpusDoc{rel + ":" + f.Name, kind, f.Data})
			}
			return nil
		}
		if kind := routeKind(rel); kind != "" {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			addDoc(corpusDoc{rel, kind, data})
		}
		return nil
	})
	require.NoError(t, err)
	for _, d := range seeds {
		addDoc(d)
	}
	return docs
}

func sortedDiags(ds []diag.Diagnostic) []diag.Diagnostic {
	out := append([]diag.Diagnostic(nil), ds...)
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Message != b.Message {
			return a.Message < b.Message
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Rule < b.Rule
	})
	return out
}

func cloneNode(n *yaml.Node) *yaml.Node {
	if n == nil {
		return nil
	}
	c := *n
	c.Content = make([]*yaml.Node, len(n.Content))
	for i, k := range n.Content {
		c.Content[i] = cloneNode(k)
	}
	return &c
}

// site is one node of a tree, found by its pre-order index, with what it is
// to its parent.
type site struct {
	n      *yaml.Node
	parent *yaml.Node
	index  int // in parent.Content
}

func sites(root *yaml.Node) []site {
	var out []site
	var walk func(n, parent *yaml.Node, i int)
	walk = func(n, parent *yaml.Node, i int) {
		out = append(out, site{n, parent, i})
		for j, c := range n.Content {
			walk(c, n, j)
		}
	}
	walk(root, nil, 0)
	return out
}

func scalar(tag, value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: value}
}

func parsed(src string) *yaml.Node {
	var n yaml.Node
	if err := yaml.Unmarshal([]byte(src), &n); err != nil {
		panic(err)
	}
	return n.Content[0]
}

// replacements are the values each node is swapped for: every JSON type,
// empty and duplicate-laden collections, numbers outside every range the
// schemas set (and large enough to print with separators), and strings that
// fail or pass each pattern the schemas use.
var replacements = func() []*yaml.Node {
	out := []*yaml.Node{
		scalar("!!null", "null"), scalar("!!bool", "true"), scalar("!!bool", "false"),
		scalar("!!int", "0"), scalar("!!int", "1"), scalar("!!int", "-1"), scalar("!!int", "2"),
		scalar("!!float", "1.5"), scalar("!!float", "0.5"), scalar("!!int", "361"), scalar("!!int", "1001"),
		scalar("!!int", "1234567"), scalar("!!float", "-1234.5"), scalar("!!float", "1e-7"), scalar("!!float", "2e21"),
		scalar("!!float", "1.0"),
	}
	for _, s := range []string{
		"", " ", "x", "a:b", "a:b+c:d", "a: b", "{a.b}", "{a..b}", "{x}", "#abcdef", "#ABCDEF", "--x", "-x",
		"from x", "from ", "it's \"q\"", "ÜNI", "kebab-case", "Kebab", "0123456789abcdef0123456789abcdef01234567",
		"color", "dimension", "value", "retired", "px", "oklch", "error", "runtime", "1",
	} {
		out = append(out, scalar("!!str", s))
	}
	for _, src := range []string{"[]", "[1, 1]", "[a, a]", "[a, b]", "[1, 2, 3]", "[0, 0, 0, 0]", "[{}, {}]", "{}", "{a: 1}", "{$value: 1}", "{value: 1, unit: px}"} {
		out = append(out, parsed(src))
	}
	return out
}()

// keyRenames are what each mapping key is renamed to.
var keyRenames = []string{"", "$x", "$value", "zz", "a b", "a:b", "css", "1"}

// mutations visits documents derived from one tree, each a fresh clone.
// Visiting immediately avoids retaining thousands of large cloned trees at once (#217).
// sample limits the mutated nodes of a large tree; 0 mutates every node.
func mutations(doc *yaml.Node, r *rand.Rand, sample int, visit func(*yaml.Node)) {
	all := sites(doc)
	picked := make([]int, 0, len(all))
	for i := 1; i < len(all); i++ { // 0 is the document node itself
		picked = append(picked, i)
	}
	if sample > 0 && len(picked) > sample {
		r.Shuffle(len(picked), func(i, j int) { picked[i], picked[j] = picked[j], picked[i] })
		picked = picked[:sample]
		sort.Ints(picked)
	}
	mutate := func(i int, f func(s site)) {
		c := cloneNode(doc)
		f(sites(c)[i])
		visit(c)
	}
	for _, i := range picked {
		s := all[i]
		isKey := s.parent != nil && s.parent.Kind == yaml.MappingNode && s.index%2 == 0
		if isKey {
			for _, name := range keyRenames {
				mutate(i, func(s site) { s.n.Value, s.n.Tag, s.n.Style = name, "!!str", 0 })
			}
			continue
		}
		switch s.n.Kind {
		case yaml.MappingNode:
			for k := 0; k+1 < len(s.n.Content); k += 2 {
				mutate(i, func(s site) { s.n.Content = append(s.n.Content[:k:k], s.n.Content[k+2:]...) })
			}
			for _, extra := range [][2]*yaml.Node{
				{scalar("!!str", "zz-unknown"), scalar("!!str", "x")},
				{scalar("!!str", "$zz"), scalar("!!int", "1")},
				{scalar("!!str", "zz"), parsed("{}")},
				{scalar("!!str", "zz"), parsed("{$value: {value: 1, unit: em}}")},
			} {
				mutate(i, func(s site) {
					k, v := cloneNode(extra[0]), cloneNode(extra[1])
					k.Line, v.Line = s.n.Line, s.n.Line
					s.n.Content = append(s.n.Content, k, v)
				})
			}
		case yaml.SequenceNode:
			mutate(i, func(s site) { s.n.Content = nil })
			if len(s.n.Content) > 0 {
				mutate(i, func(s site) { s.n.Content = append(s.n.Content, cloneNode(s.n.Content[0])) })
				mutate(i, func(s site) { s.n.Content = s.n.Content[1:] })
			}
		}
		for _, rep := range replacements {
			mutate(i, func(s site) {
				line := s.n.Line
				*s.n = *cloneNode(rep)
				setLine(s.n, line)
			})
		}
	}
}

func setLine(n *yaml.Node, line int) {
	n.Line = line
	for _, c := range n.Content {
		setLine(c, line)
	}
}

type mismatch struct {
	name, kind, doc string
	old, new        []diag.Diagnostic
}

func TestDifferential(t *testing.T) {
	docs := collectCorpus(t)
	byKind := map[string]int{}
	for _, d := range docs {
		byKind[d.kind]++
	}
	t.Logf("corpus: %d documents %v", len(docs), byKind)
	for _, kind := range Kinds {
		require.NotZero(t, byKind[kind], "no %s document in the corpus", kind)
	}

	r := rand.New(rand.NewSource(32))
	sample := 120
	if testing.Short() {
		sample = 10
	}
	cases, failing := 0, 0
	var bad []mismatch
	reached := map[string]int{}
	var comparisonMutex sync.Mutex
	compareCase := func(name, kind string, doc any) {
		old, got := libValidate(kind, doc), Validate(kind, doc)
		equal := fmt.Sprint(sortedDiags(old)) == fmt.Sprint(sortedDiags(got))
		comparisonMutex.Lock()
		defer comparisonMutex.Unlock()
		cases++
		if len(old) > 0 {
			failing++
		}
		// Reachability needs one witness per shape. Rechecking every
		// diagnostic after all shapes have witnesses made race runs exceed
		// the test budget without adding oracle comparisons (#217).
		if len(reached) < len(messageShapes) {
			for _, d := range got {
				for _, shape := range messageShapes {
					if reached[shape.String()] == 0 && shape.MatchString(d.Message) {
						reached[shape.String()] = 1
					}
				}
			}
		}
		if equal {
			return
		}
		rendered := ""
		if n, ok := doc.(*yaml.Node); ok {
			b, _ := yaml.Marshal(n)
			rendered = string(b)
		} else {
			rendered = fmt.Sprint(doc)
		}
		bad = append(bad, mismatch{name, kind, rendered, sortedDiags(old), sortedDiags(got)})
	}

	// Two workers bound live trees while using otherwise idle CPU. Every
	// case is still compared; generation and random choices stay serial.
	// Closing and draining on return also covers a fatal corpus assertion.
	type comparison struct {
		name, kind string
		doc        any
	}
	comparisons := make(chan comparison, 2)
	var workers sync.WaitGroup
	workers.Add(2)
	for range 2 {
		go func() {
			defer workers.Done()
			for input := range comparisons {
				compareCase(input.name, input.kind, input.doc)
			}
		}()
	}
	finishComparisons := sync.OnceFunc(func() { close(comparisons); workers.Wait() })
	defer finishComparisons()
	compare := func(name, kind string, doc any) { comparisons <- comparison{name, kind, doc} }

	for _, d := range docs {
		root, synErr := DecodeYAML(d.data)
		if synErr != nil {
			continue
		}
		// The document as the CLI validates it, as a plain value, and as
		// every other kind.
		compare(d.name, d.kind, cloneNode(&root))
		if root.Kind != 0 {
			var value any
			require.NoError(t, root.Decode(&value), d.name)
			compare(d.name+" (value)", d.kind, value)
		}
		for _, other := range Kinds {
			if other != d.kind {
				compare(d.name+" as "+other, other, cloneNode(&root))
			}
		}
		if root.Kind == 0 {
			continue
		}
		index := 0
		mutations(&root, r, sample, func(m *yaml.Node) {
			compare(d.name+" #"+strconv.Itoa(index), d.kind, m)
			index++
		})
	}
	finishComparisons()
	sort.Slice(bad, func(i, j int) bool {
		if bad[i].name != bad[j].name {
			return bad[i].name < bad[j].name
		}
		return bad[i].kind < bad[j].kind
	})
	t.Logf("%d cases, %d with findings, %d mismatches", cases, failing, len(bad))
	for i, m := range bad {
		if i == 10 {
			break
		}
		t.Errorf("%s (%s):\n%s\nlibrary: %v\nairframe: %v", m.name, m.kind, m.doc, m.old, m.new)
	}
	// The mutations must reach every finding the schemas can produce, or
	// the comparison proves less than it claims.
	assert.Greater(t, failing, cases/2)
	for _, shape := range messageShapes {
		assert.NotZero(t, reached[shape.String()], "no case reached %s", shape)
	}
}

// messageShapes are the messages the embedded schemas can produce. Two the
// evaluator implements are missing because no schema can produce them:
// "'const' failed" and "'enum' failed" are for a const or an enum member
// that is an array or object, and every const and enum here is a scalar.
var messageShapes = func() []*regexp.Regexp {
	var out []*regexp.Regexp
	for _, s := range []string{
		`^got (null|boolean|number|string|array|object), want \w+( or \w+)*$`,
		`^value must be [^,]+$`,
		`^value must be one of `,
		`^missing property '`,
		`^missing properties '`,
		`^unknown key "`,
		`^false schema$`,
		`^minProperties: got \d+, want \d+$`,
		`^minLength: got \d+, want \d+$`,
		`^minItems: got \d+, want \d+$`,
		`^maxItems: got \d+, want \d+$`,
		`^items at \d+ and \d+ are equal$`,
		`^'.*' does not match pattern '`,
		`^minimum: got `,
		`^maximum: got `,
		`^maximum: got 1,001, want 1,000$`,
		`^minimum: got -1,234.5, want`,
		`^maximum: got 2\x{202f}×\x{202f}10²¹, want`,
		`^'not' failed$`,
		`^'oneOf' failed, subschemas \d+, \d+ matched$`,
	} {
		out = append(out, regexp.MustCompile(s))
	}
	return out
}()

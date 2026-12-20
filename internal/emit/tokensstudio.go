// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// The profiles options.profile picks for the tokens-studio format.
const (
	ProfileTokensStudio = "tokens-studio"
	ProfilePenpot       = "penpot"
)

// tsSingleFile is the file singleFile writes, in the folder defaultOut
// gives tokens-studio, when the platform sets no out.
const tsSingleFile = "tokens.json"

// tsTypes maps an Airframe type to the Tokens Studio type name it is
// written as. Tokens Studio, and Penpot, which reads the same files,
// name the font types in the plural and shadows boxShadow even in DTCG
// format; a type missing here has no Tokens Studio type (unsupportedTypes).
var tsTypes = map[string]string{
	"color": "color", "dimension": "dimension", "number": "number",
	"fontFamily": "fontFamilies", "fontWeight": "fontWeights",
	"shadow": "boxShadow", "typography": "typography", "border": "border",
}

// remPx is the root font size a rem dimension is converted at for Penpot,
// which takes px only: the browser default, and Tokens Studio's own.
const remPx = 16

// tsProfile is pl's tokens-studio profile: penpot or tokens-studio.
func tsProfile(pl config.Platform) string {
	if v, _ := pl.Option("profile"); v == ProfilePenpot {
		return ProfilePenpot
	}
	return ProfileTokensStudio
}

// tsSingle reports whether pl writes the tokens-studio format as one file.
func tsSingle(pl config.Platform) bool {
	v, _ := pl.Option("singleFile")
	return v == "true"
}

// tsOutPath is where pl writes tokens-studio: a folder, or with
// singleFile one file.
func tsOutPath(p *project.Project, pl config.Platform) string {
	out, _ := StudioOutputLayout(p.Config.Content, pl)
	return out
}

// StudioOutputLayout returns the project-relative configured Studio output
// and whether it uses the single-file form.
func StudioOutputLayout(content string, pl config.Platform) (string, bool) {
	single := tsSingle(pl)
	if o := pl.Out["tokens-studio"]; o != "" {
		return strings.TrimSuffix(o, "/"), single
	}
	dir := path.Join(content, defaultOut["tokens-studio"])
	if single {
		return path.Join(dir, tsSingleFile), single
	}
	return dir, single
}

// TokensStudio writes a Tokens Studio multi-file folder in DTCG token
// format: one JSON file per token set, $themes.json and $metadata.json.
//
//   - primitive.json holds primitive tokens at their base values, and is a
//     source set in every theme: designers reference primitives but do not
//     apply them.
//   - semantic.json holds every other token outside a widget, and
//     widgets/<id>.json each widget's tokens; both are enabled in every
//     theme.
//   - <axis>/<value>.json holds the values under that mode key, enabled by
//     the theme <value> in group <axis>. The axis's base value has no set of
//     its own unless a token declares a value under it.
//   - A combined key (appearance:dark+density:touch) gets its own set,
//     <axis>/<value>+<axis>/<value>.json, listed last. Tokens Studio enables
//     a set when any active theme does, so no theme can enable it only
//     when both are active: it is written for reference and enabled by
//     none, and Build reports it (emit-axis-fixed, a warning).
//
// A token's value keeps its aliases as references ("{dotted.path}"), so
// Tokens Studio resolves them through the active sets. A token whose value
// cannot stay a reference (a derived colour, or an alias to a token this
// platform does not write) is written resolved under every key that can
// change it. Retired tokens are not written. Theme IDs are derived from
// the axis and value names, so a rebuild never shows Tokens Studio new
// themes. The penpot profile writes what Penpot reads: rem dimensions in
// px, and numbers as strings, as Penpot's own export does. singleFile
// writes every set, $themes and $metadata as keys of one file instead,
// for teams on Tokens Studio's free plan.
func TokensStudio(p *project.Project, pl config.Platform) (map[string][]byte, error) {
	b, err := newTSBuilder(p, pl)
	if err != nil {
		return nil, err
	}
	order := b.order()
	themes := b.themes()
	meta := &object{}
	meta.set("tokenSetOrder", order)
	out := tsOutPath(p, pl)
	files := map[string][]byte{}
	if tsSingle(pl) {
		doc := &object{}
		for _, name := range order {
			doc.set(name, b.sets[name])
		}
		doc.set("$themes", themes)
		doc.set("$metadata", meta)
		data, err := encodeTS(doc)
		if err != nil {
			return nil, err
		}
		files[out] = data
		return files, nil
	}
	for _, name := range order {
		data, err := encodeTS(b.sets[name])
		if err != nil {
			return nil, err
		}
		files[path.Join(out, name+".json")] = data
	}
	for name, v := range map[string]any{"$themes.json": themes, "$metadata.json": meta} {
		data, err := encodeTS(v)
		if err != nil {
			return nil, err
		}
		files[path.Join(out, name)] = data
	}
	return files, nil
}

// tsBuilder sorts a platform's tokens into Tokens Studio sets.
type tsBuilder struct {
	p       *project.Project
	pl      config.Platform
	penpot  bool
	written map[string]*tokens.Token // the tokens this platform writes, by name
	sets    map[string]*object       // set name → its nested token groups
	keyed   map[string]config.ModeKey
}

func newTSBuilder(p *project.Project, pl config.Platform) (*tsBuilder, error) {
	b := &tsBuilder{p: p, pl: pl, penpot: tsProfile(pl) == ProfilePenpot,
		written: map[string]*tokens.Token{}, sets: map[string]*object{}, keyed: map[string]config.ModeKey{}}
	for _, t := range tsTokens(p, pl) {
		b.written[t.Name] = t
	}
	for _, name := range slices.Sorted(maps.Keys(b.written)) {
		t := b.written[name]
		if err := b.add(t); err != nil {
			return nil, err
		}
	}
	return b, nil
}

// tsTokens are the tokens pl writes to tokens-studio: emitted ones that
// are not retired.
func tsTokens(p *project.Project, pl config.Platform) []*tokens.Token {
	var out []*tokens.Token
	for _, t := range emitted(p, pl, "tokens-studio") {
		if !t.Retired {
			out = append(out, t)
		}
	}
	return out
}

// baseSet is the set t's base value goes to.
func baseSet(t *tokens.Token) string {
	switch {
	case t.Widget != "":
		return "widgets/" + t.Widget
	case t.Tier == "primitive":
		return "primitive"
	}
	return "semantic"
}

// keySet is the set a mode key's values go to: appearance:dark is
// appearance/dark, a combined key its pairs joined by "+".
func keySet(k config.ModeKey) string {
	var parts []string
	for _, pr := range pairsOf(k) {
		parts = append(parts, pr[0]+"/"+pr[1])
	}
	return strings.Join(parts, "+")
}

// add writes t's base value and its mode values into their sets.
func (b *tsBuilder) add(t *tokens.Token) error {
	if b.inlined(t) {
		for _, k := range slices.Concat([]config.ModeKey{""}, modeKeys(b.p.Tokens, t)) {
			v, err := declaredValue(b.p.Tokens, t.Name, k)
			if err != nil {
				return fmt.Errorf("token %q: %w", t.Name, err)
			}
			if err := b.put(t, k, v); err != nil {
				return err
			}
		}
		return nil
	}
	if t.Default != nil {
		if err := b.put(t, "", t.Default); err != nil {
			return err
		}
	}
	for _, k := range slices.SortedFunc(maps.Keys(t.Modes), compareKeys) {
		if err := b.put(t, k, t.Modes[k]); err != nil {
			return err
		}
	}
	return nil
}

// inlined reports whether t must be written resolved: one of its values
// is a derived colour, aliases a token this platform does not write, or
// has a composite part aliasing one whose value changes with the mode. A
// part aliasing an unwritten token that never changes (a border's
// strokeStyle) is written as its literal instead (value), so the other
// parts keep their references.
func (b *tsBuilder) inlined(t *tokens.Token) bool {
	vals := []*tokens.Value{t.Default}
	for _, v := range t.Modes {
		vals = append(vals, v)
	}
	for _, v := range vals {
		if v == nil {
			continue
		}
		if v.Derive != nil || v.Calculate != nil {
			return true
		}
		for _, r := range v.Refs() {
			target := r.Target()
			if b.written[target] != nil {
				continue
			}
			if r.V == v || len(modeKeys(b.p.Tokens, b.p.Tokens.Tokens[target])) > 0 {
				return true
			}
		}
	}
	return false
}

// put writes value v of t into the set for key k ("" is t's base set).
func (b *tsBuilder) put(t *tokens.Token, k config.ModeKey, v *tokens.Value) error {
	set := baseSet(t)
	if k != "" {
		set = keySet(k)
		b.keyed[set] = k
	}
	val, err := b.value(t, v)
	if err != nil {
		return fmt.Errorf("token %q: %w", t.Name, err)
	}
	entry := &object{}
	entry.set("$type", tsTypes[t.Type])
	entry.set("$value", val)
	if t.Description != "" {
		entry.set("$description", t.Description)
	}
	root := b.sets[set]
	if root == nil {
		root = &object{}
		b.sets[set] = root
	}
	return nest(root, t.Path, entry)
}

// nest places entry at path in the nested groups under root.
func nest(root *object, path []string, entry *object) error {
	g := root
	for i, seg := range path {
		j := slices.Index(g.keys, seg)
		if i == len(path)-1 {
			if j >= 0 {
				return fmt.Errorf("%s is both a token and a group", strings.Join(path, "."))
			}
			g.set(seg, entry)
			return nil
		}
		if j < 0 {
			sub := &object{}
			g.set(seg, sub)
			g = sub
			continue
		}
		sub, ok := g.vals[j].(*object)
		if !ok || slices.Contains(sub.keys, "$value") {
			return fmt.Errorf("%s is both a token and a group", strings.Join(path[:i+1], "."))
		}
		g = sub
	}
	return nil
}

// ref is the reference Tokens Studio reads for the token named name.
func (b *tsBuilder) ref(name string) string {
	return "{" + strings.Join(b.written[name].Path, ".") + "}"
}

// value is v, a value of t, as Tokens Studio writes it: a reference when it
// aliases, else its literal.
func (b *tsBuilder) value(t *tokens.Token, v *tokens.Value) (any, error) {
	if v.Alias != "" {
		return b.ref(v.Alias), nil
	}
	if v.Derive != nil || v.Calculate != nil {
		return nil, fmt.Errorf("derived colour reached the writer unresolved")
	}
	if len(v.ShadowRefs) > 0 {
		return b.shadowValue(v)
	}
	return b.literal(v.Lit)
}

// literal is lit in Tokens Studio's form for this profile.
func (b *tsBuilder) literal(lit any) (any, error) {
	switch l := lit.(type) {
	case color.OKLCH:
		return tsColor(l), nil
	case tokens.Dim:
		return b.dim(l), nil
	case float64:
		return b.number(l), nil
	case []string:
		return strings.Join(l, ", "), nil
	case tokens.StrokeStyle:
		return string(l), nil
	case tokens.Composite:
		o := &object{}
		for _, part := range l.Parts {
			lit := part.V.Lit
			switch {
			case part.V.Alias != "" && b.written[part.V.Alias] != nil:
				o.set(part.Key, b.ref(part.V.Alias))
				continue
			case part.V.Alias != "":
				// inlined has checked the target never changes.
				rv, err := declaredValue(b.p.Tokens, part.V.Alias, "")
				if err != nil {
					return nil, err
				}
				lit = rv.Lit
			}
			pv, err := b.literal(lit)
			if err != nil {
				return nil, err
			}
			o.set(part.Key, pv)
		}
		return o, nil
	case []tokens.Shadow:
		out := make([]any, len(l))
		for i, s := range l {
			o := &object{}
			o.set("color", tsColor(s.Color))
			typ := "dropShadow"
			if s.Inset {
				typ = "innerShadow"
			}
			o.set("type", typ)
			o.set("x", b.dim(s.OffsetX))
			o.set("y", b.dim(s.OffsetY))
			o.set("blur", b.dim(s.Blur))
			o.set("spread", b.dim(s.Spread))
			out[i] = o
		}
		if len(out) == 1 {
			return out[0], nil
		}
		return out, nil
	}
	return nil, fmt.Errorf("no Tokens Studio form for %T", lit)
}

// dim is a dimension as a unit string; the penpot profile converts rem
// to px.
func (b *tsBuilder) dim(d tokens.Dim) string {
	if b.penpot && d.Unit == "rem" {
		return num(d.V*remPx) + "px"
	}
	return num(d.V) + d.Unit
}

// number is a plain number; Penpot's export writes numbers as strings.
func (b *tsBuilder) number(v float64) any {
	if b.penpot {
		return num(v)
	}
	return json.Number(num(v))
}

// tsColor is c as hex, mapped into sRGB by CSS Color 4, with an alpha
// byte when it is not opaque: the one colour form both Tokens Studio and
// Penpot read.
func tsColor(c color.OKLCH) string {
	r, g, bl := c.ToSRGB(color.CSSColor4)
	s := fmt.Sprintf("#%02x%02x%02x", byte8(r), byte8(g), byte8(bl))
	if a := byte8(c.Alpha); a != 255 {
		s += fmt.Sprintf("%02x", a)
	}
	return s
}

// order is $metadata's tokenSetOrder: primitive, semantic, each widget's
// set, then the mode sets, single keys in axis and value order as
// airframe.yaml lists them, combined keys last (pair count, then key), so
// a later set wins in Tokens Studio as the more specific key does in
// Airframe.
func (b *tsBuilder) order() []string {
	var out []string
	for _, s := range []string{"primitive", "semantic"} {
		if b.sets[s] != nil {
			out = append(out, s)
		}
	}
	for _, s := range slices.Sorted(maps.Keys(b.sets)) {
		if strings.HasPrefix(s, "widgets/") {
			out = append(out, s)
		}
	}
	// rank places a single-pair key by its axis and value in airframe.yaml;
	// one on an axis or value it does not list sorts after those it does.
	rank := func(k config.ModeKey) [2]int {
		pr := pairsOf(k)[0]
		i := slices.IndexFunc(b.p.Config.Axes, func(a config.Axis) bool { return a.Name == pr[0] })
		if i < 0 {
			return [2]int{len(b.p.Config.Axes), 0}
		}
		j := slices.Index(b.p.Config.Axes[i].Values, pr[1])
		if j < 0 {
			j = len(b.p.Config.Axes[i].Values)
		}
		return [2]int{i, j}
	}
	keys := slices.Collect(maps.Values(b.keyed))
	slices.SortFunc(keys, func(x, y config.ModeKey) int {
		if c := x.Pairs() - y.Pairs(); c != 0 {
			return c
		}
		if x.Pairs() == 1 {
			rx, ry := rank(x), rank(y)
			if c := rx[0] - ry[0]; c != 0 {
				return c
			}
			if c := rx[1] - ry[1]; c != 0 {
				return c
			}
		}
		return strings.Compare(string(x), string(y))
	})
	for _, k := range keys {
		out = append(out, keySet(k))
	}
	return out
}

// themes is $themes.json: one theme per value of each loaded axis, grouped
// by axis, in airframe.yaml's order. Every theme uses primitive as source
// and semantic and the widget sets as enabled, and enables the set of its
// own value when there is one. Combined sets are enabled by none.
func (b *tsBuilder) themes() []any {
	out := []any{}
	for _, a := range b.p.Config.Axes {
		for _, v := range a.Values {
			sel := &object{}
			for _, s := range b.order() {
				switch k, keyed := b.keyed[s]; {
				case s == "primitive":
					sel.set(s, "source")
				case !keyed:
					sel.set(s, "enabled")
				case k == config.ModeKey(a.Name+":"+v):
					sel.set(s, "enabled")
				}
			}
			th := &object{}
			th.set("id", themeID(a.Name, v))
			th.set("name", v)
			th.set("group", a.Name)
			th.set("selectedTokenSets", sel)
			out = append(out, th)
		}
	}
	return out
}

// themeID is a stable ID for the theme of value in axis: the first 40 hex
// digits of a SHA-256 over both names, the length of Tokens Studio's own.
func themeID(axis, value string) string {
	sum := sha256.Sum256([]byte("airframe/tokens-studio/" + axis + "/" + value))
	return hex.EncodeToString(sum[:])[:40]
}

// unappliedWarnings reports, for a platform that emits tokens-studio,
// each mode set no theme enables: a combined key, or a key on an axis
// with no loaded values (emit-axis-fixed, a warning).
func unappliedWarnings(p *project.Project, pl config.Platform) []diag.Diagnostic {
	b, err := newTSBuilder(p, pl)
	if err != nil {
		return nil // the emitter reports it
	}
	var out []diag.Diagnostic
	for _, s := range b.order() {
		k, keyed := b.keyed[s]
		if !keyed {
			continue
		}
		why := ""
		if k.Pairs() > 1 {
			why = "Tokens Studio enables a set when any active theme does, so no theme can enable it only when all of its themes are active"
		} else if a, ok := axisNamed(p.Config, pairsOf(k)[0][0]); !ok || !slices.Contains(a.Values, pairsOf(k)[0][1]) {
			why = "its axis has no loaded value of that name, so no theme enables it"
		} else {
			continue
		}
		out = append(out, diag.Diagnostic{
			Rule: "emit-axis-fixed", Severity: diag.Warn, File: config.File, Path: "platforms." + pl.Name,
			Message: fmt.Sprintf("platform %s: tokens-studio writes the values under %s to set %s, which no theme enables: %s; designers see the values of each axis on its own",
				pl.Name, k, s, why),
			Docs: diag.DocsURL("emit-axis-fixed"),
		})
	}
	return out
}

// declaredValue is the named token's literal under exactly the pairs of
// key, with no axis filled in at its base, as the json emitter resolves:
// the base set holds the unconstrained fallback, and an override of an
// axis's base value stays in that value's set rather than replacing it.
func declaredValue(s *tokens.Set, name string, key config.ModeKey) (*tokens.Value, error) {
	ctx := config.Context{}
	for _, pr := range pairsOf(key) {
		ctx[pr[0]] = pr[1]
	}
	v, err := s.ResolveDeclared(name, ctx)
	if err != nil && key != "" {
		return nil, fmt.Errorf("%v (mode %s)", err, key)
	}
	return v, err
}

// encodeTS writes v as indented JSON with a final newline, unescaped.
func encodeTS(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// shadowValue retains references in Tokens Studio's boxShadow property names.
func (b *tsBuilder) shadowValue(v *tokens.Value) (any, error) {
	layers := v.Lit.([]tokens.Shadow)
	out := make([]any, len(layers))
	for i, layer := range layers {
		item := &object{}
		kind := "dropShadow"
		if layer.Inset {
			kind = "innerShadow"
		}
		for _, key := range []string{"color", "offsetX", "offsetY", "blur", "spread"} {
			part := v.ShadowPart(i, key)
			name := key
			if key == "offsetX" {
				name = "x"
			}
			if key == "offsetY" {
				name = "y"
			}
			if part.Alias != "" && b.written[part.Alias] != nil {
				item.set(name, b.ref(part.Alias))
				continue
			}
			if part.Alias != "" {
				resolved, err := declaredValue(b.p.Tokens, part.Alias, "")
				if err != nil {
					return nil, err
				}
				part = resolved
			}
			value, err := b.literal(part.Lit)
			if err != nil {
				return nil, err
			}
			item.set(name, value)
		}
		item.set("type", kind)
		out[i] = item
	}
	if len(out) == 1 {
		return out[0], nil
	}
	return out, nil
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// The figma format's collections that no axis names
// (docs/specs/2026-12-12-figma.md §4).
const (
	figmaPrimitives = "Primitives"
	figmaTokens     = "Tokens"
	figmaSingleMode = "Value"
	// figmaImportFile is the step-by-step note the figma folder carries.
	figmaImportFile = "IMPORT.md"
)

// The figma format's option defaults: Professional's mode limit, checked
// on 2026-12-12, and the browser's root font size.
const (
	figmaDefaultModeLimit = 10
	figmaDefaultRemBase   = 16
)

// figmaTypes maps an Airframe type to the $type Figma's variables import
// reads (help article "Modes for variables"): dimension in px, duration
// in s, one font family, and fontWeight as a number. A type missing here
// has no variable (unsupportedTypes).
var figmaTypes = map[string]string{
	"color": "color", "dimension": "dimension", "number": "number",
	"fontFamily": "fontFamily", "fontWeight": "number", "duration": "duration",
}

// cssFamilyKeywords are CSS generic families and system keywords: no
// font Figma can load is called that, so a fontFamily list skips them.
var cssFamilyKeywords = map[string]bool{
	"-apple-system": true, "BlinkMacSystemFont": true, "system-ui": true,
	"ui-sans-serif": true, "ui-serif": true, "ui-monospace": true, "ui-rounded": true,
	"sans-serif": true, "serif": true, "monospace": true, "cursive": true,
	"fantasy": true, "emoji": true, "math": true, "fangsong": true,
}

// Figma writes the folder Figma's own variables import reads, laid out
// as docs/specs/2026-12-12-figma.md specifies: <Collection>/<mode>.tokens.json,
// one file per collection and mode, each listing every variable of its
// collection, plus IMPORT.md with the collections in the order to import
// them.
//
//   - A token whose own values vary on one axis goes in that axis's
//     collection (Appearance), one mode per value, base first; on two or
//     more, in their combined collection (Appearance × Density), one mode
//     per combination. A token varies on an axis only when its own values
//     differ between the axis's values, compared one alias step deep, so a
//     component token whose every value is the same alias goes in Tokens.
//     A value written resolved (a derived colour, an alias to a token the
//     platform leaves out) varies wherever its sources do.
//     A deferred axis has no loaded values and makes no modes.
//   - Any other token goes in Primitives (primitives) or Tokens.
//   - An alias to a token in the same collection stays a reference
//     ("{dotted.path}"). An alias across collections is written as the
//     value it resolves to in that mode with com.figma.aliasData naming
//     the target, which Figma's import turns back into an alias. An alias
//     to a token this platform does not write, or a derived colour, is
//     written resolved.
//   - Colours are gamut-mapped into sRGB by CSS Color 4; dimensions are
//     px, rem × options.remBase; a fontFamily list keeps its first family
//     that is not a CSS keyword.
//   - Each variable carries its scopes, by role from its name (or its
//     alias target's), and code syntax from the names the platforms emit.
//     Primitives have no scopes and, unless options.publishPrimitives, are
//     hidden from publishing.
//
// A collection with more modes than options.modeLimit fails the format,
// naming the tokens that need it. Retired tokens are not written.
func Figma(p *project.Project, pl config.Platform) (map[string][]byte, error) {
	b, err := newFigmaBuilder(p, pl)
	if err != nil {
		return nil, err
	}
	out := figmaOutPath(p, pl)
	files := map[string][]byte{}
	for _, c := range b.order() {
		col := b.collections[c]
		for i, mode := range col.modes {
			doc := col.docs[i]
			ext := &object{}
			ext.set("com.figma.modeName", mode)
			doc.set("$extensions", ext)
			data, err := encodeTS(doc)
			if err != nil {
				return nil, err
			}
			files[path.Join(out, c, mode+".tokens.json")] = data
		}
	}
	files[path.Join(out, figmaImportFile)] = b.importNote(header(p))
	return files, nil
}

// figmaOutPath is the folder pl writes figma to.
func figmaOutPath(p *project.Project, pl config.Platform) string {
	return pl.FigmaOutputPath(p.Config.Content)
}

// figmaCollection is one Figma collection: its axes (none for Primitives
// and Tokens), its modes and, per mode, the document of nested groups.
type figmaCollection struct {
	axes  []string
	modes []string
	ctxs  []config.Context
	docs  []*object
	names []string // its tokens, sorted
}

// figmaBuilder sorts a platform's tokens into Figma collections.
type figmaBuilder struct {
	p                 *project.Project
	pl                config.Platform
	modeLimit         int
	remBase           float64
	publishPrimitives bool
	fonts             map[string]string        // options.fonts: fontFamily token → the family Figma gets
	written           map[string]*tokens.Token // the tokens this platform writes, by name
	placed            map[string]string        // token name → its collection
	collections       map[string]*figmaCollection
	deps              map[string]map[string]bool // collection → collections its aliases point into
}

func newFigmaBuilder(p *project.Project, pl config.Platform) (*figmaBuilder, error) {
	b := &figmaBuilder{p: p, pl: pl, modeLimit: figmaDefaultModeLimit, remBase: figmaDefaultRemBase,
		written: map[string]*tokens.Token{}, placed: map[string]string{},
		collections: map[string]*figmaCollection{}, deps: map[string]map[string]bool{}}
	if v, ok := pl.Option("modeLimit"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return nil, &configError{path: "platforms." + pl.Name + ".options.modeLimit", msg: fmt.Sprintf("platform %s: modeLimit must be a whole number of at least 1, not %s", pl.Name, v)}
		}
		b.modeLimit = n
	}
	if v, ok := pl.Option("remBase"); ok {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f <= 0 || math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, &configError{path: "platforms." + pl.Name + ".options.remBase", msg: fmt.Sprintf("platform %s: remBase must be a finite positive number; set options.remBase to a numeric scalar above 0", pl.Name)}
		}
		b.remBase = f
	} else if _, present := pl.Options["remBase"]; present {
		return nil, &configError{path: "platforms." + pl.Name + ".options.remBase", msg: fmt.Sprintf("platform %s: remBase must be a finite positive number; set options.remBase to a numeric scalar above 0", pl.Name)}
	}
	if v, ok := pl.Option("publishPrimitives"); ok {
		b.publishPrimitives = v == "true"
	}
	if m, ok := pl.Options["fonts"].(map[string]any); ok {
		b.fonts = map[string]string{}
		for k, v := range m {
			b.fonts[k], _ = v.(string)
		}
	}
	for _, t := range emitted(p, pl, "figma") {
		if !t.Retired {
			b.written[t.Name] = t
		}
	}
	for _, name := range slices.Sorted(maps.Keys(b.fonts)) {
		if t := b.written[name]; t == nil || t.Type != "fontFamily" {
			return nil, &configError{path: "platforms." + pl.Name + ".options.fonts." + name, msg: fmt.Sprintf("platform %s: fonts names %s, which is not a fontFamily token this platform writes", pl.Name, name)}
		}
	}
	names := slices.Sorted(maps.Keys(b.written))
	over := map[string][]string{}
	for _, name := range names {
		t := b.written[name]
		axes, err := b.axesOf(t)
		if err != nil {
			return nil, err
		}
		c := b.collectionFor(t, axes)
		if c.modes == nil {
			b.fill(c, axes)
		}
		if len(c.modes) > b.modeLimit {
			key := strings.Join(axes, " × ")
			over[key] = append(over[key], name)
			continue
		}
		b.placed[name] = b.collectionName(name, axes)
		c.names = append(c.names, name)
	}
	if len(over) > 0 {
		var parts []string
		for _, k := range slices.Sorted(maps.Keys(over)) {
			parts = append(parts, fmt.Sprintf("%s needs %d modes (%s)", k, len(b.collections[b.collectionName(over[k][0], strings.Split(k, " × "))].modes), strings.Join(over[k], ", ")))
		}
		return nil, &configError{path: "platforms." + pl.Name + ".options.modeLimit",
			msg: fmt.Sprintf("platform %s: figma collections over modeLimit %d: %s; raise modeLimit if your Figma plan allows more modes, or give those tokens values on fewer axes", pl.Name, b.modeLimit, strings.Join(parts, "; "))}
	}
	for name, c := range b.collections {
		if len(c.names) == 0 {
			delete(b.collections, name)
		}
	}
	for _, c := range slices.Sorted(maps.Keys(b.collections)) {
		col := b.collections[c]
		for _, name := range col.names {
			if err := b.put(c, col, b.written[name]); err != nil {
				return nil, err
			}
		}
	}
	return b, nil
}

// axisBase is the value an axis's $value stands for: its base, or its
// first value when it names none.
func axisBase(a config.Axis) string {
	if a.Base != "" || len(a.Values) == 0 {
		return a.Base
	}
	return a.Values[0]
}

// axisValues are a's values, base first, then as airframe.yaml lists them.
func axisValues(a config.Axis) []string {
	base := axisBase(a)
	out := []string{base}
	for _, v := range a.Values {
		if v != base {
			out = append(out, v)
		}
	}
	return out
}

// axesOf lists, in airframe.yaml's order, the loaded axes t's own values
// vary on (see Figma).
func (b *figmaBuilder) axesOf(t *tokens.Token) ([]string, error) {
	// Every axis is a candidate, not only those t's own mode keys name:
	// a value written resolved (a derived colour, an alias to a token
	// this platform leaves out) varies wherever its sources do.
	var cand []string
	for _, a := range b.p.Config.Axes {
		if !a.Deferred() && len(a.Values) > 1 {
			cand = append(cand, a.Name)
		}
	}
	var out []string
	for _, axis := range cand {
		varies, err := b.variesOn(t, cand, axis)
		if err != nil {
			return nil, err
		}
		if varies {
			out = append(out, axis)
		}
	}
	return out, nil
}

// variesOn reports whether t's own value, in some context over axes,
// changes when only axis changes.
func (b *figmaBuilder) variesOn(t *tokens.Token, axes []string, axis string) (bool, error) {
	for _, ctx := range b.contexts(axes) {
		first, err := b.rawKey(t, ctx)
		if err != nil {
			return false, err
		}
		a, _ := axisNamed(b.p.Config, axis)
		for _, v := range a.Values {
			alt := maps.Clone(ctx)
			alt[axis] = v
			k, err := b.rawKey(t, alt)
			if err != nil {
				return false, err
			}
			if k != first {
				return true, nil
			}
		}
	}
	return false, nil
}

// keptAlias is the token v aliases when Figma gets the alias itself: a
// plain alias to a token this platform writes. Derived colours and
// calculations use Alias only for their source and must be written resolved.
func (b *figmaBuilder) keptAlias(v *tokens.Value) string {
	if v == nil || v.Alias == "" || v.Derive != nil || v.Calculate != nil || b.written[v.Alias] == nil {
		return ""
	}
	return v.Alias
}

// rawKey identifies t's own value in ctx, one alias step deep: the alias
// Figma keeps, or else the literal it resolves to.
func (b *figmaBuilder) rawKey(t *tokens.Token, ctx config.Context) (string, error) {
	v, _ := b.p.Tokens.ValueFor(t.Name, ctx)
	if a := b.keptAlias(v); a != "" {
		return "alias:" + a, nil
	}
	r, err := b.p.Tokens.Resolve(t.Name, ctx)
	if err != nil {
		return "", fmt.Errorf("token %q: %w", t.Name, err)
	}
	data, err := json.Marshal(DTCGValue(r.Lit))
	return "lit:" + string(data), err
}

// contexts lists every context over axes, each axis's values base first,
// the first axis varying slowest.
func (b *figmaBuilder) contexts(axes []string) []config.Context {
	out := []config.Context{{}}
	for _, name := range axes {
		a, _ := axisNamed(b.p.Config, name)
		var next []config.Context
		for _, ctx := range out {
			for _, v := range axisValues(a) {
				c := maps.Clone(ctx)
				c[name] = v
				next = append(next, c)
			}
		}
		out = next
	}
	return out
}

// collectionName is the collection a token of that name with those axes
// goes to.
func (b *figmaBuilder) collectionName(name string, axes []string) string {
	if len(axes) == 0 {
		if t := b.written[name]; t != nil && t.Tier == "primitive" {
			return figmaPrimitives
		}
		return figmaTokens
	}
	titled := make([]string, len(axes))
	for i, a := range axes {
		titled[i] = strings.ToUpper(a[:1]) + a[1:]
	}
	return strings.Join(titled, " × ")
}

// collectionFor is the collection t goes to, made empty if new.
func (b *figmaBuilder) collectionFor(t *tokens.Token, axes []string) *figmaCollection {
	name := b.collectionName(t.Name, axes)
	c := b.collections[name]
	if c == nil {
		c = &figmaCollection{axes: axes}
		b.collections[name] = c
	}
	return c
}

// fill sets a new collection's modes from its axes.
func (b *figmaBuilder) fill(c *figmaCollection, axes []string) {
	if len(axes) == 0 {
		c.modes, c.ctxs = []string{figmaSingleMode}, []config.Context{{}}
	} else {
		for _, ctx := range b.contexts(axes) {
			vals := make([]string, len(axes))
			for i, a := range axes {
				vals[i] = ctx[a]
			}
			c.modes = append(c.modes, strings.Join(vals, " + "))
			c.ctxs = append(c.ctxs, ctx)
		}
	}
	c.docs = make([]*object, len(c.modes))
	for i := range c.docs {
		c.docs[i] = &object{}
	}
}

// put writes t into every mode document of collection c (named cname).
func (b *figmaBuilder) put(cname string, c *figmaCollection, t *tokens.Token) error {
	for i, ctx := range c.ctxs {
		entry, err := b.entry(cname, t, ctx)
		if err != nil {
			return err
		}
		if err := nest(c.docs[i], t.Path, entry); err != nil {
			return fmt.Errorf("token %q: %w", t.Name, err)
		}
	}
	return nil
}

// entry is t's variable entry for the mode ctx of collection cname.
func (b *figmaBuilder) entry(cname string, t *tokens.Token, ctx config.Context) (*object, error) {
	e := &object{}
	e.set("$type", figmaTypes[t.Type])
	ext := &object{}
	raw, _ := b.p.Tokens.ValueFor(t.Name, ctx)
	var alias string
	if a := b.keptAlias(raw); a != "" && b.placed[a] != "" {
		alias = a
	}
	// options.fonts names the family Figma gets for a fontFamily token; a
	// token it names drops its alias, and a cross-collection alias to one
	// carries that family as its resolved value.
	family, hasFamily := b.fonts[t.Name]
	if hasFamily {
		alias = ""
	} else if alias != "" {
		family, hasFamily = b.fonts[alias]
	}
	switch {
	case alias != "" && b.placed[alias] == cname:
		e.set("$value", "{"+strings.Join(b.written[alias].Path, ".")+"}")
	default:
		r, err := b.p.Tokens.Resolve(t.Name, ctx)
		if err != nil {
			return nil, fmt.Errorf("token %q: %w", t.Name, err)
		}
		var v any = family
		if !hasFamily {
			if v, err = b.literal(r.Lit); err != nil {
				return nil, fmt.Errorf("token %q: %w", t.Name, err)
			}
		}
		e.set("$value", v)
		if alias != "" {
			target := b.placed[alias]
			if b.deps[cname] == nil {
				b.deps[cname] = map[string]bool{}
			}
			b.deps[cname][target] = true
			ad := &object{}
			ad.set("targetVariableName", strings.Join(b.written[alias].Path, "/"))
			ad.set("targetVariableSetName", target)
			ext.set("com.figma.aliasData", ad)
		}
	}
	if d := figmaDescription(t); d != "" {
		e.set("$description", d)
	}
	if sc := b.scopes(t); sc != nil {
		ext.set("com.figma.scopes", sc)
	}
	if cs := b.codeSyntax(t); len(cs.keys) > 0 {
		ext.set("com.figma.codeSyntax", cs)
	}
	if t.Tier == "primitive" && !b.publishPrimitives {
		ext.set("com.figma.hiddenFromPublishing", true)
	}
	e.set("$extensions", ext)
	return e, nil
}

// literal is lit as Figma's import reads it.
func (b *figmaBuilder) literal(lit any) (any, error) {
	switch l := lit.(type) {
	case color.OKLCH:
		r, g, bl := l.ToSRGB(color.CSSColor4)
		c := &object{}
		c.set("colorSpace", "srgb")
		c.set("components", []json.Number{figmaChannel(r), figmaChannel(g), figmaChannel(bl)})
		c.set("alpha", figmaChannel(l.Alpha))
		// The hex is of the channels as written, as Figma derives its own.
		c.set("hex", fmt.Sprintf("#%02x%02x%02x", byte8(round4(r)), byte8(round4(g)), byte8(round4(bl))))
		return c, nil
	case tokens.Dim:
		v := l.V
		if l.Unit == "rem" {
			v *= b.remBase
		}
		return unit(v, "px"), nil
	case tokens.Duration:
		v := l.V
		if l.Unit == "ms" {
			v /= 1000
		}
		return unit(v, "s"), nil
	case float64:
		return json.Number(num(l)), nil
	case []string:
		return figmaFamily(l), nil
	}
	return nil, fmt.Errorf("no Figma variable for %T", lit)
}

// figmaChannel is a colour channel in [0, 1] to four places, as Airframe
// writes components elsewhere: far finer than the 8-bit hex beside it,
// and coarse enough to drop the noise of the round trip through OKLCH.
func figmaChannel(v float64) json.Number {
	return json.Number(num(round4(min(1, max(0, v)))))
}

// figmaFamily is the first family of a fontFamily list Figma can load:
// the first that is not a CSS keyword, else the first.
func figmaFamily(fams []string) string {
	for _, f := range fams {
		if !cssFamilyKeywords[f] {
			return f
		}
	}
	if len(fams) == 0 {
		return ""
	}
	return fams[0]
}

// figmaDescription is t's description with a last line of what Figma does
// not know: its tier and owner or widget.
func figmaDescription(t *tokens.Token) string {
	var facts []string
	if t.Tier != "" {
		facts = append(facts, "tier: "+t.Tier)
	}
	if t.Component != "" {
		facts = append(facts, "owner: "+t.Component)
	}
	if t.Widget != "" {
		facts = append(facts, "widget: "+t.Widget)
	}
	line := strings.Join(facts, " · ")
	switch {
	case t.Description == "":
		return line
	case line == "":
		return t.Description
	}
	return t.Description + "\n\n" + line
}

// figmaRoles maps a name segment to the scopes a colour or dimension with
// it gets (docs/specs/2026-12-12-figma.md §5.1), in the order tried.
var figmaRoles = []struct {
	typ      string
	segments []string
	scopes   []string
}{
	{"color", []string{"bg", "surface", "fill"}, []string{"FRAME_FILL", "SHAPE_FILL"}},
	{"color", []string{"label", "text", "ink"}, []string{"TEXT_FILL"}},
	{"color", []string{"border", "separator", "stroke"}, []string{"STROKE"}},
	{"dimension", []string{"radius"}, []string{"CORNER_RADIUS"}},
	{"dimension", []string{"gap", "padding", "space", "inset"}, []string{"GAP"}},
	{"dimension", []string{"h", "w", "height", "width"}, []string{"WIDTH_HEIGHT"}},
	{"dimension", []string{"text", "size"}, []string{"FONT_SIZE"}},
	{"number", []string{"opacity"}, []string{"OPACITY"}},
}

// Native DTCG uses STROKE and FONT_STYLE; the Plugin API spellings
// STROKE_COLOR and FONT_WEIGHT are ignored by Figma's native import.
//
// figmaFallback are the scopes of a token whose name, and whose alias
// targets' names, say nothing of its role.
var figmaFallback = map[string][]string{
	"color":      {"ALL_FILLS", "STROKE"},
	"dimension":  {"GAP", "WIDTH_HEIGHT", "CORNER_RADIUS"},
	"fontFamily": {"FONT_FAMILY"},
	"fontWeight": {"FONT_STYLE"},
	// number and duration have none: with no scopes key Figma offers the
	// variable everywhere. An empty list cannot hide it from a native
	// picker. Native import treats primitives' empty list as ALL_SCOPES too;
	// their hidden-from-publishing flag still keeps them out of libraries.
}

// scopes is t's com.figma.scopes: none for a primitive, else by the role
// its name gives, else by its alias targets' names, else the fallback.
func (b *figmaBuilder) scopes(t *tokens.Token) []string {
	if t.FigmaScopes != nil {
		return figmaNativeScopes(t.FigmaScopes)
	}
	if t.Tier == "primitive" {
		return []string{}
	}
	seen := map[string]bool{}
	for u := t; u != nil && !seen[u.Name]; {
		seen[u.Name] = true
		if u.FigmaScopes != nil {
			return figmaNativeScopes(u.FigmaScopes)
		}
		if s, ok := figmaRole(u.Type, u.Name); ok {
			return s
		}
		if u.Default == nil || u.Default.Alias == "" {
			break
		}
		u = b.p.Tokens.Tokens[u.Default.Alias]
	}
	return slices.Clone(figmaFallback[t.Type]) // nil: no scopes key
}

// figmaRole is the scopes a token of type typ named name gets from a
// whole "-"-separated segment of its name.
func figmaRole(typ, name string) ([]string, bool) {
	segs := strings.Split(name, "-")
	for _, r := range figmaRoles {
		if r.typ != typ {
			continue
		}
		for _, s := range r.segments {
			if slices.Contains(segs, s) {
				return slices.Clone(r.scopes), true
			}
		}
	}
	return nil, false
}

// codeSyntax is t's com.figma.codeSyntax: WEB when some platform emits
// css, iOS when one emits swift, ANDROID when one emits kotlin, each as
// that emitter names the token.
func (b *figmaBuilder) codeSyntax(t *tokens.Token) *object {
	cfg := b.p.Config
	emits := func(format string) bool {
		return slices.ContainsFunc(cfg.Platforms, func(pl config.Platform) bool { return slices.Contains(pl.Emit, format) })
	}
	o := &object{}
	if i := slices.IndexFunc(cfg.Platforms, func(pl config.Platform) bool { return slices.Contains(pl.Emit, "css") }); i >= 0 {
		o.set("WEB", "var("+cssVarName(cfg.Platforms[i].CSSPrefix, t.Name)+")")
	}
	for _, f := range [][2]string{{"swift", "iOS"}, {"kotlin", "ANDROID"}} {
		if !emits(f[0]) {
			continue
		}
		typ, _ := Apply(cfg.NamingFor(f[0]), t.Name)
		member := NameFor(cfg, t, f[0])
		if f[0] == "swift" {
			member = SwiftIdent(member)
		}
		if typ != "" {
			member = typ + "." + member
		}
		o.set(f[1], member)
	}
	return o
}

// order lists the collections in the order to import them: after every
// collection their aliases point into, ties as Primitives, then the
// single-axis collections in airframe.yaml's order, then combined ones,
// then Tokens. Collections that alias each other keep that order and
// importNote says to import the first again.
func (b *figmaBuilder) order() []string {
	rank := func(c string) [2]int {
		switch {
		case c == figmaPrimitives:
			return [2]int{0, 0}
		case c == figmaTokens:
			return [2]int{3, 0}
		}
		col := b.collections[c]
		i := slices.IndexFunc(b.p.Config.Axes, func(a config.Axis) bool { return a.Name == col.axes[0] })
		if len(col.axes) == 1 {
			return [2]int{1, i}
		}
		return [2]int{2, i}
	}
	pending := slices.SortedFunc(maps.Keys(b.collections), func(x, y string) int {
		rx, ry := rank(x), rank(y)
		if rx != ry {
			if rx[0] != ry[0] {
				return rx[0] - ry[0]
			}
			return rx[1] - ry[1]
		}
		return strings.Compare(x, y)
	})
	var out []string
	done := map[string]bool{}
	for len(pending) > 0 {
		pick := -1
		for i, c := range pending {
			ready := true
			for d := range b.deps[c] {
				if d != c && !done[d] {
					ready = false
				}
			}
			if ready {
				pick = i
				break
			}
		}
		if pick < 0 {
			pick = 0 // a cycle: importNote says to import it again
		}
		out = append(out, pending[pick])
		done[pending[pick]] = true
		pending = slices.Delete(pending, pick, pick+1)
	}
	return out
}

// importNote is IMPORT.md: how to bring the folder into Figma, collection
// by collection, in order.
func (b *figmaBuilder) importNote(head string) []byte {
	var s strings.Builder
	fmt.Fprintf(&s, "<!-- %s -->\n\n# Import into Figma\n\n", head)
	s.WriteString("Figma's variables import needs a Professional plan or above. Import the collections in this order, so every alias points at a variable that already exists. For each one, create a collection with exactly the name given (aliases between collections find their target by it), then drag in its files. Each file becomes a mode; rename the first mode if Figma does not take its name from the file.\n\n")
	order := b.order()
	seen := map[string]bool{}
	var again []string
	for i, c := range order {
		col := b.collections[c]
		files := make([]string, len(col.modes))
		for j, m := range col.modes {
			files[j] = "`" + c + "/" + m + ".tokens.json`"
		}
		noun := "variables"
		if len(col.names) == 1 {
			noun = "variable"
		}
		fmt.Fprintf(&s, "%d. **%s** (%d %s): %s\n", i+1, c, len(col.names), noun, strings.Join(files, ", "))
		for d := range b.deps[c] {
			if d != c && !seen[d] && !slices.Contains(again, c) {
				again = append(again, c)
			}
		}
		seen[c] = true
	}
	if len(again) > 0 {
		slices.Sort(again)
		fmt.Fprintf(&s, "\nSome collections alias each other. Once all are in, import %s again with Import mode on each mode, so their aliases resolve.\n", strings.Join(again, ", "))
	}
	return []byte(s.String())
}

// BuildFigma builds only the selected platform's Figma files, retaining p's
// full platform configuration for code bindings. p must be a loaded project;
// pl supplies output paths, filters and options. It returns unsupported-token
// warnings, or an error diagnostic with no partial files if the emitter fails.
// Unlike Build, pl's other formats and unrelated platforms are never emitted.
// For example: files, findings := BuildFigma(p, p.Config.Platforms[0]).
func BuildFigma(p *project.Project, pl config.Platform) (map[string][]byte, []diag.Diagnostic) {
	files, err := Figma(p, pl)
	if err != nil {
		return nil, []diag.Diagnostic{failure(pl, "figma", err)}
	}
	return files, unsupportedWarnings(p, pl, "figma")
}

// FigmaExport is the figma folder ExportFigma builds: Dir is where it
// goes from the project root, Files its files by repo-relative path, and
// Configured whether a platform of airframe.yaml emits figma (so build
// keeps the folder current) or the export used the defaults.
type FigmaExport struct {
	Dir        string
	Files      map[string][]byte
	Configured bool
}

// ExportFigma builds the figma folder whether or not airframe.yaml asks
// for one, for the apps' Export for Figma command: with the first
// platform that emits figma, its options, filter and out, or else with a
// platform of its own at the defaults. The diagnostics are build's for
// that platform alone.
func ExportFigma(p *project.Project) (FigmaExport, []diag.Diagnostic) {
	var pl *config.Platform
	for i := range p.Config.Platforms {
		if slices.Contains(p.Config.Platforms[i].Emit, "figma") {
			pl = &p.Config.Platforms[i]
			break
		}
	}
	q := p
	configured := pl != nil
	if !configured {
		name := "figma"
		for slices.ContainsFunc(p.Config.Platforms, func(o config.Platform) bool { return o.Name == name }) {
			name += "-export"
		}
		cfg := *p.Config
		cfg.Platforms = append(slices.Clone(p.Config.Platforms), config.Platform{Name: name, Emit: []string{"figma"}})
		cp := *p
		cp.Config = &cfg
		q = &cp
		pl = &cfg.Platforms[len(cfg.Platforms)-1]
	}
	dir := figmaOutPath(q, *pl)
	built, ds := Build(q, []string{pl.Name})
	files := map[string][]byte{}
	for name, data := range built {
		if strings.HasPrefix(name, dir+"/") { // not the platform's other formats
			files[name] = data
		}
	}
	return FigmaExport{Dir: dir, Files: files, Configured: configured}, ds
}

// figmaNativeScopes translates only at the file boundary: Figma's native
// import drops the API spellings of these two scopes (native verification
// in docs/verification/2026-12-12-figma-native-import.md).
func figmaNativeScopes(scopes []string) []string {
	result := slices.Clone(scopes)
	for index, scope := range result {
		switch scope {
		case "STROKE_COLOR":
			result[index] = "STROKE"
		case "FONT_WEIGHT":
			result[index] = "FONT_STYLE"
		}
	}
	return result
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// Scope is where one CSS block applies: a selector, inside zero or more
// nested @media conditions.
type Scope struct {
	// Media holds the nested @media conditions, outermost first.
	Media []string
	// Selector is the block's selector, starting from :root.
	Selector string
}

// option is one way an axis value is spelled: an optional media condition
// and a compound appended to the selector.
type option struct {
	media    []string
	compound string
}

// CSS writes every token as a custom property: the default values on
// :root, then one block per scope of every mode key some token uses.
// Blocks go in (pair count, key) order and declarations in name order. An
// alias is written as var(--target), so overrides cascade. A token with an
// alias to one the platform's tokens filter leaves out is written as its
// resolved value instead, in every mode key that can change it, as the
// json emitter writes every token; an alias to a token whose emit list
// leaves out css is an error. A token with a derived colour (a relative
// colour, "from") is written so too, as the literal it resolves to in
// every mode key that can change it, so no browser needs relative colour
// syntax. The platform's declarations option adds plain declarations
// (color-scheme: dark) to the top of a mode key's blocks, in file order,
// writing the key's blocks even when no token has a value there.
func CSS(p *project.Project, pl config.Platform) (map[string][]byte, error) {
	out, _, err := buildCSS(p, pl)
	return out, err
}

// cssProperty is t's custom property on platform pl: --{name}, or
// --<prefix>-{name} with the prefix option.
func cssProperty(pl config.Platform, t *tokens.Token) string { return cssVarName(pl.CSSPrefix, t.Name) }

// cssVarName is the custom property for token name under prefix ("" for
// none).
func cssVarName(prefix, name string) string {
	if prefix == "" {
		return "--" + name
	}
	return "--" + prefix + "-" + name
}

// buildCSS is CSS, also returning the tokens it declared, which
// ReferenceNames reads.
func buildCSS(p *project.Project, pl config.Platform) (map[string][]byte, []*tokens.Token, error) {
	toks := emitted(p, pl, "css")
	inCSS, inFormatCSS := map[string]bool{}, map[string]bool{}
	for _, t := range toks {
		inCSS[t.Name] = true
	}
	for _, t := range inFormat(p, "css") {
		inFormatCSS[t.Name] = true
	}
	// inlined holds, for each token with an alias the filter dropped the
	// target of, the mode keys whose resolved values it is written with.
	inlined := map[string]map[config.ModeKey]bool{}
	keys := map[config.ModeKey]bool{"": true}
	for _, t := range toks {
		vals := []*tokens.Value{t.Default}
		for _, v := range t.Modes {
			vals = append(vals, v)
		}
		if slices.ContainsFunc(vals, func(v *tokens.Value) bool {
			return v != nil && (v.Derive != nil || v.Calculate != nil || slices.ContainsFunc(v.Refs(), func(r tokens.Ref) bool {
				return !inCSS[r.Target()] && (inFormatCSS[r.Target()] || len(v.ShadowRefs) > 0)
			}))
		}) {
			own := map[config.ModeKey]bool{"": true}
			for _, k := range modeKeys(p.Tokens, t) {
				own[k] = true
			}
			inlined[t.Name] = own
		}
		for k := range t.Modes {
			keys[k] = true
		}
		for k := range inlined[t.Name] {
			keys[k] = true
		}
	}
	for k := range pl.CSSDeclarations {
		keys[k] = true
	}
	if err := cssPartCollisions(toks); err != nil {
		return nil, nil, err
	}
	var b strings.Builder
	b.WriteString("/* " + header(p) + " */\n")
	for _, key := range slices.SortedFunc(maps.Keys(keys), compareKeys) {
		var decls []string
		for _, d := range pl.CSSDeclarations[key] {
			decls = append(decls, d.Property+": "+d.Value+";")
		}
		for _, t := range toks {
			if own, ok := inlined[t.Name]; ok {
				if !own[key] {
					continue
				}
				v, err := resolvedValue(p.Tokens, t.Name, key)
				if err != nil {
					return nil, nil, fmt.Errorf("--%s: %v", t.Name, err)
				}
				if tokens.IsComposite(t.Type) {
					ds, err := compositeDecls(pl.CSSPrefix, t, v, inCSS, key, cssSpring(p.Tokens, t, key, true))
					if err != nil {
						return nil, nil, err
					}
					decls = append(decls, ds...)
					continue
				}
				val := springOr(cssSpring(p.Tokens, t, key, true), cssValue(pl.CSSPrefix, v))
				if val == "" {
					return nil, nil, fmt.Errorf("--%s: cannot write its value as CSS%s", t.Name, inMode(key))
				}
				decls = append(decls, cssProperty(pl, t)+": "+val+";")
				continue
			}
			v := t.Default
			if key != "" {
				v = t.Modes[key]
			}
			if v == nil {
				continue
			}
			if v.Alias != "" && !inCSS[v.Alias] {
				return nil, nil, fmt.Errorf("--%s aliases %s, which is not emitted to css%s", t.Name, v.Alias, inMode(key))
			}
			if tokens.IsComposite(t.Type) {
				ds, err := compositeDecls(pl.CSSPrefix, t, v, inCSS, key, cssSpring(p.Tokens, t, key, false))
				if err != nil {
					return nil, nil, err
				}
				decls = append(decls, ds...)
				continue
			}
			val := springOr(cssSpring(p.Tokens, t, key, false), cssValue(pl.CSSPrefix, v))
			if val == "" {
				return nil, nil, fmt.Errorf("--%s: cannot write its value as CSS%s", t.Name, inMode(key))
			}
			decls = append(decls, cssProperty(pl, t)+": "+val+";")
		}
		if len(decls) == 0 {
			continue
		}
		scopes, err := Scopes(p.Config, key)
		if err != nil {
			return nil, nil, err
		}
		for _, sc := range scopes {
			b.WriteByte('\n')
			writeBlock(&b, sc, decls)
		}
	}
	return map[string][]byte{outPath(p, pl, "css"): []byte(b.String())}, toks, nil
}

// cssPartSuffix is the suffix a composite part's custom property adds to
// its token's: --heading-font-size, --card-border-color.
var cssPartSuffix = map[string]string{
	"fontFamily": "-font-family", "fontSize": "-font-size", "fontWeight": "-font-weight",
	"letterSpacing": "-letter-spacing", "lineHeight": "-line-height",
	"color": "-color", "width": "-width", "style": "-style",
	"duration": "-duration", "delay": "-delay", "timingFunction": "-timing-function",
}

// CSSPartProperty is the custom property the CSS emitter writes a
// composite token's part as: --<name>-font-size for fontSize.
func CSSPartProperty(prefix, name, part string) string {
	return cssVarName(prefix, name) + cssPartSuffix[part]
}

// cssShorthand is the value of a composite token's own custom property:
// the CSS shorthand (font, border, transition) built from its part
// properties, so a mode that changes one part changes it. letterSpacing
// has no place in font, so a typography token's letter-spacing is only its
// part property. A transition's shorthand names no property, so it reads
// as "transition: var(--x)" (all properties) or "transition: opacity
// var(--x)"; CSS takes its first time as the duration, the second as the
// delay.
func cssShorthand(prefix string, t *tokens.Token) string {
	part := func(k string) string { return "var(" + CSSPartProperty(prefix, t.Name, k) + ")" }
	switch t.Type {
	case "typography":
		return part("fontWeight") + " " + part("fontSize") + "/" + part("lineHeight") + " " + part("fontFamily")
	case "border":
		return part("width") + " " + part("style") + " " + part("color")
	case "transition":
		return part("duration") + " " + part("timingFunction") + " " + part("delay")
	}
	return ""
}

// compositeDecls writes v, a value of composite token t, as one custom
// property per part (an aliased part as var(--target)) and then t's own
// property, the shorthand over them. A whole-value alias to another
// composite reads that token's part properties.
func compositeDecls(prefix string, t *tokens.Token, v *tokens.Value, inCSS map[string]bool, key config.ModeKey, spring *tokens.Spring) ([]string, error) {
	var out []string
	for _, sp := range tokens.CompositeParts(t.Type) {
		prop := CSSPartProperty(prefix, t.Name, sp.Key)
		var val string
		switch c, ok := v.Lit.(tokens.Composite); {
		case v.Alias != "":
			val = "var(" + CSSPartProperty(prefix, v.Alias, sp.Key) + ")"
		case ok:
			pv := c.Part(sp.Key)
			if pv.Alias != "" && !inCSS[pv.Alias] {
				return nil, fmt.Errorf("%s aliases %s, which is not emitted to css%s", prop, pv.Alias, inMode(key))
			}
			val = cssValue(prefix, pv)
		}
		if sp.Key == "timingFunction" {
			val = springOr(spring, val)
		}
		if val == "" {
			return nil, fmt.Errorf("%s: cannot write its value as CSS%s", prop, inMode(key))
		}
		out = append(out, prop+": "+val+";")
	}
	return append(out, cssVarName(prefix, t.Name)+": "+cssShorthand(prefix, t)+";"), nil
}

// cssSpring is the spring whose easing CSS writes for t in mode key, or
// nil to write its value as it is. A token's own spring is its $value's
// (key ""), whatever form the fallback takes: a literal, an alias, or a
// transition whose timingFunction aliases. A value written through var()
// carries the spring of what it reads, which is written there; a value
// inlined (its alias is not emitted to CSS) has no var() to carry it, so
// the spring is followed through the alias chain as the natives do.
func cssSpring(set *tokens.Set, t *tokens.Token, key config.ModeKey, inlined bool) *tokens.Spring {
	if t.Type != "cubicBezier" && t.Type != "transition" {
		return nil
	}
	if key == "" && t.Spring != nil {
		return t.Spring
	}
	if inlined {
		return set.SpringFor(t.Name, key.Context())
	}
	return nil
}

// springOr is spring's CSS easing, or val when spring is nil.
func springOr(spring *tokens.Spring, val string) string {
	if spring == nil {
		return val
	}
	return CSSLinear(*spring)
}

// springTolerance is how far, as a share of the travel, CSSLinear's
// straight lines may stray from the spring: under what a person sees.
const springTolerance = 0.005

// CSSLinear is spring s as a CSS linear() easing over its settle time:
// the fewest stops that keep within springTolerance of it, each after the
// first and before the last placed at its time as a percentage.
func CSSLinear(s tokens.Spring) string {
	stops := s.Stops(springTolerance)
	parts := make([]string, len(stops))
	for i, st := range stops {
		parts[i] = num(st.X)
		if i > 0 && i < len(stops)-1 {
			parts[i] += " " + pct(st.T*100)
		}
	}
	return "linear(" + strings.Join(parts, ", ") + ")"
}

// pct is v as a CSS percentage, to 0.01%: dense stops 1 ms apart in a
// settle time under 10 s stay in order at that precision.
func pct(v float64) string {
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64) + "%"
}

// cssPartCollisions reports a composite part's property that another
// emitted token's property already is: --heading-font-size for both
// heading's fontSize and a token named heading-font-size.
func cssPartCollisions(toks []*tokens.Token) error {
	own := map[string]string{}
	for _, t := range toks {
		own[cssVarName("", t.Name)] = t.Name
	}
	for _, t := range toks {
		for _, sp := range tokens.CompositeParts(t.Type) {
			if other, ok := own[CSSPartProperty("", t.Name, sp.Key)]; ok {
				return fmt.Errorf("%s is both token %s and %s token %s's %s; rename one", CSSPartProperty("", t.Name, sp.Key), other, t.Type, t.Name, sp.Key)
			}
		}
	}
	return nil
}

// inMode is " (mode <key>)" for an override and "" for $value.
func inMode(k config.ModeKey) string {
	if k == "" {
		return ""
	}
	return " (mode " + string(k) + ")"
}

func writeBlock(b *strings.Builder, sc Scope, decls []string) {
	ind := ""
	for _, m := range sc.Media {
		b.WriteString(ind + m + " {\n")
		ind += "  "
	}
	b.WriteString(ind + sc.Selector + " {\n")
	for _, d := range decls {
		b.WriteString(ind + "  " + d + "\n")
	}
	b.WriteString(ind + "}\n")
	for range sc.Media {
		ind = ind[2:]
		b.WriteString(ind + "}\n")
	}
}

// Scopes expands a mode key into its CSS scopes, the mapping the emitter
// writes and the importer inverts. Starting from :root, each of the key's
// pairs, in the key's own order, multiplies the scopes by that value's
// spellings: media lists concatenate (outermost first), compounds append.
// The scopes are returned in emit order, the order their blocks are written.
func Scopes(cfg *config.Config, key config.ModeKey) ([]Scope, error) {
	out := []Scope{{Selector: ":root"}}
	for _, pr := range pairsOf(key) {
		ax, _ := axisNamed(cfg, pr[0])
		opts, err := options(ax, pr[1])
		if err != nil {
			return nil, err
		}
		next := make([]Scope, 0, len(out)*len(opts))
		for _, s := range out {
			for _, o := range opts {
				next = append(next, Scope{
					Media:    slices.Concat(s.Media, o.media),
					Selector: s.Selector + o.compound,
				})
			}
		}
		out = next
	}
	return out, nil
}

func axisNamed(cfg *config.Config, name string) (config.Axis, bool) {
	for _, a := range cfg.Axes {
		if a.Name == name {
			return a, true
		}
	}
	return config.Axis{}, false
}

// options lists how ax=val is spelled in CSS: its explicit selectors, else
// [attr='val']; plus, when Also is set, its media condition on
// :root:not([attr]), a fallback only while the attribute is unset.
func options(ax config.Axis, val string) ([]option, error) {
	pair := ax.Name + ":" + val
	// The also media condition is a fallback for while the attribute is
	// unset, so an explicit attribute value always wins; config.Load
	// guarantees the axis has the attr it needs.
	also := strings.TrimSpace(ax.Web.Also[val])
	var out []option
	if sels := ax.Web.Selectors[val]; len(sels) > 0 {
		for _, s := range sels {
			o, ok := parseSelector(s)
			if !ok {
				return nil, &configError{
					path: "modes." + ax.Name + ".web." + val,
					msg: fmt.Sprintf("%s: web selector %q must be :root followed by a compound selector, "+
						"optionally after @media (…)", pair, s),
				}
			}
			out = append(out, o)
		}
	} else {
		if ax.Web.Attr == "" {
			return nil, &configError{
				path: "modes." + ax.Name + ".web",
				msg:  fmt.Sprintf("%s: the axis has no web attr and no selector for %s, so CSS cannot scope it", pair, val),
			}
		}
		out = append(out, option{compound: "[" + ax.Web.Attr + "='" + val + "']"})
	}
	if also != "" {
		if !strings.HasPrefix(also, "@media ") || len(also) == len("@media ") {
			return nil, &configError{
				path: "modes." + ax.Name + ".web.also." + val,
				msg:  fmt.Sprintf("%s: web also %q must be an @media condition", pair, also),
			}
		}
		out = append(out, option{media: []string{also}, compound: ":not([" + ax.Web.Attr + "])"})
	}
	return out, nil
}

// parseSelector splits "[@media (…) ]:root<compound>" into its media
// condition and compound. ok is false when the selector does not start
// with :root (after any media condition) or the remainder is not one
// compound selector.
func parseSelector(s string) (option, bool) {
	s = strings.TrimSpace(s)
	var o option
	if strings.HasPrefix(s, "@media") {
		depth, at := 0, -1
		for i := len("@media"); i < len(s); i++ {
			switch s[i] {
			case '(':
				depth++
			case ')':
				depth--
			}
			if depth == 0 && strings.HasPrefix(s[i:], ":root") && isSpace(s[i-1]) {
				at = i
				break
			}
		}
		media := strings.TrimSpace(s[:max(at, 0)])
		if at < 0 || media == "@media" {
			return o, false
		}
		o.media, s = []string{media}, s[at:]
	}
	rest, ok := strings.CutPrefix(s, ":root")
	if !ok || !oneCompound(rest) {
		return o, false
	}
	o.compound = rest
	return o, true
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' }

// oneCompound reports whether s continues a compound selector: it does
// not extend the :root name, and has no combinator or list comma outside
// brackets, parentheses and quotes.
func oneCompound(s string) bool {
	if s == "" {
		return true
	}
	if c := s[0]; c == '-' || c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
		return false
	}
	depth := 0
	var quote byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"':
			quote = c
		case c == '(' || c == '[':
			depth++
		case c == ')' || c == ']':
			depth--
		case depth == 0 && strings.IndexByte(" \t\n,>+~", c) >= 0:
			return false
		}
	}
	return depth == 0 && quote == 0
}

// genericFamilies are the CSS generic font families, written unquoted.
var genericFamilies = map[string]bool{
	"serif": true, "sans-serif": true, "monospace": true, "cursive": true, "fantasy": true,
	"system-ui": true, "ui-serif": true, "ui-sans-serif": true, "ui-monospace": true,
	"ui-rounded": true, "math": true, "emoji": true, "fangsong": true,
}

// systemFontKeywords are the vendor system-font names that browsers only
// recognise unquoted: Safari's -apple-system and Chrome's
// BlinkMacSystemFont, which predate system-ui. Quoted, they name no font.
var systemFontKeywords = map[string]bool{"-apple-system": true, "BlinkMacSystemFont": true}

// GenericFamily reports whether name is a CSS generic font family keyword.
func GenericFamily(name string) bool { return genericFamilies[name] }

// KeywordFamily reports whether name is written unquoted in a CSS
// font-family list: a generic family or a vendor system-font keyword.
func KeywordFamily(name string) bool { return genericFamilies[name] || systemFontKeywords[name] }

// QuotedGeneric is the fontFamily name for the font literally named
// generic, a keyword family (see KeywordFamily): the keyword in double quotes, which the CSS
// emitter writes as it is, so it stays distinct from the generic.
func QuotedGeneric(generic string) string { return `"` + generic + `"` }

// isQuotedGeneric reports whether name is QuotedGeneric of a generic.
func isQuotedGeneric(name string) bool {
	return len(name) > 2 && name[0] == '"' && name[len(name)-1] == '"' && KeywordFamily(name[1:len(name)-1])
}

// CSSValue is v as a CSS value: var(--target) for an alias, CSS relative
// colour syntax reading var(--source) for a derived colour, else the
// literal. A composite is its CSS shorthand (font, border) over its
// parts, each written so; a typography's letterSpacing has no place in
// font and is left out. It is "" when the value cannot be written (CSS reports that).
// The CSS emitter writes a derived colour resolved, never so; show and
// the other readers spell a token's own value with it.
func CSSValue(v *tokens.Value) string { return cssValue("", v) }

// cssValue is CSSValue with each var() reading the property under prefix.
func cssValue(prefix string, v *tokens.Value) string {
	if v.Calculate != nil {
		return "calc(" + strings.ReplaceAll(v.Calculate.Expression(), "value", "var("+cssVarName(prefix, v.Alias)+")") + ")"
	}

	if v.Derive != nil {
		return v.Derive.CSS("var(" + cssVarName(prefix, v.Alias) + ")")
	}
	if v.Alias != "" {
		return "var(" + cssVarName(prefix, v.Alias) + ")"
	}
	switch l := v.Lit.(type) {
	case color.OKLCH:
		return oklch(l)
	case tokens.Dim:
		return num(l.V) + l.Unit
	case tokens.Duration:
		return num(l.V) + l.Unit
	case float64:
		return num(l)
	case []string:
		names := make([]string, len(l))
		for i, n := range l {
			if KeywordFamily(n) || isQuotedGeneric(n) {
				names[i] = n
			} else {
				names[i] = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(n) + `"`
			}
		}
		return strings.Join(names, ", ")
	case [4]float64:
		return fmt.Sprintf("cubic-bezier(%s, %s, %s, %s)", num(l[0]), num(l[1]), num(l[2]), num(l[3]))
	case tokens.StrokeStyle:
		return string(l)
	case tokens.Composite:
		part := func(k string) string {
			if pv := l.Part(k); pv != nil {
				return cssValue(prefix, pv)
			}
			return ""
		}
		switch l.Type {
		case "typography":
			return part("fontWeight") + " " + part("fontSize") + "/" + part("lineHeight") + " " + part("fontFamily")
		case "border":
			return part("width") + " " + part("style") + " " + part("color")
		case "transition":
			return part("duration") + " " + part("timingFunction") + " " + part("delay")
		}
		return ""
	case []tokens.Shadow:
		layers := make([]string, len(l))
		for i, s := range l {
			part := func(key string) string {
				value := v.ShadowPart(i, key)
				if dim, ok := value.Lit.(tokens.Dim); ok && value.Alias == "" {
					return length(dim)
				}
				return cssValue(prefix, value)
			}
			parts := []string{part("offsetX"), part("offsetY"), part("blur"), part("spread"), part("color")}
			if s.Inset {
				parts = slices.Insert(parts, 0, "inset")
			}
			layers[i] = strings.Join(parts, " ")
		}
		return strings.Join(layers, ", ")
	}
	return ""
}

// OKLCH is c as the CSS emitter writes it: oklch(L% C H), with " / A"
// when alpha is not 1. show, values and the specimen sheets spell it so too.
func OKLCH(c color.OKLCH) string { return oklch(c) }

// oklch is OKLCH.
func oklch(c color.OKLCH) string {
	s := "oklch(" + num(c.L*100) + "% " + num(c.C) + " " + num(c.H)
	if a := num(c.Alpha); a != "1" {
		s += " / " + a
	}
	return s + ")"
}

// length is a shadow length: a bare 0 when zero, else value and unit.
func length(d tokens.Dim) string {
	if n := num(d.V); n != "0" {
		return n + d.Unit
	}
	return "0"
}

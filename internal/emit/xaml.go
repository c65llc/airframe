// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// XAML writes WinUI 3 ResourceDictionary files, one per fan-out value when
// the xaml out path contains {<fanOut>}. Colours, and each shadow layer's
// colour, are SolidColorBrush resources in ThemeDictionaries: Light and
// Dark from the appearance values light and dark (the same values with no
// appearance axis), then HighContrast mapping every brush to the WinUI
// system colour options.highContrast gives its token, or, with no
// highContrast, Default repeating the base appearance. Every other token
// is a typed resource (x:Double, KeySpline or FontFamily, or for a
// dimension whose xaml field asks, Thickness or CornerRadius): in each theme
// dictionary beside the brushes when it varies on appearance (Light and
// Dark at their values, HighContrast or Default at the base), else after
// them at the root, sorted by key. A token varying on a runtime axis other than appearance
// gets one resource per combination of those axes, its key suffixed with
// Pascal(value) per axis, plus the plain key at the base combination.
// Colours are sRGB #AARRGGBB, mapped into gamut by CSS Color 4 or, with
// gamut: clip-srgb, clipped.
func XAML(p *project.Project, pl config.Platform) (map[string][]byte, error) {
	out, _, _, err := buildXAML(p, pl)
	return out, err
}

// buildXAML is XAML, also returning the xamler and the resources it wrote,
// which ReferenceNames reads.
func buildXAML(p *project.Project, pl config.Platform) (map[string][]byte, *xamler, []xamlItem, error) {
	x := &xamler{p: p, np: PlanNative(p.Config, pl), template: p.Config.NamingFor("xaml"), gamut: color.CSSColor4}
	if v, ok := pl.Option("gamut"); ok && v == "clip-srgb" {
		x.gamut = color.Clip
	}
	if err := x.themes(); err != nil {
		return nil, nil, nil, err
	}
	if strings.Contains(header(p), "--") {
		return nil, nil, nil, fmt.Errorf("the header %q holds \"--\", which an XML comment cannot", header(p))
	}

	tmpl := outPath(p, pl, "xaml")
	fan := ""
	if x.np.FanOut != nil {
		fan = "{" + x.np.FanOut.Name + "}"
	}
	perFile := fan != "" && strings.Contains(tmpl, fan)
	rest := tmpl
	if perFile {
		rest = strings.ReplaceAll(rest, fan, "")
	}
	if strings.ContainsAny(rest, "{}") {
		return nil, nil, nil, fmt.Errorf("xaml out path %s has a placeholder that is not the fan-out axis", tmpl)
	}

	items, err := x.plan(perFile)
	if err != nil {
		return nil, nil, nil, err
	}
	if err := x.checkHighContrast(); err != nil {
		return nil, nil, nil, err
	}

	outputs := x.np.Outputs()
	if !perFile {
		outputs = outputs[:1]
	}
	out := map[string][]byte{}
	for _, o := range outputs {
		f := tmpl
		if perFile {
			f = strings.ReplaceAll(f, fan, o.FanValue)
		}
		b, err := x.file(items, o)
		if err != nil {
			return nil, nil, nil, err
		}
		out[f] = b
	}
	return out, x, items, nil
}

type xamler struct {
	p        *project.Project
	np       NativePlan
	template string
	gamut    color.Gamut
	light    string // the appearance value of the Light theme, "" for the base
	dark     string // the appearance value of the Dark theme, "" for the base
	// clamped are the tokens whose curve overshoots 0..1 on y, which a
	// KeySpline cannot, with the first such y: the KeySpline is written
	// clamped and Build warns.
	clamped map[string]float64
	// sprung are the tokens whose curve stands for a spring, which WinUI
	// has no easing for: the fallback curve is written and Build warns.
	sprung map[string]bool
}

// xamlTheme is one theme dictionary: its key and the appearance value it
// resolves colours at ("" for the base).
type xamlTheme struct{ key, appearance string }

// themes checks the appearance axis: WinUI's themes are Light and Dark,
// so its values must be light or dark. A theme the axis has no value for
// takes the base.
func (x *xamler) themes() error {
	a := x.np.Appearance
	if a == nil {
		return nil
	}
	for _, v := range a.Values {
		switch v {
		case "light":
			x.light = v
		case "dark":
			x.dark = v
		default:
			return fmt.Errorf("appearance value %q has no WinUI theme dictionary; XAML themes are Light and Dark", v)
		}
	}
	return nil
}

// themeList is the theme dictionaries in file order.
func (x *xamler) themeList() []xamlTheme {
	last := xamlTheme{key: "Default"}
	if len(x.np.Platform.HighContrast()) > 0 {
		last = xamlTheme{key: "HighContrast"}
	}
	return []xamlTheme{{"Light", x.light}, {"Dark", x.dark}, last}
}

// xamlItem is one resource: Part of token T in runtime context Ctx (the
// plain key's is empty, so every runtime axis takes its base). Layer is a
// shadow's layer (from 0), -1 otherwise; Part is "" for the token's value
// or a layer's brush, or OffsetX, OffsetY, Blur or Spread, or for a
// typography one of typographyParts, for a transition one of
// transitionParts.
type xamlItem struct {
	Key    string
	T      *tokens.Token
	Ctx    config.Context
	Layer  int
	Part   string
	Themed bool // a non-colour varying on appearance, in the theme dictionaries
}

func (it xamlItem) brush() bool {
	return it.T.Type == "color" || (it.T.Type == "shadow" && it.Part == "")
}

// inThemes reports whether it goes in the theme dictionaries.
func (it xamlItem) inThemes() bool { return it.brush() || it.Themed }

// xamlKeyRE is a key WinUI resolves from markup: XAML has no escape for
// any other.
var xamlKeyRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// xamlTypes are the token types XAML has a resource for.
var xamlTypes = []string{"color", "cubicBezier", "dimension", "duration", "fontFamily", "fontWeight", "number", "shadow", "strokeStyle", "transition", "typography"}

// typographyParts are a typography token's resources, named for the
// TextBlock properties they set.
var typographyParts = []string{"FontFamily", "FontSize", "FontWeight", "CharacterSpacing", "LineHeight"}

// transitionParts are a transition token's resources, named for the
// Storyboard and key-frame properties they set: a Duration and BeginTime
// as TimeSpan strings (WinUI's own animation resources are written so),
// and the curve as a KeySpline.
var transitionParts = []string{"Duration", "BeginTime", "KeySpline"}

// shadowParts are a shadow layer's geometry resources.
var shadowParts = []string{"OffsetX", "OffsetY", "Blur", "Spread"}

// key is t's XAML resource key: its names.xaml or the naming template's.
func (x *xamler) key(t *tokens.Token) (string, error) {
	k := NameFor(x.p.Config, t, "xaml")
	if !xamlKeyRE.MatchString(k) {
		if _, own := t.Names["xaml"]; own {
			return "", fmt.Errorf("token %q: its xaml name %q is not a XAML key", t.Name, k)
		}
		return "", fmt.Errorf("token %q: xaml naming template %q gives %q, which is not a XAML key", t.Name, x.template, k)
	}
	return k, nil
}

// plan lists every resource of the dictionaries, the same in each output.
// It checks what XAML cannot express: a token varying per fan-out value
// in a file shared by every value, an inset shadow layer, a shadow whose layer count changes between outputs,
// and two resources of one key.
func (x *xamler) plan(perFile bool) ([]xamlItem, error) {
	var items []xamlItem
	owner := map[string]string{} // key → token
	add := func(it xamlItem) error {
		if prev, dup := owner[it.Key]; dup {
			if prev == it.T.Name {
				return fmt.Errorf("token %q makes XAML key %s twice", prev, it.Key)
			}
			a, b := prev, it.T.Name
			if b < a {
				a, b = b, a
			}
			return fmt.Errorf("tokens %q and %q both make XAML key %s", a, b, it.Key)
		}
		owner[it.Key] = it.T.Name
		items = append(items, it)
		return nil
	}
	np := x.np
	for _, t := range emitted(x.p, x.np.Platform, "xaml") {
		if !slices.Contains(xamlTypes, t.Type) {
			return nil, fmt.Errorf("token %q: a %s token has no XAML resource", t.Name, t.Type)
		}
		key, err := x.key(t)
		if err != nil {
			return nil, err
		}
		varies := np.Varies(x.p.Tokens, t)
		on := func(a *config.Axis) bool { return a != nil && slices.Contains(varies, a.Name) }
		if !perFile && on(np.FanOut) {
			return nil, fmt.Errorf("token %q varies per %s; put {%[2]s} in the xaml out path", t.Name, np.FanOut.Name)
		}
		// The axes the token's non-colour part switches on: for a shadow,
		// those its geometry changes with.
		geomOn := func(a config.Axis) (bool, error) {
			switch {
			case !on(&a) || t.Type == "color":
				return false, nil
			case t.Type == "shadow":
				return shadowGeometryVaries(x.p, np, t, varies, a)
			}
			return true, nil
		}
		// themed: the non-colour part varies on appearance, so it goes in
		// every theme dictionary as the brushes do.
		themed := false
		if np.Appearance != nil {
			v, err := geomOn(*np.Appearance)
			if err != nil {
				return nil, err
			}
			themed = v
		}
		var colourAxes, geomAxes []config.Axis
		for _, a := range np.Runtime {
			if on(&a) {
				colourAxes = append(colourAxes, a)
			}
			if v, err := geomOn(a); err != nil {
				return nil, err
			} else if v {
				geomAxes = append(geomAxes, a)
			}
		}
		// ctxs are the plain key's context then one per combination.
		ctxs := func(axes []config.Axis) []config.Context {
			out := []config.Context{{}}
			if len(axes) > 0 {
				out = append(out, combos(axes)...)
			}
			return out
		}
		suffix := func(axes []config.Axis, ctx config.Context) string {
			s := ""
			for _, a := range axes {
				if v, ok := ctx[a.Name]; ok {
					s += Pascal(v)
				}
			}
			return s
		}
		switch t.Type {
		case "color":
			for _, c := range ctxs(colourAxes) {
				if err := add(xamlItem{Key: key + suffix(colourAxes, c), T: t, Ctx: c, Layer: -1}); err != nil {
					return nil, err
				}
			}
		case "shadow":
			for _, c := range ctxs(colourAxes) {
				n, err := x.layers(t, c)
				if err != nil {
					return nil, err
				}
				for i := range n {
					if err := add(xamlItem{Key: fmt.Sprintf("%sLayer%d%s", key, i+1, suffix(colourAxes, c)), T: t, Ctx: c, Layer: i}); err != nil {
						return nil, err
					}
				}
			}
			for _, c := range ctxs(geomAxes) {
				n, err := x.layers(t, c)
				if err != nil {
					return nil, err
				}
				for i := range n {
					for _, part := range shadowParts {
						it := xamlItem{Key: fmt.Sprintf("%sLayer%d%s%s", key, i+1, part, suffix(geomAxes, c)), T: t, Ctx: c, Layer: i, Part: part, Themed: themed}
						if err := add(it); err != nil {
							return nil, err
						}
					}
				}
			}
		case "typography", "transition":
			parts := typographyParts
			if t.Type == "transition" {
				parts = transitionParts
			}
			for _, c := range ctxs(geomAxes) {
				for _, part := range parts {
					it := xamlItem{Key: key + part + suffix(geomAxes, c), T: t, Ctx: c, Layer: -1, Part: part, Themed: themed}
					if err := add(it); err != nil {
						return nil, err
					}
				}
			}
		default:
			for _, c := range ctxs(geomAxes) {
				if err := add(xamlItem{Key: key + suffix(geomAxes, c), T: t, Ctx: c, Layer: -1, Themed: themed}); err != nil {
					return nil, err
				}
			}
		}
	}
	slices.SortFunc(items, func(a, b xamlItem) int { return strings.Compare(a.Key, b.Key) })
	return items, nil
}

// layers is shadow t's layer count in runtime context ctx, which must be
// the same in every output and appearance (every dictionary holds the
// same keys), with no inset layer.
func (x *xamler) layers(t *tokens.Token, ctx config.Context) (int, error) {
	n, atOut, atTheme := -1, Output{}, ""
	for _, o := range x.np.Outputs() {
		for _, th := range x.themeList() {
			full := x.full(ctx, o, th.appearance)
			v, err := x.np.Value(x.p.Tokens, t.Name, full)
			if err != nil {
				return 0, fmt.Errorf("token %q%s: %w", t.Name, inContext(full), err)
			}
			l, ok := v.Lit.([]tokens.Shadow)
			if !ok {
				return 0, fmt.Errorf("token %q%s: a shadow token resolves to %T", t.Name, inContext(full), v.Lit)
			}
			for i, layer := range l {
				if layer.Inset {
					return 0, fmt.Errorf("token %q: shadow layer %d is inset, and WinUI has no inset shadow", t.Name, i+1)
				}
			}
			switch {
			case n < 0:
				n, atOut, atTheme = len(l), o, th.key
			case len(l) != n && o != atOut:
				fan := x.np.FanOut.Name
				return 0, fmt.Errorf("token %q%s has %d shadow layers for %s %s and %d for %s %s; its layer count must be the same across %ss, as every %s's dictionary holds the same keys",
					t.Name, inContext(ctx), n, fan, atOut.FanValue, len(l), fan, o.FanValue, fan, fan)
			case len(l) != n:
				return 0, fmt.Errorf("token %q%s has %d shadow layers in the %s theme and %d in the %s theme; every theme dictionary holds the same keys",
					t.Name, inContext(ctx), n, atTheme, len(l), th.key)
			}
		}
	}
	return n, nil
}

// full is runtime context ctx in output o at appearance value av ("" for
// the base).
func (x *xamler) full(ctx config.Context, o Output, av string) config.Context {
	c := maps.Clone(ctx)
	if x.np.FanOut != nil {
		c[x.np.FanOut.Name] = o.FanValue
	}
	if av != "" {
		c[x.np.Appearance.Name] = av
	}
	return c
}

// checkHighContrast checks options.highContrast, when set, against the
// emitted colour and shadow tokens: it must map each of them and nothing
// else, or a high-contrast theme would miss keys at run time.
func (x *xamler) checkHighContrast() error {
	hc := x.np.Platform.HighContrast()
	if len(hc) == 0 {
		return nil
	}
	mapped := map[string]bool{}
	for _, m := range hc {
		t, ok := x.p.Tokens.Tokens[m[0]]
		if !ok || !isColorish(t) || !slices.Contains(emitted(x.p, x.np.Platform, "xaml"), t) {
			return fmt.Errorf("highContrast maps token %q, which is not a colour or shadow token emitted to xaml", m[0])
		}
		mapped[m[0]] = true
	}
	var missing []string
	for _, t := range emitted(x.p, x.np.Platform, "xaml") {
		if isColorish(t) && !mapped[t.Name] {
			missing = append(missing, fmt.Sprintf("%q", t.Name))
		}
	}
	if len(missing) > 0 {
		noun := "token"
		if len(missing) > 1 {
			noun = "tokens"
		}
		return fmt.Errorf("highContrast leaves out %s %s; map every colour and shadow token to a system colour, or remove highContrast for a Default theme",
			noun, strings.Join(missing, ", "))
	}
	return nil
}

// file is the dictionary of output o.
func (x *xamler) file(items []xamlItem, o Output) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(`<ResourceDictionary xmlns="http://schemas.microsoft.com/winfx/2006/xaml/presentation" xmlns:x="http://schemas.microsoft.com/winfx/2006/xaml">` + "\n")
	b.WriteString("    <!-- " + header(x.p) + " -->\n")
	var themed, others []xamlItem
	for _, it := range items {
		if it.inThemes() {
			themed = append(themed, it)
		} else {
			others = append(others, it)
		}
	}
	system := map[string]string{}
	for _, m := range x.np.Platform.HighContrast() {
		system[m[0]] = m[1]
	}
	if len(themed) > 0 {
		b.WriteString("    <ResourceDictionary.ThemeDictionaries>\n")
		for _, th := range x.themeList() {
			fmt.Fprintf(&b, "        <ResourceDictionary x:Key=\"%s\">\n", th.key)
			for _, it := range themed {
				if !it.brush() {
					el, err := x.resource(it, o, th.appearance)
					if err != nil {
						return nil, err
					}
					b.WriteString("            " + el + "\n")
					continue
				}
				var c string
				if th.key == "HighContrast" {
					c = "{ThemeResource " + system[it.T.Name] + "}"
				} else {
					oc, err := x.colour(it, o, th.appearance)
					if err != nil {
						return nil, err
					}
					c = xamlColor(oc, x.gamut)
				}
				fmt.Fprintf(&b, "            <SolidColorBrush x:Key=\"%s\" Color=\"%s\" />\n", it.Key, xmlEscape(c))
			}
			b.WriteString("        </ResourceDictionary>\n")
		}
		b.WriteString("    </ResourceDictionary.ThemeDictionaries>\n")
	}
	for _, it := range others {
		el, err := x.resource(it, o, "")
		if err != nil {
			return nil, err
		}
		b.WriteString("    " + el + "\n")
	}
	b.WriteString("</ResourceDictionary>\n")
	return b.Bytes(), nil
}

// xamlColor is c as a XAML Color: sRGB #AARRGGBB, mapped into gamut by g.
func xamlColor(c color.OKLCH, g color.Gamut) string {
	r, gr, b := c.ToSRGB(g)
	return fmt.Sprintf("#%02X%02X%02X%02X", byte8(c.Alpha), byte8(r), byte8(gr), byte8(b))
}

// colour resolves brush it in output o at appearance value av.
func (x *xamler) colour(it xamlItem, o Output, av string) (color.OKLCH, error) {
	full := x.full(it.Ctx, o, av)
	v, err := x.np.Value(x.p.Tokens, it.T.Name, full)
	if err != nil {
		return color.OKLCH{}, fmt.Errorf("token %q%s: %w", it.T.Name, inContext(full), err)
	}
	switch l := v.Lit.(type) {
	case color.OKLCH:
		if it.Layer < 0 {
			return l, nil
		}
	case []tokens.Shadow:
		if it.Layer >= 0 && it.Layer < len(l) {
			return l[it.Layer].Color, nil
		}
	}
	return color.OKLCH{}, fmt.Errorf("token %q%s: a %s token resolves to %T", it.T.Name, inContext(full), it.T.Type, v.Lit)
}

// resource is non-colour resource it in output o at appearance value av
// ("" for the base) as one XAML element.
func (x *xamler) resource(it xamlItem, o Output, av string) (string, error) {
	t := it.T
	full := x.full(it.Ctx, o, av)
	v, err := x.np.Value(x.p.Tokens, t.Name, full)
	if err != nil {
		return "", fmt.Errorf("token %q%s: %w", t.Name, inContext(full), err)
	}
	bad := func() (string, error) {
		return "", fmt.Errorf("token %q%s: a %s token resolves to %T", t.Name, inContext(full), t.Type, v.Lit)
	}
	double := func(s string) string {
		return fmt.Sprintf("<x:Double x:Key=\"%s\">%s</x:Double>", it.Key, s)
	}
	switch t.Type {
	case "dimension":
		d, ok := v.Lit.(tokens.Dim)
		if !ok {
			return bad()
		}
		s, err := xamlEpx(d)
		if err != nil {
			return "", fmt.Errorf("token %q: %w", t.Name, err)
		}
		// A token that asks for a Thickness or CornerRadius is that
		// instead of a double, uniform on every side or corner: the
		// properties that take one take no double. The choice is the
		// token's own, so an alias reads its target's value, not its type.
		if el, ok := xamlDimElements[t.XAML]; ok {
			// A negative Thickness is a valid pulled-in margin; a
			// negative corner is no shape at all.
			if t.XAML == tokens.XAMLCornerRadius && d.V < 0 {
				return "", fmt.Errorf("token %q%s: corner radius %s is negative, which a CornerRadius cannot be", t.Name, inContext(full), s)
			}
			return fmt.Sprintf("<%s x:Key=\"%s\">%s</%[1]s>", el, it.Key, s), nil
		}
		return double(s), nil
	case "number":
		f, ok := v.Lit.(float64)
		if !ok {
			return bad()
		}
		return double(num(f)), nil
	case "duration":
		d, ok := v.Lit.(tokens.Duration)
		if !ok {
			return bad()
		}
		switch d.Unit {
		case "ms":
			return double(num(d.V)), nil
		case "s":
			return double(num(d.V * 1000)), nil
		}
		return "", fmt.Errorf("token %q: duration unit %q has no XAML spelling", t.Name, d.Unit)
	case "cubicBezier":
		c, ok := v.Lit.([4]float64)
		if !ok {
			return bad()
		}
		x.noteSpring(t, full)
		return x.keySpline(it.Key, t, c), nil
	case "fontFamily":
		fam, ok := v.Lit.([]string)
		if !ok {
			return bad()
		}
		for _, f := range fam {
			if strings.Contains(f, ",") {
				return "", fmt.Errorf("token %q: font family %q holds a comma, which a XAML FontFamily reads as a fallback list", t.Name, f)
			}
		}
		return fmt.Sprintf("<FontFamily x:Key=\"%s\">%s</FontFamily>", it.Key, xmlEscape(strings.Join(fam, ", "))), nil
	case "fontWeight":
		w, ok := v.Lit.(float64)
		if !ok {
			return bad()
		}
		r := math.Floor(w + 0.5)
		if r < 1 || r > 999 {
			return "", fmt.Errorf("token %q%s: font weight %s is outside 1..999, the weights WinUI's FontWeight takes", t.Name, inContext(full), num(w))
		}
		return double(num(r)), nil
	case "shadow":
		l, ok := v.Lit.([]tokens.Shadow)
		if !ok || it.Layer < 0 || it.Layer >= len(l) {
			return bad()
		}
		layer := l[it.Layer]
		d := map[string]tokens.Dim{"OffsetX": layer.OffsetX, "OffsetY": layer.OffsetY, "Blur": layer.Blur, "Spread": layer.Spread}[it.Part]
		s, err := xamlEpx(d)
		if err != nil {
			return "", fmt.Errorf("token %q: %w", t.Name, err)
		}
		return double(s), nil
	case "strokeStyle":
		st, ok := v.Lit.(tokens.StrokeStyle)
		if !ok {
			return bad()
		}
		return fmt.Sprintf("<x:String x:Key=\"%s\">%s</x:String>", it.Key, st), nil
	case "typography":
		c, ok := v.Lit.(tokens.Composite)
		if !ok || c.Type != "typography" {
			return bad()
		}
		return x.typographyPart(it, t, c, full)
	case "transition":
		c, ok := v.Lit.(tokens.Composite)
		if !ok || c.Type != "transition" {
			return bad()
		}
		return x.transitionPart(it, t, c, full)
	}
	return "", fmt.Errorf("token %q: a %s token has no XAML resource", t.Name, t.Type)
}

// keySpline is curve c as a KeySpline resource of key. A KeySpline's
// control points lie in 0..1 on both axes; DTCG already bounds x, so only
// an overshooting y can fall outside. Such a y is clamped, and t is noted
// for Build's emit-type-unsupported warning.
func (x *xamler) keySpline(key string, t *tokens.Token, c [4]float64) string {
	for _, i := range []int{1, 3} {
		if y := c[i]; y < 0 || y > 1 {
			if x.clamped == nil {
				x.clamped = map[string]float64{}
			}
			if _, seen := x.clamped[t.Name]; !seen {
				x.clamped[t.Name] = y
			}
			c[i] = max(0, min(1, y))
		}
	}
	return fmt.Sprintf("<KeySpline x:Key=\"%s\" ControlPoint1=\"%s,%s\" ControlPoint2=\"%s,%s\" />",
		key, num(c[0]), num(c[1]), num(c[2]), num(c[3]))
}

// noteSpring notes t when its curve stands for a spring in context full.
func (x *xamler) noteSpring(t *tokens.Token, full config.Context) {
	if x.p.Tokens.SpringFor(t.Name, full) == nil {
		return
	}
	if x.sprung == nil {
		x.sprung = map[string]bool{}
	}
	x.sprung[t.Name] = true
}

// warnings reports each token platform pl writes whose curve was clamped
// into a KeySpline, or stands for a spring WinUI cannot run
// (emit-type-unsupported, warnings).
func (x *xamler) warnings(pl config.Platform) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, name := range slices.Sorted(maps.Keys(x.sprung)) {
		t := x.p.Tokens.Tokens[name]
		out = append(out, diag.Diagnostic{
			Rule: "emit-type-unsupported", Severity: diag.Warn, File: t.File, Path: strings.Join(t.Path, "."), Line: t.Line,
			Message: fmt.Sprintf("platform %s: xaml writes %s token %q's fallback curve: WinUI has no spring easing", pl.Name, t.Type, name),
			Docs:    diag.DocsURL("emit-type-unsupported"),
		})
	}
	for _, name := range slices.Sorted(maps.Keys(x.clamped)) {
		t := x.p.Tokens.Tokens[name]
		out = append(out, diag.Diagnostic{
			Rule: "emit-type-unsupported", Severity: diag.Warn, File: t.File, Path: strings.Join(t.Path, "."), Line: t.Line,
			Message: fmt.Sprintf("platform %s: xaml clamps %s token %q: its curve's y %s is outside the 0..1 a KeySpline takes, so it does not overshoot on Windows",
				pl.Name, t.Type, name, num(x.clamped[name])),
			Docs: diag.DocsURL("emit-type-unsupported"),
		})
	}
	return out
}

// transitionPart is resource it, one part of transition c: Duration and
// BeginTime (the delay) as TimeSpan strings, and the curve as a KeySpline.
func (x *xamler) transitionPart(it xamlItem, t *tokens.Token, c tokens.Composite, full config.Context) (string, error) {
	timeSpan := func(part string) (string, error) {
		d, ok := c.Part(part).Lit.(tokens.Duration)
		if !ok {
			return "", fmt.Errorf("token %q%s: %s resolves to %T", t.Name, inContext(full), part, c.Part(part).Lit)
		}
		s, err := xamlTimeSpan(d)
		if err != nil {
			return "", fmt.Errorf("token %q: %s: %w", t.Name, part, err)
		}
		return fmt.Sprintf("<x:String x:Key=\"%s\">%s</x:String>", it.Key, s), nil
	}
	switch it.Part {
	case "Duration":
		return timeSpan("duration")
	case "BeginTime":
		return timeSpan("delay")
	case "KeySpline":
		curve, ok := c.Part("timingFunction").Lit.([4]float64)
		if !ok {
			return "", fmt.Errorf("token %q%s: timingFunction resolves to %T", t.Name, inContext(full), c.Part("timingFunction").Lit)
		}
		x.noteSpring(t, full)
		return x.keySpline(it.Key, t, curve), nil
	}
	return "", fmt.Errorf("token %q: transition has no XAML part %q", t.Name, it.Part)
}

// xamlTimeSpan is a duration as a TimeSpan string, hh:mm:ss with the
// seconds' fraction: 250ms is 00:00:00.25. A negative delay keeps its sign.
func xamlTimeSpan(d tokens.Duration) (string, error) {
	sec := d.V
	switch d.Unit {
	case "ms":
		sec /= 1000
	case "s":
	default:
		return "", fmt.Errorf("duration unit %q has no XAML spelling", d.Unit)
	}
	sign := ""
	if sec < 0 {
		sign, sec = "-", -sec
	}
	h := math.Floor(sec / 3600)
	m := math.Floor((sec - h*3600) / 60)
	rest := num(sec - h*3600 - m*60)
	if whole, _, _ := strings.Cut(rest, "."); len(whole) < 2 {
		rest = "0" + rest
	}
	return fmt.Sprintf("%s%02d:%02d:%s", sign, int(h), int(m), rest), nil
}

// typographyPart is resource it, one part of typography c, as WinUI's
// TextBlock takes it: FontFamily a fallback list, FontSize and LineHeight
// (lineHeight × fontSize) doubles in effective pixels, FontWeight a double
// as a fontWeight token is, and CharacterSpacing letterSpacing in
// thousandths of an em (÷ fontSize), rounded.
func (x *xamler) typographyPart(it xamlItem, t *tokens.Token, c tokens.Composite, full config.Context) (string, error) {
	double := func(s string) string {
		return fmt.Sprintf("<x:Double x:Key=\"%s\">%s</x:Double>", it.Key, s)
	}
	size, ok := c.Part("fontSize").Lit.(tokens.Dim)
	if !ok {
		return "", fmt.Errorf("token %q%s: fontSize resolves to %T", t.Name, inContext(full), c.Part("fontSize").Lit)
	}
	px, err := xamlEpx(size)
	if err != nil {
		return "", fmt.Errorf("token %q: fontSize: %w", t.Name, err)
	}
	sizePx := size.V
	if size.Unit == "rem" {
		sizePx *= 16
	}
	switch it.Part {
	case "FontFamily":
		fam, _ := c.Part("fontFamily").Lit.([]string)
		for _, f := range fam {
			if strings.Contains(f, ",") {
				return "", fmt.Errorf("token %q: font family %q holds a comma, which a XAML FontFamily reads as a fallback list", t.Name, f)
			}
		}
		return fmt.Sprintf("<FontFamily x:Key=\"%s\">%s</FontFamily>", it.Key, xmlEscape(strings.Join(fam, ", "))), nil
	case "FontSize":
		return double(px), nil
	case "FontWeight":
		w, _ := c.Part("fontWeight").Lit.(float64)
		r := math.Floor(w + 0.5)
		if r < 1 || r > 999 {
			return "", fmt.Errorf("token %q%s: font weight %s is outside 1..999, the weights WinUI's FontWeight takes", t.Name, inContext(full), num(w))
		}
		return double(num(r)), nil
	case "CharacterSpacing":
		ls, ok := c.Part("letterSpacing").Lit.(tokens.Dim)
		if !ok {
			return "", fmt.Errorf("token %q%s: letterSpacing resolves to %T", t.Name, inContext(full), c.Part("letterSpacing").Lit)
		}
		if sizePx == 0 {
			return "", fmt.Errorf("token %q%s: fontSize is 0, so letterSpacing has no CharacterSpacing", t.Name, inContext(full))
		}
		lsPx := ls.V
		if ls.Unit == "rem" {
			lsPx *= 16
		}
		return fmt.Sprintf("<x:Int32 x:Key=\"%s\">%d</x:Int32>", it.Key, int(math.Round(lsPx/sizePx*1000))), nil
	case "LineHeight":
		lh, _ := c.Part("lineHeight").Lit.(float64)
		return double(num(lh * sizePx)), nil
	}
	return "", fmt.Errorf("token %q: typography has no XAML part %q", t.Name, it.Part)
}

// xamlDimElements are the elements a dimension token's xaml field names.
var xamlDimElements = map[string]string{tokens.XAMLThickness: "Thickness", tokens.XAMLCornerRadius: "CornerRadius"}

// xamlEpx is a dimension in effective pixels: px as is, rem × 16.
func xamlEpx(d tokens.Dim) (string, error) {
	switch d.Unit {
	case "px":
		return num(d.V), nil
	case "rem":
		return num(d.V * 16), nil
	}
	return "", fmt.Errorf("dimension unit %q has no XAML spelling", d.Unit)
}

// xmlEscape escapes s for XML text or a double-quoted attribute.
func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

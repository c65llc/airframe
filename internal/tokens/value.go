// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/ojson"
)

// fontWeights maps the DTCG font-weight keywords to their numeric weights.
var fontWeights = map[string]float64{
	"thin": 100, "hairline": 100,
	"extra-light": 200, "ultra-light": 200,
	"light":  300,
	"normal": 400, "regular": 400, "book": 400,
	"medium":    500,
	"semi-bold": 600, "demi-bold": 600,
	"bold":       700,
	"extra-bold": 800, "ultra-bold": 800,
	"black": 900, "heavy": 900,
	"extra-black": 950, "ultra-black": 950,
}

// unitOf is the unit of a dimension or duration literal, or "".
func unitOf(v *Value) string {
	if v == nil {
		return ""
	}
	switch l := v.Lit.(type) {
	case Dim:
		return l.Unit
	case Duration:
		return l.Unit
	}
	return ""
}

// shapeErr is a value that does not have the shape its $type needs.
type shapeErr struct {
	path, msg string
	line      int
}

func bad(n *ojson.Node, path, format string, a ...any) *shapeErr {
	return &shapeErr{path: path, line: n.Line, msg: fmt.Sprintf(format, a...)}
}

// parseValue reads n as a value of type typ: an alias "{group.token}" or a
// literal. unit, when set, lets a bare number stand for a dimension or
// duration in that unit (the density shorthand).
func parseValue(n *ojson.Node, typ, unit, path string) (*Value, *shapeErr) {
	if n.Kind == ojson.String {
		if m := aliasRE.FindStringSubmatch(n.Str); m != nil {
			segs := strings.Split(m[1], ".")
			if slices.Contains(segs, "") {
				return nil, bad(n, path, "alias %q has an empty path segment", n.Str)
			}
			return &Value{Alias: strings.Join(segs, "-"), Line: n.Line}, nil
		}
	}
	if n.Kind == ojson.Object && n.Fields["from"] != nil && slices.Contains([]string{"number", "dimension", "duration"}, typ) {
		calculation, err := parseCalculation(n, typ, path)
		if err != nil {
			return nil, err
		}
		alias := strings.TrimSuffix(strings.TrimPrefix(calculation.From, "{"), "}")
		return &Value{Alias: strings.ReplaceAll(alias, ".", "-"), Calculate: calculation, Line: n.Line}, nil
	}
	var lit any
	var err *shapeErr
	var hexes []HexNote
	var shadowRefs []ShadowRef
	switch typ {
	case "color":
		if _, rel := n.Fields["from"]; rel && n.Kind == ojson.Object {
			return parseRelative(n, path)
		}
		lit, err = parseColor(n, path, &hexes)
	case "dimension":
		if n.Kind == ojson.Number && unit != "" {
			lit = Dim{n.Num, unit}
			break
		}
		var d Duration
		d, err = parseUnit(n, path, "dimension", "px", "rem")
		lit = Dim(d)
	case "duration":
		if n.Kind == ojson.Number && unit != "" {
			lit = Duration{n.Num, unit}
			break
		}
		lit, err = parseUnit(n, path, "duration", "ms", "s")
	case "number":
		if n.Kind != ojson.Number {
			return nil, bad(n, path, "a number token needs a number")
		}
		lit = n.Num
	case "fontFamily":
		lit, err = parseFamily(n, path)
	case "fontWeight":
		lit, err = parseWeight(n, path)
	case "cubicBezier":
		lit, err = parseBezier(n, path)
	case "shadow":
		lit, err = parseShadow(n, path, &hexes, &shadowRefs)
	case "strokeStyle":
		lit, err = parseStrokeStyle(n, path)
	case "typography", "border", "transition":
		lit, err = parseComposite(n, typ, path, &hexes)
	}
	if err != nil {
		return nil, err
	}
	return &Value{Lit: lit, Hexes: hexes, ShadowRefs: shadowRefs, Line: n.Line}, nil
}

func number(n *ojson.Node) (float64, bool) {
	if n == nil || n.Kind != ojson.Number || math.IsNaN(n.Num) || math.IsInf(n.Num, 0) {
		return 0, false
	}
	return n.Num, true
}

// keys reports the first key of object n that is not in allowed.
func keys(n *ojson.Node, path string, allowed ...string) *shapeErr {
	for _, k := range n.Keys {
		if !slices.Contains(allowed, k) {
			return bad(n.Fields[k], path+"."+k, "unknown key %q", k)
		}
	}
	return nil
}

// ParseColor reads data, one DTCG colour $value literal (an oklch or srgb
// colour object), as the parser reads a colour token's value: the same
// keys, ranges and messages. An alias is not a literal, so it is refused,
// and nor is a relative colour (one with from).
func ParseColor(data []byte) (color.OKLCH, error) {
	n, err := ojson.Parse(data)
	if err != nil {
		return color.OKLCH{}, err
	}
	c, e := parseColor(n, "$value", nil)
	if e != nil {
		return color.OKLCH{}, fmt.Errorf("%s: %s", e.path, e.msg)
	}
	return c, nil
}

// parseColor reads n, a colour literal: {colorSpace: "oklch", components:
// [L, C, H]} or {colorSpace: "srgb", components: [R, G, B]} (DTCG, each
// 0 to 1), with an optional alpha and hex. An srgb colour may give hex
// alone. Whatever the space, the result is OKLCH, Airframe's one colour
// space: an srgb colour is converted here (see fromSRGB). A hex written
// beside components is appended to hexes, when it is not nil, for
// color-hex-mismatch to check.
func parseColor(n *ojson.Node, path string, hexes *[]HexNote) (color.OKLCH, *shapeErr) {
	if n.Kind != ojson.Object {
		if n.Kind == ojson.String {
			return color.OKLCH{}, bad(n, path, `a color must be an alias "{group.token}" or an oklch or srgb color object`)
		}
		return color.OKLCH{}, bad(n, path, "a color must be an oklch or srgb color object")
	}
	if f, rel := n.Fields["from"]; rel {
		return color.OKLCH{}, bad(f, path+".from", "a relative colour (from) is only allowed as a colour token's own value; give a literal oklch colour here")
	}
	if e := keys(n, path, "colorSpace", "components", "alpha", "hex"); e != nil {
		return color.OKLCH{}, e
	}
	const spaces = `colorSpace must be "oklch" or "srgb"`
	cs, ok := n.Fields["colorSpace"]
	if !ok {
		return color.OKLCH{}, bad(n, path, spaces)
	} else if cs.Kind != ojson.String || (cs.Str != "oklch" && cs.Str != "srgb") {
		return color.OKLCH{}, bad(cs, path+".colorSpace", spaces)
	}
	var hex *hexColor
	hn, hasHex := n.Fields["hex"]
	if hasHex {
		h, ok := parseHex(hn)
		if !ok {
			return color.OKLCH{}, bad(hn, path+".hex", `hex must be a CSS hex colour, "#rrggbb" or "#rrggbbaa" (or "#rgb", "#rgba")`)
		}
		hex = &h
	}
	alpha := 1.0
	a, hasAlpha := n.Fields["alpha"]
	if hasAlpha {
		v, ok := number(a)
		if !ok || v < 0 || v > 1 {
			return color.OKLCH{}, bad(a, path+".alpha", "alpha must be a number between 0 and 1")
		}
		alpha = v
	}
	if cs.Str == "srgb" {
		return parseSRGB(n, path, hex, hn, alpha, hasAlpha, hexes)
	}
	comps, ok := n.Fields["components"]
	if !ok || comps.Kind != ojson.Array || len(comps.Items) != 3 {
		at := n
		if ok {
			at = comps
		}
		return color.OKLCH{}, bad(at, path+".components", "components must be [L, C, H]")
	}
	var lch [3]float64
	for i, it := range comps.Items {
		if lch[i], ok = number(it); !ok {
			return color.OKLCH{}, bad(it, path+".components", "components must be [L, C, H] numbers")
		}
	}
	c := color.OKLCH{L: lch[0], C: lch[1], H: lch[2], Alpha: alpha}
	switch {
	case c.L < 0 || c.L > 1:
		return c, bad(comps.Items[0], path+".components", "lightness must be between 0 and 1")
	case c.C < 0:
		return c, bad(comps.Items[1], path+".components", "chroma must not be negative")
	case c.H < 0 || c.H > 360:
		return c, bad(comps.Items[2], path+".components", "hue must be between 0 and 360")
	}
	if hex != nil && hexes != nil {
		*hexes = append(*hexes, HexNote{Hex: hn.Str, Line: hn.Line, Path: path + ".hex", hex: *hex, color: c})
	}
	return c, nil
}

// parseUnit reads a {value, unit} object; the result is converted to Dim by
// the dimension caller.
func parseUnit(n *ojson.Node, path, what string, units ...string) (Duration, *shapeErr) {
	if n.Kind != ojson.Object {
		return Duration{}, bad(n, path, "a %s must be {value, unit}", what)
	}
	if e := keys(n, path, "value", "unit"); e != nil {
		return Duration{}, e
	}
	v, ok := number(n.Fields["value"])
	if !ok {
		return Duration{}, bad(n, path+".value", "a %s needs a numeric value", what)
	}
	u := n.Fields["unit"]
	if u == nil || u.Kind != ojson.String || !slices.Contains(units, u.Str) {
		at := n
		if u != nil {
			at = u
		}
		return Duration{}, bad(at, path+".unit", "%s unit must be %s", what, strings.Join(quoteAll(units), " or "))
	}
	return Duration{v, u.Str}, nil
}

func quoteAll(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = fmt.Sprintf("%q", s)
	}
	return out
}

func parseFamily(n *ojson.Node, path string) ([]string, *shapeErr) {
	switch n.Kind {
	case ojson.String:
		if n.Str == "" {
			return nil, bad(n, path, "fontFamily must not be empty")
		}
		return []string{n.Str}, nil
	case ojson.Array:
		if len(n.Items) == 0 {
			return nil, bad(n, path, "fontFamily must not be empty")
		}
		out := make([]string, 0, len(n.Items))
		for _, it := range n.Items {
			if it.Kind != ojson.String || it.Str == "" {
				return nil, bad(it, path, "fontFamily must be a name or a list of names")
			}
			out = append(out, it.Str)
		}
		return out, nil
	}
	return nil, bad(n, path, "fontFamily must be a name or a list of names")
}

func parseWeight(n *ojson.Node, path string) (float64, *shapeErr) {
	if n.Kind == ojson.String {
		if w, ok := fontWeights[n.Str]; ok {
			return w, nil
		}
		return 0, bad(n, path, "unknown fontWeight keyword %q", n.Str)
	}
	w, ok := number(n)
	if !ok || w < 1 || w > 1000 {
		return 0, bad(n, path, "fontWeight must be a number from 1 to 1000 or a weight keyword")
	}
	return w, nil
}

func parseBezier(n *ojson.Node, path string) ([4]float64, *shapeErr) {
	var out [4]float64
	if n.Kind != ojson.Array || len(n.Items) != 4 {
		return out, bad(n, path, "cubicBezier must be [x1, y1, x2, y2]")
	}
	for i, it := range n.Items {
		v, ok := number(it)
		if !ok {
			return out, bad(it, path, "cubicBezier must be [x1, y1, x2, y2] numbers")
		}
		if (i == 0 || i == 2) && (v < 0 || v > 1) {
			return out, bad(it, path, "cubicBezier x values must be between 0 and 1")
		}
		out[i] = v
	}
	return out, nil
}

func parseShadow(n *ojson.Node, path string, hexes *[]HexNote, refs *[]ShadowRef) ([]Shadow, *shapeErr) {
	layers := []*ojson.Node{n}
	if n.Kind == ojson.Array {
		if len(n.Items) == 0 {
			return nil, bad(n, path, "shadow must have at least one layer")
		}
		layers = n.Items
	}
	var out []Shadow
	for layerIndex, l := range layers {
		if l.Kind != ojson.Object {
			return nil, bad(l, path, "a shadow layer must be an object")
		}
		if e := keys(l, path, "color", "offsetX", "offsetY", "blur", "spread", "inset"); e != nil {
			return nil, e
		}
		var s Shadow
		for _, k := range []string{"color", "offsetX", "offsetY", "blur", "spread"} {
			f, ok := l.Fields[k]
			if !ok {
				return nil, bad(l, path, "a shadow layer needs %s", k)
			}
			if f.Kind == ojson.String && aliasRE.MatchString(f.Str) {
				typ := "dimension"
				if k == "color" {
					typ = "color"
				}
				value, err := parseValue(f, typ, "", fmt.Sprintf("%s[%d].%s", path, layerIndex, k))
				if err != nil {
					return nil, err
				}
				*refs = append(*refs, ShadowRef{Layer: layerIndex, Key: k, V: value})
				continue
			}
			var err *shapeErr
			switch k {
			case "color":
				s.Color, err = parseColor(f, path+"."+k, hexes)
			default:
				var d Duration
				d, err = parseUnit(f, path+"."+k, "dimension", "px", "rem")
				dim := Dim(d)
				switch k {
				case "offsetX":
					s.OffsetX = dim
				case "offsetY":
					s.OffsetY = dim
				case "blur":
					s.Blur = dim
				case "spread":
					s.Spread = dim
				}
			}
			if err != nil {
				return nil, err
			}
		}
		if in, ok := l.Fields["inset"]; ok {
			if in.Kind != ojson.Bool {
				return nil, bad(in, path+".inset", "inset must be true or false")
			}
			s.Inset = in.Bool
		}
		out = append(out, s)
	}
	return out, nil
}

// strokeStyles are the DTCG strokeStyle keywords.
var strokeStyles = []string{"solid", "dashed", "dotted", "double", "groove", "ridge", "outset", "inset"}

func parseStrokeStyle(n *ojson.Node, path string) (StrokeStyle, *shapeErr) {
	if n.Kind == ojson.Object {
		return "", bad(n, path, "a strokeStyle object (dashArray, lineCap) is not supported; give a keyword: %s", strings.Join(strokeStyles, ", "))
	}
	if n.Kind != ojson.String || !slices.Contains(strokeStyles, n.Str) {
		return "", bad(n, path, "strokeStyle must be one of %s", strings.Join(strokeStyles, ", "))
	}
	return StrokeStyle(n.Str), nil
}

// parseComposite reads n, a typography, border or transition literal: an object with
// every part of the type (CompositeParts), each an alias to a token of the
// part's type or a literal of it. A colour part may not be relative.
func parseComposite(n *ojson.Node, typ, path string, hexes *[]HexNote) (Composite, *shapeErr) {
	specs := compositeParts[typ]
	names := make([]string, len(specs))
	for i, sp := range specs {
		names[i] = sp.Key
	}
	if n.Kind != ojson.Object {
		return Composite{}, bad(n, path, "a %s must be an alias or an object with %s", typ, strings.Join(names, ", "))
	}
	if e := keys(n, path, names...); e != nil {
		return Composite{}, e
	}
	c := Composite{Type: typ, Parts: make([]Part, 0, len(specs))}
	for _, sp := range specs {
		f, ok := n.Fields[sp.Key]
		if !ok {
			return Composite{}, bad(n, path, "a %s needs %s", typ, sp.Key)
		}
		at := path + "." + sp.Key
		var v *Value
		var err *shapeErr
		if sp.Type == "color" && (f.Kind != ojson.String || !aliasRE.MatchString(f.Str)) {
			var hs []HexNote
			var col color.OKLCH
			if col, err = parseColor(f, at, &hs); err == nil {
				v = &Value{Lit: col, Hexes: hs, Line: f.Line}
			}
		} else {
			v, err = parseValue(f, sp.Type, "", at)
		}
		if err != nil {
			return Composite{}, err
		}
		if v.Calculate != nil {
			return Composite{}, bad(f, at, "composite parts must be literals or aliases; alias a calculated token instead")
		}
		if hexes != nil {
			*hexes = append(*hexes, v.Hexes...)
		}
		c.Parts = append(c.Parts, Part{Key: sp.Key, Type: sp.Type, V: v})
	}
	return c, nil
}

// litIs reports whether lit is a literal of $type typ.
func litIs(typ string, lit any) bool {
	switch lit.(type) {
	case color.OKLCH:
		return typ == "color"
	case Dim:
		return typ == "dimension"
	case Duration:
		return typ == "duration"
	case float64:
		return typ == "number" || typ == "fontWeight"
	case []string:
		return typ == "fontFamily"
	case [4]float64:
		return typ == "cubicBezier"
	case []Shadow:
		return typ == "shadow"
	case StrokeStyle:
		return typ == "strokeStyle"
	case Composite:
		return typ == lit.(Composite).Type
	}
	return false
}

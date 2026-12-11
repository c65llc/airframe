// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/ojson"
)

// HexNote is a colour literal's hex as written beside its components (or,
// for an srgb colour given by hex, beside its alpha): DTCG's fallback for
// tools that read no colour space. Nothing reads it but lint, which checks
// that it still says the colour the components do (color-hex-mismatch).
type HexNote struct {
	// Hex is the hex as written; Line is where; Path is its JSON path
	// from the token, such as c.$value.hex.
	Hex  string
	Line int
	Path string

	hex   hexColor
	color color.OKLCH // the colour the components give
	srgb  *[3]float64 // the sRGB components as written, for an srgb colour
}

// Mismatch is "" when n's hex says the colour its components give, each
// channel rounded to 8 bits, else what the hex should be. An srgb colour's
// components are compared as written; an oklch colour is compared as it
// is in sRGB, gamut-mapped by CSS Color 4, as every emitter writing sRGB
// maps it. Alpha is compared only when the hex has one (#rrggbbaa).
func (n HexNote) Mismatch() string {
	var rgb [3]float64
	if n.srgb != nil {
		rgb = *n.srgb
	} else {
		rgb[0], rgb[1], rgb[2] = n.color.ToSRGB(color.CSSColor4)
	}
	want := hexColor{alpha: n.hex.alpha}
	for i, v := range rgb {
		want.ch[i] = byte8(v)
	}
	want.ch[3] = byte8(n.color.Alpha)
	if !n.hex.alpha {
		want.ch[3] = n.hex.ch[3]
	}
	if want.ch == n.hex.ch {
		return ""
	}
	return want.String()
}

// byte8 is v, a channel from 0 to 1, as an 8-bit value.
func byte8(v float64) int { return int(math.Round(math.Min(1, math.Max(0, v)) * 255)) }

// hexColor is a CSS hex colour: four 8-bit channels, the last alpha, which
// alpha says was written.
type hexColor struct {
	ch    [4]int
	alpha bool
}

// String is h as #rrggbb, or #rrggbbaa when it was written with alpha.
func (h hexColor) String() string {
	s := fmt.Sprintf("#%02x%02x%02x", h.ch[0], h.ch[1], h.ch[2])
	if h.alpha {
		s += fmt.Sprintf("%02x", h.ch[3])
	}
	return s
}

// parseHex reads n as a CSS hex colour: #rgb, #rgba, #rrggbb or #rrggbbaa,
// in either case.
func parseHex(n *ojson.Node) (hexColor, bool) {
	if n.Kind != ojson.String {
		return hexColor{}, false
	}
	digits, ok := strings.CutPrefix(n.Str, "#")
	if !ok {
		return hexColor{}, false
	}
	switch len(digits) {
	case 3, 4:
		var long strings.Builder
		for _, d := range digits {
			long.WriteString(strings.Repeat(string(d), 2))
		}
		digits = long.String()
	case 6, 8:
	default:
		return hexColor{}, false
	}
	h := hexColor{ch: [4]int{0, 0, 0, 255}, alpha: len(digits) == 8}
	for i := 0; i < len(digits); i += 2 {
		v, err := strconv.ParseUint(digits[i:i+2], 16, 8)
		if err != nil {
			return hexColor{}, false
		}
		h.ch[i/2] = int(v)
	}
	return h, true
}

// parseSRGB reads the rest of an srgb colour object, whose hex (hn, read as
// hex) and alpha the caller has read: its components, [R, G, B] from 0 to
// 1, or, with none, its hex. The colour is converted to OKLCH by fromSRGB.
func parseSRGB(n *ojson.Node, path string, hex *hexColor, hn *ojson.Node, alpha float64, hasAlpha bool, hexes *[]HexNote) (color.OKLCH, *shapeErr) {
	comps, ok := n.Fields["components"]
	if !ok {
		if hex == nil {
			return color.OKLCH{}, bad(n, path+".components", "an srgb color needs components [R, G, B] or a hex")
		}
		if hex.alpha && !hasAlpha {
			alpha = float64(hex.ch[3]) / 255
		}
		rgb := [3]float64{float64(hex.ch[0]) / 255, float64(hex.ch[1]) / 255, float64(hex.ch[2]) / 255}
		c := fromSRGB(rgb, alpha)
		if hex.alpha && hasAlpha && hexes != nil {
			// The colour is the hex's, but its alpha is the alpha key's:
			// the two can still disagree.
			*hexes = append(*hexes, HexNote{Hex: hn.Str, Line: hn.Line, Path: path + ".hex", hex: *hex, color: c, srgb: &rgb})
		}
		return c, nil
	}
	const shape = "srgb components must be [R, G, B], each a number from 0 to 1"
	if comps.Kind != ojson.Array || len(comps.Items) != 3 {
		return color.OKLCH{}, bad(comps, path+".components", shape)
	}
	var rgb [3]float64
	for i, it := range comps.Items {
		v, ok := number(it)
		if !ok || v < 0 || v > 1 {
			return color.OKLCH{}, bad(it, path+".components", shape)
		}
		rgb[i] = v
	}
	c := fromSRGB(rgb, alpha)
	if hex != nil && hexes != nil {
		*hexes = append(*hexes, HexNote{Hex: hn.Str, Line: hn.Line, Path: path + ".hex", hex: *hex, color: c, srgb: &rgb})
	}
	return c, nil
}

// fromSRGB converts gamma-encoded sRGB channels to OKLCH as airframe import
// does: each channel rounded to 6 decimal places, finer than any output
// writes, and a chroma that rounds to 0 achromatic, with hue 0.
func fromSRGB(rgb [3]float64, alpha float64) color.OKLCH {
	c := color.FromSRGB(rgb[0], rgb[1], rgb[2], alpha)
	out := color.OKLCH{
		L:     math.Min(1, math.Max(0, round6(c.L))),
		C:     round6(c.C),
		H:     math.Mod(round6(c.H), 360),
		Alpha: round6(alpha),
	}
	if out.C == 0 {
		out.H = 0
	}
	return out
}

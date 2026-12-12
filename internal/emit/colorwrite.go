// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"fmt"
	"math"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
)

// ColorWrite is what one format of one platform writes for a colour, by
// the emitter's own conversion: Written is the value exactly as it lands in
// the output, Gamut the gamut option that maps it ("" for css, which writes
// oklch() and leaves the mapping to the browser). Clipped is true when the
// colour lies outside the space the format writes, by more than the
// precision it writes a channel to, so the emitter had to map it; DeltaE
// is then the OKLab colour difference (deltaEOK) between the colour and
// the value written, rounded to 4 places.
type ColorWrite struct {
	Platform string   `json:"platform"`
	Format   string   `json:"format"`
	Gamut    string   `json:"gamut"`
	Written  string   `json:"written"`
	Clipped  bool     `json:"clipped"`
	DeltaE   *float64 `json:"deltaE,omitempty"`
}

// ColorWrites is, for each platform of cfg in order and each of its
// formats that writes a colour's value (css, colorsets, kotlin, xaml,
// tokens-studio, figma; swift names the colorsets and json writes the DTCG object
// unchanged), what that format writes for c.
func ColorWrites(cfg *config.Config, c color.OKLCH) []ColorWrite {
	out := []ColorWrite{}
	for _, pl := range cfg.Platforms {
		for _, format := range pl.Emit {
			w, ok := colorWrite(pl, format, c)
			if ok {
				w.Platform, w.Format = pl.Name, format
				out = append(out, w)
			}
		}
	}
	return out
}

// colorWrite is ColorWrites for one format, read with the options the
// format's emitter reads.
func colorWrite(pl config.Platform, format string, c color.OKLCH) (ColorWrite, bool) {
	switch format {
	case "css":
		return ColorWrite{Written: oklch(c)}, true
	case "colorsets":
		g, name := color.CSSColor4, "css-color-4"
		if v, _ := pl.Option("gamut"); v == "clip-p3" {
			g, name = color.Clip, v
		}
		ch := colorsetChannels(c, g)
		w := ColorWrite{Gamut: name, Written: fmt.Sprintf("red %s green %s blue %s alpha %s", ch[0], ch[1], ch[2], ch[3])}
		r, gr, b := c.ToP3(g)
		return mapped(w, c, !color.InP3(c, HalfP3), color.FromP3(round4(r), round4(gr), round4(b), c.Alpha)), true
	case "kotlin":
		space, gamut := "srgb", "css-color-4"
		if v, ok := pl.Option("colorSpace"); ok {
			space = v
		}
		if v, ok := pl.Option("gamut"); ok {
			gamut = v
		}
		g := color.CSSColor4
		if gamut == "clip" {
			g = color.Clip
		}
		w := ColorWrite{Gamut: gamut, Written: kotlinColor(c, space, gamut)}
		if space == "display-p3" {
			r, gr, b := c.ToP3(g)
			return mapped(w, c, !color.InP3(c, HalfP3), color.FromP3(round4(r), round4(gr), round4(b), c.Alpha)), true
		}
		r, gr, b := c.ToSRGB(g)
		return mapped(w, c, !color.InSRGB(c, Half8), color.FromSRGB(eight(r), eight(gr), eight(b), c.Alpha)), true
	case "tokens-studio":
		w := ColorWrite{Gamut: "css-color-4", Written: tsColor(c)}
		r, gr, b := c.ToSRGB(color.CSSColor4)
		return mapped(w, c, !color.InSRGB(c, Half8), color.FromSRGB(eight(r), eight(gr), eight(b), c.Alpha)), true
	case "figma":
		// Figma keeps float channels, but its UI and the hex beside them
		// are 8-bit, so a colour counts as mapped past half an 8-bit step.
		r, gr, b := c.ToSRGB(color.CSSColor4)
		w := ColorWrite{Gamut: "css-color-4", Written: fmt.Sprintf("srgb %s %s %s alpha %s",
			figmaChannel(r), figmaChannel(gr), figmaChannel(b), figmaChannel(c.Alpha))}
		return mapped(w, c, !color.InSRGB(c, Half8), color.FromSRGB(r, gr, b, c.Alpha)), true
	case "xaml":
		g, name := color.CSSColor4, "css-color-4"
		if v, ok := pl.Option("gamut"); ok && v == "clip-srgb" {
			g, name = color.Clip, v
		}
		w := ColorWrite{Gamut: name, Written: xamlColor(c, g)}
		r, gr, b := c.ToSRGB(g)
		return mapped(w, c, !color.InSRGB(c, Half8), color.FromSRGB(eight(r), eight(gr), eight(b), c.Alpha)), true
	}
	return ColorWrite{}, false
}

// mapped is w marked clipped, with the difference between c and the
// colour written, when c had to be mapped.
func mapped(w ColorWrite, c color.OKLCH, clipped bool, written color.OKLCH) ColorWrite {
	if clipped {
		d := round4(color.DeltaE(c, written))
		w.Clipped, w.DeltaE = true, &d
	}
	return w
}

// The precision the colour formats write a channel to, as a tolerance: a
// colour this close to a space's gamut writes the same value whether it
// is mapped or not, so it is not clipped. Half8 is half an 8-bit step
// (#AARRGGBB, Color(0x…)); HalfP3 half the 4th decimal place.
const (
	Half8  = 0.5 / 255
	HalfP3 = 0.00005
)

// round4 is v rounded to 4 decimal places, as component and num write it.
func round4(v float64) float64 { return math.Round(v*1e4) / 1e4 }

// eight is v as the 8-bit channel byte8 writes, back on 0-1.
func eight(v float64) float64 { return float64(byte8(v)) / 255 }

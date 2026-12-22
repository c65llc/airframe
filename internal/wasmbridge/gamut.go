// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/cssvalue"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/tokens"
)

// gamutResult is gamut's answer for one colour: its canonical OKLCH
// spelling (emit.OKLCH), its nearest sRGB hex without alpha (what a system
// colour picker takes) and DTCG $value (emit.DTCGValue), whether it lies
// in sRGB and in Display P3 (to the precision the formats write each
// in: 8-bit, and 4 decimal places), and what each platform's colour formats write
// for it (emit.ColorWrites).
type gamutResult struct {
	OKLCH     string            `json:"oklch"`
	Hex       string            `json:"hex"`
	Value     any               `json:"value"`
	InSRGB    bool              `json:"inSRGB"`
	InP3      bool              `json:"inP3"`
	Platforms []emit.ColorWrite `json:"platforms"`
}

// parseAnyColor reads raw, the colour argument: a DTCG colour $value
// object, read as the token parser reads one, or a CSS colour string (hex,
// rgb(), hsl(), oklch() …), read as import reads one.
func parseAnyColor(raw json.RawMessage) (color.OKLCH, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		typ, v, _, err := cssvalue.Parse("color", s)
		if err != nil || typ != "color" || v == nil {
			return color.OKLCH{}, fmt.Errorf("color: %q is not a CSS colour", s)
		}
		c, ok := v.Lit.(color.OKLCH)
		if !ok {
			return color.OKLCH{}, fmt.Errorf("color: %q is not a CSS colour", s)
		}
		return c, nil
	}
	if len(raw) == 0 || raw[0] != '{' {
		return color.OKLCH{}, errors.New("color: give a DTCG colour object or a CSS colour string")
	}
	c, err := tokens.ParseColor(raw)
	if err != nil {
		return color.OKLCH{}, fmt.Errorf("color: %w", err)
	}
	return c, nil
}

// canonical is c rounded as the emitters write it, 4 decimal places, its
// hue kept in [0, 360]: the colour a token holding the result has, and so
// the one every platform's row is computed from.
func canonical(c color.OKLCH) color.OKLCH {
	r := func(v float64) float64 {
		v = math.Round(v*1e4) / 1e4
		if v == 0 {
			return 0
		}
		return v
	}
	c = color.OKLCH{L: r(c.L), C: r(c.C), H: r(c.H), Alpha: r(c.Alpha)}
	c.L = math.Min(1, math.Max(0, c.L))
	c.Alpha = math.Min(1, math.Max(0, c.Alpha))
	return c
}

// gamut is the gamut function: what the colour in arg becomes, as OKLCH
// and on every platform of the project in files.
func gamut(arg []byte) (any, error) {
	var a struct {
		Files Files           `json:"files"`
		Color json.RawMessage `json:"color"`
	}
	if err := decode(arg, &a); err != nil {
		return nil, err
	}
	m, err := a.Files.project()
	if err != nil {
		return nil, err
	}
	cfg, ds := config.Load([]byte(m[config.File]))
	if cfg == nil {
		msg := "the config does not load"
		if len(ds) > 0 {
			msg += ": " + ds[0].Message
		}
		return nil, errors.New(msg)
	}
	c, err := parseAnyColor(a.Color)
	if err != nil {
		return nil, err
	}
	c = canonical(c)
	r, g, b := c.ToSRGB(color.CSSColor4)
	return gamutResult{
		OKLCH:     emit.OKLCH(c),
		Hex:       color.RGB{R: r, G: g, B: b}.Hex(),
		Value:     emit.DTCGValue(c),
		InSRGB:    color.InSRGB(c, emit.Half8),
		InP3:      color.InP3(c, emit.HalfP3),
		Platforms: emit.ColorWrites(cfg, c),
	}, nil
}

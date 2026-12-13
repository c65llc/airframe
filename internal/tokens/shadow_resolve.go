// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"fmt"
	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"slices"
	"strings"
)

func (s *Set) resolveShadows(name string, v *Value, ctx config.Context) (*Value, error) {
	layers := v.Lit.([]Shadow)
	out := slices.Clone(layers)
	var key strings.Builder
	fmt.Fprintf(&key, "shadow:%p", v)
	for _, ref := range v.ShadowRefs {
		value, err := s.follow(ref.V.Alias, ctx)
		if err != nil {
			return nil, fmt.Errorf("token %q: shadow [%d].%s: %w", name, ref.Layer, ref.Key, err)
		}
		typ := "dimension"
		if ref.Key == "color" {
			typ = "color"
		}
		if !litIs(typ, value.Lit) {
			return nil, fmt.Errorf("token %q: shadow [%d].%s aliases %q, which resolves to no %s", name, ref.Layer, ref.Key, ref.V.Alias, typ)
		}
		fmt.Fprintf(&key, ",%p", value)
		switch ref.Key {
		case "color":
			out[ref.Layer].Color = value.Lit.(color.OKLCH)
		case "offsetX":
			out[ref.Layer].OffsetX = value.Lit.(Dim)
		case "offsetY":
			out[ref.Layer].OffsetY = value.Lit.(Dim)
		case "blur":
			out[ref.Layer].Blur = value.Lit.(Dim)
		case "spread":
			out[ref.Layer].Spread = value.Lit.(Dim)
		}
	}
	return s.memo.store(key.String(), &Value{Lit: out, Line: v.Line}), nil
}

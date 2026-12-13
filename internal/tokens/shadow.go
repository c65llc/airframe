// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import "sort"

// ShadowPart returns one source property of a shadow layer, retaining its
// alias when present. An invalid layer or key returns nil. Inset is metadata,
// not a token property. Callers serialize color/offsetX/offsetY/blur/spread.
func (v *Value) ShadowPart(layer int, key string) *Value {
	if v == nil {
		return nil
	}
	layers, ok := v.Lit.([]Shadow)
	if !ok || layer < 0 || layer >= len(layers) {
		return nil
	}
	ordinal := shadowPartOrder(key)
	if ordinal < 0 {
		return nil
	}
	index := sort.Search(len(v.ShadowRefs), func(i int) bool {
		ref := v.ShadowRefs[i]
		if ref.Layer != layer {
			return ref.Layer >= layer
		}
		return shadowPartOrder(ref.Key) >= ordinal
	})
	if index < len(v.ShadowRefs) && v.ShadowRefs[index].Layer == layer && v.ShadowRefs[index].Key == key {
		return v.ShadowRefs[index].V
	}
	shadow := layers[layer]
	var lit any
	switch key {
	case "color":
		lit = shadow.Color
	case "offsetX":
		lit = shadow.OffsetX
	case "offsetY":
		lit = shadow.OffsetY
	case "blur":
		lit = shadow.Blur
	case "spread":
		lit = shadow.Spread
	default:
		return nil
	}
	return &Value{Lit: lit}
}

func shadowPartOrder(key string) int {
	switch key {
	case "color":
		return 0
	case "offsetX":
		return 1
	case "offsetY":
		return 2
	case "blur":
		return 3
	case "spread":
		return 4
	default:
		return -1
	}
}

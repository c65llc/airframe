// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokendiff

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/c65llc/airframe/internal/config"
)

// TestResolveComposite: a typography shows its font shorthand with its
// letter spacing after it, so a spacing change is a change; a border
// shows its colour's hex.
func TestResolveComposite(t *testing.T) {
	p := load(t, map[string]string{"ds/c.tokens.json": `{
  "size": {"$type": "dimension", "$value": {"value": 1, "unit": "rem"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
  "body": {"$type": "typography", "$value": {"fontFamily": "Inter", "fontSize": "{size}", "fontWeight": 400, "letterSpacing": {"value": 0.5, "unit": "px"}, "lineHeight": 1.5}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
  "edge": {"$type": "border", "$value": {"color": {"colorSpace": "srgb", "hex": "#ff0000"}, "width": {"value": 1, "unit": "px"}, "style": "solid"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive", "emit": ["css"]}}}
}`})
	assert.Equal(t, Value{Value: `400 1rem/1.5 "Inter"; letter-spacing: 0.5px`}, Resolve(p.Tokens, "body", config.Context{}))
	edge := Resolve(p.Tokens, "edge", config.Context{})
	assert.Equal(t, "#ff0000", edge.Hex)
	assert.Contains(t, edge.Value, "1px solid oklch(")
}

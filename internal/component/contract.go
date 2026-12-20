// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package component

import (
	"fmt"
	"math"
	"slices"
)

// Property describes one runtime value, independent of design token contexts.
type Property struct {
	Type    string   `json:"type" yaml:"type"`
	Default any      `json:"default" yaml:"default"`
	Values  []string `json:"values,omitempty" yaml:"values,omitempty"`
	Minimum *float64 `json:"minimum,omitempty" yaml:"minimum,omitempty"`
}

// Contract defines typed values, named partial state presets, event payloads
// and token-backed transitions between states.
type Contract struct {
	Properties  map[string]Property       `json:"properties" yaml:"properties"`
	States      map[string]map[string]any `json:"states,omitempty" yaml:"states,omitempty"`
	Events      map[string][]string       `json:"events,omitempty" yaml:"events,omitempty"`
	Transitions map[string]string         `json:"transitions,omitempty" yaml:"transitions,omitempty"`
}

func (p Property) accepts(value any) bool {
	switch p.Type {
	case "string":
		_, ok := value.(string)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "enum":
		v, ok := value.(string)
		return ok && slices.Contains(p.Values, v)
	case "integer":
		var n float64
		switch v := value.(type) {
		case int:
			n = float64(v)
		case int64:
			n = float64(v)
		case float64:
			n = v
		default:
			return false
		}
		// Native Swift Int / Kotlin Long share this exact JSON integer range.
		return !math.IsNaN(n) && !math.IsInf(n, 0) && math.Trunc(n) == n && math.Abs(n) <= 9007199254740991 && (p.Minimum == nil || n >= *p.Minimum)
	}
	return false
}

// Validate rejects wrong defaults and references before authoring can save them.
func (c *Contract) Validate() error {
	for name, p := range c.Properties {
		if !p.accepts(p.Default) {
			return fmt.Errorf("property %s: default does not match %s; fix its type or default", name, p.Type)
		}
		if p.Type == "enum" && len(p.Values) == 0 {
			return fmt.Errorf("property %s: enum needs values", name)
		}
	}
	for state, assignments := range c.States {
		for name, value := range assignments {
			p, ok := c.Properties[name]
			if !ok || !p.accepts(value) {
				return fmt.Errorf("state %s: property %s is unknown or has the wrong type", state, name)
			}
		}
	}
	for event, payload := range c.Events {
		for _, name := range payload {
			if _, ok := c.Properties[name]; !ok {
				return fmt.Errorf("event %s: payload property %s is unknown", event, name)
			}
		}
	}
	return c.validateTransitions()
}

// ResolveContract applies defaults, a named preset, then supplied runtime values, without
// mutating any input. An empty state chooses defaults alone.
func ResolveContract(c *Contract, state string, values map[string]any) (map[string]any, error) {
	result := map[string]any{}
	for name, p := range c.Properties {
		result[name] = p.Default
	}
	if state != "" {
		preset, ok := c.States[state]
		if !ok {
			return nil, fmt.Errorf("unknown state %s; select a declared state", state)
		}
		for k, v := range preset {
			result[k] = v
		}
	}
	for k, v := range values {
		p, ok := c.Properties[k]
		if !ok || !p.accepts(v) {
			return nil, fmt.Errorf("invalid property %s; use its declared type", k)
		}
		result[k] = v
	}
	return result, nil
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package config

import (
	"fmt"
	"slices"
	"strings"
)

// ModeKey is a canonical mode selector such as "app:slides+appearance:dark":
// axis:value pairs sorted by axis name and joined with "+". The empty key
// selects nothing in particular.
type ModeKey string

// Context assigns one value to each axis.
type Context map[string]string

func (c *Config) axis(name string) (Axis, bool) {
	for _, a := range c.Axes {
		if a.Name == name {
			return a, true
		}
	}
	return Axis{}, false
}

// ParseModeKey parses s into canonical order, rejecting unknown axes,
// unknown values, deferred axes (no values loaded) and repeated axes.
func (c *Config) ParseModeKey(s string) (ModeKey, error) {
	if strings.TrimSpace(s) == "" {
		return "", nil
	}
	seen := map[string]string{}
	for _, part := range strings.Split(s, "+") {
		name, val, ok := strings.Cut(strings.TrimSpace(part), ":")
		name, val = strings.TrimSpace(name), strings.TrimSpace(val)
		if !ok || name == "" || val == "" {
			return "", fmt.Errorf("mode %q is not axis:value", part)
		}
		ax, ok := c.axis(name)
		if !ok {
			return "", fmt.Errorf("unknown axis %q", name)
		}
		if ax.Deferred() {
			return "", fmt.Errorf("axis %s has no values loaded", name)
		}
		if !slices.Contains(ax.Values, val) {
			return "", fmt.Errorf("unknown value %q for axis %s", val, name)
		}
		if prev, dup := seen[name]; dup {
			return "", fmt.Errorf("axis %s given twice (%s, %s)", name, prev, val)
		}
		seen[name] = val
	}
	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}
	slices.Sort(names)
	pairs := make([]string, len(names))
	for i, n := range names {
		pairs[i] = n + ":" + seen[n]
	}
	return ModeKey(strings.Join(pairs, "+")), nil
}

// CheckAxes returns an error naming the first of names that is not a
// configured axis or whose values are not loaded yet.
func (c *Config) CheckAxes(names []string) error {
	for _, n := range names {
		ax, ok := c.axis(n)
		if !ok {
			return fmt.Errorf("unknown axis %q", n)
		}
		if ax.Deferred() {
			return fmt.Errorf("axis %s has no values loaded", n)
		}
	}
	return nil
}

// Contexts returns the product of the values of the named axes, in config
// order with the first-named-in-config axis varying slowest. Every other
// axis sits at its base value, so the render with no attribute set is
// always among the contexts. Deferred axes and unknown names are left out,
// so callers must CheckAxes first or a typo shrinks the product silently.
func (c *Config) Contexts(axes []string) []Context {
	out := []Context{{}}
	for _, a := range c.Axes {
		if a.Deferred() || len(a.Values) == 0 {
			continue
		}
		vals := []string{a.baseValue()}
		if slices.Contains(axes, a.Name) {
			vals = a.Values
		}
		next := make([]Context, 0, len(out)*len(vals))
		for _, ctx := range out {
			for _, v := range vals {
				n := make(Context, len(ctx)+1)
				for k, x := range ctx {
					n[k] = x
				}
				n[a.Name] = v
				next = append(next, n)
			}
		}
		out = next
	}
	return out
}

// baseValue is a's base, or its first value for an Axis built by hand
// without one (Load never returns such an axis).
func (a Axis) baseValue() string {
	if a.Base != "" {
		return a.Base
	}
	return a.Values[0]
}

func (k ModeKey) pairs() []string {
	if k == "" {
		return nil
	}
	return strings.Split(string(k), "+")
}

// Matches reports whether every axis:value pair of k holds in ctx.
func (k ModeKey) Matches(ctx Context) bool {
	for _, p := range k.pairs() {
		name, val, _ := strings.Cut(p, ":")
		if ctx[name] != val {
			return false
		}
	}
	return true
}

// Context is the context k names: one value per axis it pairs.
func (k ModeKey) Context() Context {
	ctx := Context{}
	for _, p := range k.pairs() {
		name, val, _ := strings.Cut(p, ":")
		ctx[name] = val
	}
	return ctx
}

// Pairs is the number of axis:value pairs in k, its specificity.
func (k ModeKey) Pairs() int { return len(k.pairs()) }

// IsBase reports whether v is the axis's base value: the value $value is,
// rendered when no attribute is set. CSS axes restrict explicit base pairs;
// native-only axes may constrain them independently of the shared fallback.
func (a Axis) IsBase(v string) bool { return a.Base != "" && v == a.Base }

// BasePair is the first pair of k that names its axis's base value, if any.
func (c *Config) BasePair(k ModeKey) (axis, value string, ok bool) {
	for _, p := range k.pairs() {
		name, val, _ := strings.Cut(p, ":")
		if ax, found := c.axis(name); found && ax.IsBase(val) {
			return name, val, true
		}
	}
	return "", "", false
}

// AllowsBaseConstraint reports whether this native-only axis can distinguish an
// explicit base-valued context from an unconstrained shared value. CSS selector
// axes retain the base-pair restriction to avoid changing their cascade semantics.
func (a Axis) AllowsBaseConstraint() bool {
	return a.Web.Attr == "" && len(a.Web.Selectors) == 0 && len(a.Web.Also) == 0
}

// RestrictedBasePair returns the first base pair whose axis has CSS selectors.
func (c *Config) RestrictedBasePair(k ModeKey) (axis, value string, ok bool) {
	for _, a := range c.Axes {
		if value := k.Context()[a.Name]; a.IsBase(value) && !a.AllowsBaseConstraint() {
			return a.Name, value, true
		}
	}
	return "", "", false
}

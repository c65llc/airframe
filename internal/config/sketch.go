// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package config

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// SketchOptions describes the stable identity and mode projection of a
// Sketch library platform. AxesSpecified distinguishes an explicit base-only
// projection from the default appearance axis.
type SketchOptions struct {
	ProjectID     string
	Axes          []string
	AxesSpecified bool
	Primitives    bool
}

// SketchOptions validates the configured Sketch option group without
// assuming the inherited mode inventory has been loaded yet.
func (p Platform) SketchOptions() (SketchOptions, error) {
	var settings SketchOptions
	raw, ok := p.Options["sketch"].(map[string]any)
	if !ok {
		return settings, fmt.Errorf("set options.sketch.projectID to the project's stable library identity")
	}
	for _, key := range slices.Sorted(maps.Keys(raw)) {
		if !slices.Contains([]string{"projectID", "axes", "primitives"}, key) {
			return settings, fmt.Errorf("unknown options.sketch.%s; choose projectID, axes or primitives", key)
		}
	}
	id, ok := raw["projectID"].(string)
	if !ok || id == "" || len(id) > 1024 || !utf8.ValidString(id) || strings.TrimSpace(id) != id || strings.ContainsFunc(id, unicode.IsControl) {
		return settings, fmt.Errorf("options.sketch.projectID must be a non-empty stable identity without surrounding whitespace or control characters")
	}
	settings.ProjectID = id
	if value, exists := raw["primitives"]; exists {
		primitives, ok := value.(bool)
		if !ok {
			return settings, fmt.Errorf("options.sketch.primitives must be true or false")
		}
		settings.Primitives = primitives
	}
	if values, exists := raw["axes"]; exists {
		settings.AxesSpecified = true
		items, ok := values.([]any)
		if !ok {
			return settings, fmt.Errorf("options.sketch.axes must be a list of loaded axis names")
		}
		for _, item := range items {
			axis, ok := item.(string)
			if !ok || axis == "" || slices.Contains(settings.Axes, axis) {
				return settings, fmt.Errorf("options.sketch.axes must contain distinct axis names")
			}
			settings.Axes = append(settings.Axes, axis)
		}
	}
	return settings, nil
}

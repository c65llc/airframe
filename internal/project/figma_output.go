// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/ojson"
	"github.com/c65llc/airframe/internal/tokens"
)

// Native mode exports share canonical sources' extension. Restrict exclusion
// to configured output folders and their actual native marker; malformed or
// authored canonical documents must remain visible to diagnostics and collision
// checks. A folder alone cannot establish that a file is generated.
func isGeneratedFigmaMode(cfg *config.Config, file string, data []byte) bool {
	isOutput := false
	for _, platform := range cfg.Platforms {
		if slices.Contains(platform.Emit, "figma") && strings.HasPrefix(file, platform.FigmaOutputPath(cfg.Content)+"/") {
			isOutput = true
			break
		}
	}
	if !isOutput {
		return false
	}
	root, err := ojson.Parse(data)
	if err != nil || root.Kind != ojson.Object {
		return false
	}
	extensions := root.Fields["$extensions"]
	if extensions == nil || extensions.Kind != ojson.Object {
		return false
	}
	mode := extensions.Fields["com.figma.modeName"]
	return mode != nil && mode.Kind == ojson.String && !containsCanonicalFigmaFacts(root)
}

func containsCanonicalFigmaFacts(node *ojson.Node) bool {
	if node.Kind == ojson.Object {
		if _, exists := node.Fields[tokens.Namespace]; exists {
			return true
		}
		for _, child := range node.Fields {
			if containsCanonicalFigmaFacts(child) {
				return true
			}
		}
	}
	for _, child := range node.Items {
		if containsCanonicalFigmaFacts(child) {
			return true
		}
	}
	return false
}

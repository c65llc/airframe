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

// FigmaExportMarker is the native document extension identifying a CLI export.
// Its string value is "v1". It permits exports in arbitrary folders without
// treating authored Airframe facts as generated output.
const FigmaExportMarker = "com.c65llc.airframe.figmaExport"

// Native mode exports share canonical sources' extension. Restrict exclusion
// to configured or default export folders and their actual native marker; malformed or
// authored canonical documents must remain visible to diagnostics and collision
// checks. A folder alone cannot establish that a file is generated.
func isGeneratedFigmaMode(cfg *config.Config, file string, data []byte) bool {
	// The app and CLI can export here without adding a platform to the config.
	isOutput := strings.HasPrefix(file, (config.Platform{}).FigmaOutputPath(cfg.Content)+"/")
	for _, platform := range cfg.Platforms {
		if slices.Contains(platform.Emit, "figma") && strings.HasPrefix(file, platform.FigmaOutputPath(cfg.Content)+"/") {
			isOutput = true
			break
		}
	}
	root, err := ojson.Parse(data)
	if err != nil || root.Kind != ojson.Object {
		return false
	}
	extensions := root.Fields["$extensions"]
	if extensions == nil || extensions.Kind != ojson.Object {
		return false
	}
	marker := extensions.Fields[FigmaExportMarker]
	isOutput = isOutput || (marker != nil && marker.Kind == ojson.String && marker.Str == "v1")
	mode := extensions.Fields["com.figma.modeName"]
	return isOutput && mode != nil && mode.Kind == ojson.String && !containsCanonicalFigmaFacts(root)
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

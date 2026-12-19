// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"io/fs"
	"os"
	"path"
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
func isGeneratedFigmaMode(fsys fs.FS, cfg *config.Config, file string, data []byte, snapshot string) bool {
	root, err := ojson.Parse(data)
	if err != nil || root.Kind != ojson.Object {
		return false
	}
	extensions := root.Fields["$extensions"]
	if extensions == nil || extensions.Kind != ojson.Object {
		return false
	}
	mode := extensions.Fields["com.figma.modeName"]
	if mode == nil || mode.Kind != ojson.String || containsCanonicalFigmaFacts(root) {
		return false
	}
	marker := extensions.Fields[FigmaExportMarker]
	if marker != nil && marker.Kind == ojson.String && marker.Str == "v1" {
		return true
	}
	// A selected native snapshot is data for offline comparison, not an
	// authored token. The native-mode and canonical-facts checks above still
	// prevent a configured snapshot path from hiding actual source files.
	if cfg.Figma != nil && (file == cfg.Figma.Snapshot || strings.HasPrefix(file, cfg.Figma.Snapshot+"/")) {
		return true
	}
	if snapshot != "" && (file == snapshot || strings.HasPrefix(file, snapshot+"/")) {
		return true
	}
	folders := []string{(config.Platform{}).FigmaOutputPath(cfg.Content)}
	for _, platform := range cfg.Platforms {
		if slices.Contains(platform.Emit, "figma") {
			folders = append(folders, platform.FigmaOutputPath(cfg.Content))
		}
	}
	for _, folder := range folders {
		if strings.HasPrefix(file, folder+"/") {
			return true
		}
	}
	// An unmarked native mode reached through a directory alias still belongs
	// to its configured output root. Never let that alias change source digests.
	candidate, err := fs.Stat(fsys, path.Dir(path.Dir(file)))
	if err != nil {
		return false
	}
	for _, folder := range folders {
		output, err := fs.Stat(fsys, folder)
		if err == nil && os.SameFile(candidate, output) {
			return true
		}
	}
	return false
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

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package config

import "path"

// DefaultFigmaOutput is the native export folder relative to canonical content.
const DefaultFigmaOutput = "generated/figma"

// FigmaOutputPath returns this platform's native export folder from the project
// root, using its explicit figma output or content's default folder. Inputs are
// validated config paths; the result is slash-separated and clean. For example,
// Platform{}.FigmaOutputPath("ds") is "ds/generated/figma". It performs no I/O.
func (p Platform) FigmaOutputPath(content string) string {
	if output := p.Out["figma"]; output != "" {
		return path.Clean(output)
	}
	return path.Join(content, DefaultFigmaOutput)
}

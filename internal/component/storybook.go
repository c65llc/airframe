// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package component

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// StorybookMapping identifies the local component export and generated CSF
// file. Its path is relative to this repository, so it is not inherited from
// a base project whose implementation and outputs live elsewhere.
type StorybookMapping struct {
	Framework string `json:"framework" yaml:"framework"`
	Component string `json:"component" yaml:"component"`
	Stories   string `json:"stories" yaml:"stories"`
}

var storyExport = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)
var storyCustomElement = regexp.MustCompile(`^[a-z][a-z0-9._-]*-[a-z0-9._-]*$`)

func (mapping StorybookMapping) validate() (field, problem string) {
	if mapping.Framework == "web-components" {
		reserved := []string{"annotation-xml", "color-profile", "font-face", "font-face-src", "font-face-uri", "font-face-format", "font-face-name", "missing-glyph"}
		if !storyCustomElement.MatchString(mapping.Component) || slices.Contains(reserved, mapping.Component) {
			return "component", "Storybook web-components need a valid lowercase custom-element tag; specify the registered tag name"
		}
	} else if !storyExport.MatchString(mapping.Component) {
		return "component", "Storybook component must name a JavaScript export or default; specify the actual exported component"
	}
	if !fs.ValidPath(mapping.Stories) || strings.ContainsAny(mapping.Stories, `\:*?"<>|`) || strings.ContainsFunc(mapping.Stories, func(r rune) bool { return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' }) || !slices.ContainsFunc([]string{".stories.ts", ".stories.tsx", ".stories.js", ".stories.jsx", ".stories.mjs"}, func(suffix string) bool { return strings.HasSuffix(mapping.Stories, suffix) }) {
		return "stories", "Storybook stories must be a clean repository-relative CSF source path such as src/Button.stories.tsx; choose a valid path"
	}
	return "", ""
}

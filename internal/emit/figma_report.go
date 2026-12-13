// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"fmt"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// FigmaProjection describes one informational native representation change.
// Collection and Mode locate the native entry; they are empty for skipped
// retired tokens. Value, when present, is the actual emitted DTCG value,
// including references that remain references. Unsupported types are reported
// separately by BuildFigma's diagnostics, rather than duplicated here.
type FigmaProjection struct {
	Token      string `json:"token"`
	File       string `json:"file"`
	Collection string `json:"collection,omitempty"`
	Mode       string `json:"mode,omitempty"`
	Reason     string `json:"reason"`
	Message    string `json:"message"`
	Value      any    `json:"value,omitempty"`
}

// ReportFigma reports native changes for p and platform pl without writing or
// modifying either. It uses the file emitter's resolved plan and native entry
// values, respecting platform/token filters, options and retained aliases.
// Records follow token name and native mode order. A failed plan returns its
// original error and no partial records. Successful unchanged plans return an
// empty, non-nil slice. For example: report, err := ReportFigma(p, platform).
func ReportFigma(p *project.Project, pl config.Platform) ([]FigmaProjection, error) {
	builder, err := newFigmaBuilder(p, pl)
	if err != nil {
		return nil, err
	}
	report := []FigmaProjection{}
	for _, token := range selected(p, pl, "figma") {
		collectionName := builder.placed[token.Name]
		add := func(mode, reason, message string, value any) {
			report = append(report, FigmaProjection{Token: token.Name, File: token.File, Collection: collectionName, Mode: mode, Reason: reason, Message: message, Value: value})
		}
		if token.Retired {
			add("", "retired", "Retired token is omitted from native variables; use its replacement before exporting it again.", nil)
			continue
		}
		if _, unsupported := unsupported(pl, "figma", token.Type); unsupported {
			continue
		}
		collection := builder.collections[collectionName]
		if len(collection.axes) > 1 {
			add("", "multi-axis", fmt.Sprintf("Axes %s are represented by combined collection %s with %d modes; select its combined mode in Figma.", strings.Join(collection.axes, ", "), collectionName, len(collection.modes)), nil)
		}
		for index, context := range collection.ctxs {
			mode := collection.modes[index]
			entry, err := builder.entry(collectionName, token, context)
			if err != nil {
				return nil, err
			}
			value := entry.vals[slices.Index(entry.keys, "$value")]
			if token.Type == "fontWeight" {
				add(mode, "font-weight-type", "Figma's native import represents fontWeight as a number; the weight or retained reference is preserved.", value)
			}
			raw, _ := p.Tokens.ValueFor(token.Name, context)
			alias := builder.keptAlias(raw)
			_, replacesFamily := builder.fonts[token.Name]
			if replacesFamily || builder.placed[alias] == "" {
				alias = ""
			}
			if alias != "" && builder.placed[alias] == collectionName {
				continue
			}
			if raw.Derive != nil {
				add(mode, "computed-value", "The derived color is resolved to its native value; the color computation is not a Figma alias.", value)
			} else if raw.Alias != "" && alias == "" {
				add(mode, "alias-resolved", "The alias is replaced by its native value because its target is excluded or retired, or an explicit font option replaces the reference.", value)
			}
			resolved, err := p.Tokens.Resolve(token.Name, context)
			if err != nil {
				return nil, err
			}
			switch literal := resolved.Lit.(type) {
			case color.OKLCH:
				if color.InSRGB(literal, 1e-9) {
					add(mode, "color-space", "Color is represented as native sRGB channels and alpha rounded to four decimal places; a cross-collection alias, if present, remains in native alias metadata.", value)
				} else {
					add(mode, "color-gamut", "Out-of-sRGB color is gamut-mapped with CSS Color 4 and rounded to four decimal places; review the native color before using it.", value)
				}
			case tokens.Dim:
				if literal.Unit == "rem" {
					add(mode, "dimension-unit", fmt.Sprintf("rem is converted to px using remBase %g; native alias metadata, if present, is retained.", builder.remBase), value)
				}
			case tokens.Duration:
				if literal.Unit == "ms" {
					add(mode, "duration-unit", "Milliseconds are converted to seconds for native import; native alias metadata, if present, is retained.", value)
				}
			case []string:
				add(mode, "font-family", "The font list is represented by one native family, using the explicit font option or the first non-CSS-keyword family; review font availability in Figma.", value)
			}
		}
	}
	return report, nil
}

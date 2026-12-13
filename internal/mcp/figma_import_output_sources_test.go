// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"maps"
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlanFigmaImportProtectsUnchangedSourcePaths(t *testing.T) {
	for _, output := range []string{"DS/TOKENS/MAIN.TOKENS.JSON", "AIRFRAME.YAML"} {
		t.Run(output, func(t *testing.T) {
			files := formattedFigmaImportFiles(t)
			files["airframe.yaml"] = strings.ReplaceAll(files["airframe.yaml"], "generated.css", output)
			before := maps.Clone(files)
			native := project.MemFS{"Tokens/Value.json": `{"fresh":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`}
			plan, err := PlanFigmaImport(files, native, FigmaImportOptions{}, ".")
			require.Error(t, err, "generated output must not replace an unchanged canonical file on a case-insensitive host")
			assert.Nil(t, plan)
			assert.Equal(t, before, files)
		})
	}
}

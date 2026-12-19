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

func TestFigmaIdentityPreviewReservesLockOutputWithoutSelectedFile(t *testing.T) {
	for _, output := range []string{FigmaIdentityFile, "FIGMA.LOCK.JSON"} {
		t.Run(output, func(t *testing.T) {
			files := formattedFigmaImportFiles(t)
			files["airframe.yaml"] = strings.ReplaceAll(files["airframe.yaml"], "generated.css", output)
			files[FigmaIdentityFile] = `{"version":1,"files":{}}`
			before := maps.Clone(files)
			native := project.MemFS{"Tokens/Value.json": `{"fresh":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`}
			plan, err := PlanFigmaImport(files, native, FigmaImportOptions{}, ".")
			require.Error(t, err, "an unscoped import must not replace the project's identity file through generated outputs")
			assert.Nil(t, plan)
			assert.Equal(t, before, files)
		})
	}
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer_test

import (
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaValueDraftShouldPreserveCalculatedGuardsThroughBatchEdits(t *testing.T) {
	files, before := draftProject(t, `{"group":{"source":{"$type":"number","$value":2,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}},"x":{"$type":"number","$value":{"from":"{group.source}","expression":"value * 2"},"$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`)
	input := project.MemFS{"Appearance/light.json": `{"x":{"$type":"number","$value":9},"$extensions":{"com.figma.modeName":"light"}}`}
	platform := config.Platform{Name: "figma"}
	platform.Tokens.Exclude = []string{"group-source"}
	draft, err := importer.PlanFigmaValues(input, before, platform, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	require.Len(t, draft.Edits, 1)
	after := applyValueDraft(t, files, draft)
	dark, _ := after.Tokens.ValueFor("x", config.Context{"appearance": "dark"})
	require.NotNil(t, dark.Calculate, "unselected mode must retain the expression rather than a source alias")
	assert.Equal(t, "{group.source}", dark.Calculate.From)
	assert.Equal(t, before.Tokens.Tokens["x"].Default.Calculate.Expression(), dark.Calculate.Expression())
	for _, appearance := range []string{"light", "dark"} {
		for _, density := range []string{"standard", "touch"} {
			value, resolveErr := after.Tokens.Resolve("x", config.Context{"appearance": appearance, "density": density})
			require.NoError(t, resolveErr)
			expected := float64(4)
			if appearance == "light" {
				expected = 9
			}
			assert.Equal(t, expected, value.Lit)
		}
	}
	proof, err := importer.CheckFigmaValues(before, after, platform, draft)
	require.NoError(t, err)
	require.NotNil(t, proof)
	assert.Equal(t, len(before.Tokens.Tokens), proof.Tokens)
}

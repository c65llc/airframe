// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer_test

import (
	"encoding/json"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaMetadataProofProtectsSelectedAndUnselectedFacts(t *testing.T) {
	for _, field := range []string{"valid", "description", "tier", "scopes", "unselected", "owner", "extra", "missing"} {
		t.Run(field, func(t *testing.T) {
			files, before := draftProject(t, `{"x":{"$type":"number","$value":1,"$description":"Old","$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"other":{"$type":"number","$value":2,"$description":"Keep","$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`)
			platform := config.Platform{Name: "figma", Options: map[string]any{"publishPrimitives": true}}
			input := project.MemFS{"Tokens/Value.json": `{"x":{"$type":"number","$value":1,"$description":"New","$extensions":{"com.figma.scopes":["GAP"]}},"$extensions":{"com.figma.modeName":"Value"}}`}
			values, err := importer.PlanFigmaValues(input, before, platform, importer.FigmaValueOptions{}, ".")
			require.NoError(t, err)
			metadata, err := importer.PlanFigmaMetadata(before, before, platform, values)
			require.NoError(t, err)
			after := applyValueDraft(t, files, &importer.FigmaValueDraft{Edits: metadata.Edits})
			switch field {
			case "description":
				after.Tokens.Tokens["x"].Description = "Wrong"
			case "tier":
				after.Tokens.Tokens["x"].Tier = "semantic"
			case "scopes":
				after.Tokens.Tokens["x"].FigmaScopes = nil
			case "unselected":
				after.Tokens.Tokens["other"].Description = "Wrong"
			case "owner":
				after.Tokens.Tokens["other"].Component = "unexpected"
			case "extra":
				after.Tokens.Tokens["surprise"] = after.Tokens.Tokens["other"]
			case "missing":
				delete(after.Tokens.Tokens, "other")
			}
			err = importer.CheckFigmaMetadata(after, metadata)
			if field == "valid" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
func TestFigmaMetadataProofDoesNotTrustMutablePublicRequests(t *testing.T) {
	files, before := draftProject(t, `{}`)
	platform := config.Platform{Name: "figma", Options: map[string]any{"publishPrimitives": true}}
	input := project.MemFS{"Tokens/Value.json": `{"x":{"$type":"number","$value":1,"$description":"New","$extensions":{"com.figma.scopes":["ALL_SCOPES"]}},"$extensions":{"com.figma.modeName":"Value"}}`}
	values, err := importer.PlanFigmaValues(input, before, platform, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	proposed := applyValueDraft(t, files, values)
	metadata, err := importer.PlanFigmaMetadata(before, proposed, platform, values)
	require.NoError(t, err)
	after := applyValueDraft(t, files, &importer.FigmaValueDraft{Edits: metadata.Edits})
	require.NoError(t, importer.CheckFigmaMetadata(after, metadata))
	after.Tokens.Tokens["x"].FigmaScopes = nil
	require.Error(t, importer.CheckFigmaMetadata(after, metadata))
	metadata.Edits[0].Set["$description"] = json.RawMessage(`"Wrong"`)
	after = applyValueDraft(t, files, &importer.FigmaValueDraft{Edits: metadata.Edits})
	require.Error(t, importer.CheckFigmaMetadata(after, metadata))
	assert.Equal(t, "", proposed.Tokens.Tokens["x"].Description)
}
func TestFigmaMetadataProofRequiresCorrectStages(t *testing.T) {
	_, before := draftProject(t, `{"x":{"$type":"number","$value":1,"$description":"Old","$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`)
	input := project.MemFS{"Tokens/Value.json": `{"x":{"$type":"number","$value":1},"$extensions":{"com.figma.modeName":"Value"}}`}
	values, err := importer.PlanFigmaValues(input, before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	copy := *before
	copySet := *before.Tokens
	copyToken := *before.Tokens.Tokens["x"]
	copyToken.Description = "Accidental value-stage change"
	copySet.Tokens = map[string]*tokens.Token{"x": &copyToken}
	copy.Tokens = &copySet
	metadata, err := importer.PlanFigmaMetadata(before, &copy, config.Platform{Name: "figma"}, values)
	require.Error(t, err)
	assert.Nil(t, metadata)
	require.Error(t, importer.CheckFigmaMetadata(nil, nil))
	require.Error(t, importer.CheckFigmaMetadata(before, &importer.FigmaMetadataDraft{}))
}

func TestFigmaMetadataProofPreservesExplicitEmptyScopes(t *testing.T) {
	files, before := draftProject(t, `{"x":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"},"com.figma.scopes":[]}}}`)
	input := project.MemFS{"Tokens/Value.json": `{"x":{"$type":"number","$value":1,"$extensions":{"com.figma.scopes":[]}},"$extensions":{"com.figma.modeName":"Value"}}`}
	platform := config.Platform{Name: "figma"}
	values, err := importer.PlanFigmaValues(input, before, platform, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	metadata, err := importer.PlanFigmaMetadata(before, before, platform, values)
	require.NoError(t, err)
	after := applyValueDraft(t, files, &importer.FigmaValueDraft{Edits: metadata.Edits})
	require.NoError(t, importer.CheckFigmaMetadata(after, metadata))
	after.Tokens.Tokens["x"].FigmaScopes = nil
	require.Error(t, importer.CheckFigmaMetadata(after, metadata))
}

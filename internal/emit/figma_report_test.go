// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"encoding/json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"path"
	"strings"
	"testing"
)

func TestFigmaReportCoversNativeTypeAndCollectionProjections(t *testing.T) {
	p := loadFS(t, figmaFixture("figma: {emit: [figma], out: fg/}"))
	report, err := ReportFigma(p, p.Config.Platforms[0])
	require.NoError(t, err)
	byToken := map[string][]string{}
	for _, entry := range report {
		require.NotEmpty(t, entry.Token)
		require.NotEmpty(t, entry.File)
		require.NotEmpty(t, entry.Message)
		byToken[entry.Token] = append(byToken[entry.Token], entry.Reason)
	}
	assert.Contains(t, byToken["space-base"], "dimension-unit")
	assert.Contains(t, byToken["duration-fast"], "duration-unit")
	assert.Contains(t, byToken["family-ui"], "font-family")
	assert.Contains(t, byToken["weight-bold"], "font-weight-type")
	assert.Contains(t, byToken["gray-50"], "color-space")
	assert.Contains(t, byToken["blue-old"], "retired")
	assert.Contains(t, byToken["gap"], "multi-axis")
	assert.Contains(t, byToken["accent-soft"], "computed-value")
	assert.Contains(t, byToken["legacy"], "alias-resolved")
	assert.NotContains(t, byToken["focus-ring"], "alias-resolved")
	assert.Empty(t, byToken["ratio"], "an unchanged number requires no projection")
	again, err := ReportFigma(p, p.Config.Platforms[0])
	require.NoError(t, err)
	assert.Equal(t, report, again)
}

func TestFigmaReportValuesMatchNativeFiles(t *testing.T) {
	for _, platform := range []string{
		"figma: {emit: [figma], out: fg/}",
		"figma: {emit: [figma], out: fg/, tokens: {exclude: [space-base]}, options: {fonts: {font-body: Roboto}}}",
	} {
		p := loadFS(t, figmaFixture(platform))
		report, err := ReportFigma(p, p.Config.Platforms[0])
		require.NoError(t, err)
		files, err := Figma(p, p.Config.Platforms[0])
		require.NoError(t, err)
		for _, entry := range report {
			if entry.Value == nil {
				continue
			}
			document := figmaJSON(t, files, path.Join("fg", entry.Collection, entry.Mode+".tokens.json"))
			actual := figmaVar(t, document, strings.Join(p.Tokens.Tokens[entry.Token].Path, "."))["$value"]
			encoded, err := json.Marshal(entry.Value)
			require.NoError(t, err)
			var reported any
			require.NoError(t, json.Unmarshal(encoded, &reported))
			assert.Equal(t, actual, reported, "%s %s %s", entry.Token, entry.Mode, entry.Reason)
		}
		if strings.Contains(platform, "Roboto") {
			var override, flattened bool
			for _, entry := range report {
				assert.NotEqual(t, "space-base", entry.Token, "excluded tokens are not selected")
				override = override || (entry.Token == "font-body" && entry.Reason == "font-family" && entry.Value == "Roboto")
				flattened = flattened || (entry.Token == "pad" && entry.Reason == "alias-resolved")
			}
			assert.True(t, override)
			assert.True(t, flattened)
		}
	}
}

func TestFigmaReportDistinguishesGamutMappingAndRejectsInvalidPlans(t *testing.T) {
	files := figmaFixture("figma: {emit: [figma], out: fg/}")
	files["ds/tokens/vivid.tokens.json"] = `{"vivid":{"$type":"color","$value":{"colorSpace":"oklch","components":[0.7,0.4,30]},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`
	p := loadFS(t, files)
	report, err := ReportFigma(p, p.Config.Platforms[0])
	require.NoError(t, err)
	found := false
	for _, entry := range report {
		if entry.Token == "vivid" {
			assert.Equal(t, "color-gamut", entry.Reason)
			assert.Contains(t, entry.Message, "CSS Color 4")
			found = true
		}
	}
	assert.True(t, found)
	p.Config.Platforms[0].Options = map[string]any{"modeLimit": "1"}
	report, err = ReportFigma(p, p.Config.Platforms[0])
	require.Error(t, err)
	assert.Nil(t, report, "invalid plans do not produce a partial report")
}

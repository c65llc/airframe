// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"slices"
	"testing"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadPreservesFilesThatCannotBeIdentifiedAsGeneratedFigmaModes(t *testing.T) {
	native := `{"y":{"$type":"number","$value":1},"$extensions":{"com.figma.modeName":"Value"}}`
	for _, test := range []struct {
		name, file, data, emit string
		ignored                bool
	}{
		{"native mode", "ds/native/Value.tokens.json", native, "figma", true},
		{"default export without configured platform", "ds/generated/figma/Value.tokens.json", native, "css", true},
		{"default prefix lookalike", "ds/generated/figma-other/Value.tokens.json", native, "css", false},
		{"authored token in default folder", "ds/generated/figma/Value.tokens.json", `{"y":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"$extensions":{"com.figma.modeName":"Value"}}`, "css", false},
		{"marked custom export", "ds/review/Value.tokens.json", `{"y":{"$type":"number","$value":1},"$extensions":{"com.figma.modeName":"Value","com.c65llc.airframe.figmaExport":"v1"}}`, "css", true},
		{"unknown export marker", "ds/review/Value.tokens.json", `{"y":{"$type":"number","$value":1},"$extensions":{"com.figma.modeName":"Value","com.c65llc.airframe.figmaExport":"unknown"}}`, "css", false},
		{"marker without native mode", "ds/review/Value.tokens.json", `{"y":{"$type":"number","$value":1},"$extensions":{"com.c65llc.airframe.figmaExport":"v1"}}`, "css", false},
		{"marked authored source", "ds/review/Value.tokens.json", `{"y":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"$extensions":{"com.figma.modeName":"Value","com.c65llc.airframe.figmaExport":"v1"}}`, "css", false},
		{"unconfigured output", "ds/native/Value.tokens.json", native, "css", false},
		{"prefix lookalike", "ds/native-other/Value.tokens.json", native, "figma", false},
		{"malformed JSON", "ds/native/Value.tokens.json", "{", "figma", false},
		{"array root", "ds/native/Value.tokens.json", "[]", "figma", false},
		{"no extensions", "ds/native/Value.tokens.json", `{"y":{"$type":"number","$value":1}}`, "figma", false},
		{"non-object extensions", "ds/native/Value.tokens.json", `{"$extensions":[]}`, "figma", false},
		{"missing mode", "ds/native/Value.tokens.json", `{"$extensions":{}}`, "figma", false},
		{"non-string mode", "ds/native/Value.tokens.json", `{"$extensions":{"com.figma.modeName":1}}`, "figma", false},
		{"canonical token", "ds/native/Value.tokens.json", `{"y":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"$extensions":{"com.figma.modeName":"Value"}}`, "figma", false},
		{"canonical root", "ds/native/Value.tokens.json", `{"$extensions":{"com.figma.modeName":"Value","com.c65llc.airframe":{}}}`, "figma", false},
		{"canonical fact in array", "ds/native/Value.tokens.json", `{"custom":[{"com.c65llc.airframe":{}}],"$extensions":{"com.figma.modeName":"Value"}}`, "figma", false},
		{"ordinary array", "ds/native/Value.tokens.json", `{"custom":[1],"$extensions":{"com.figma.modeName":"Value"}}`, "figma", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			output := "ds/native/"
			if test.emit == "css" {
				output = "generated.css"
			}
			files := MemFS{"airframe.yaml": "version: 1\ncontent: ds\nplatforms:\n  design: {emit: [" + test.emit + "], out: " + output + "}\n", "ds/tokens/main.tokens.json": `{"x":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`, test.file: test.data}
			p, _, err := Load(files)
			require.NoError(t, err)
			require.NotNil(t, p)
			assert.Equal(t, !test.ignored, slices.Contains(p.TokenFiles, test.file))
			_, isSource := p.Sources[test.file]
			assert.Equal(t, !test.ignored, isSource)
		})
	}
}

func TestLoadRequiresCanonicalTokensAfterIgnoringGeneratedFigmaModes(t *testing.T) {
	p, findings, err := Load(MemFS{"airframe.yaml": "version: 1\ncontent: ds\nplatforms:\n  design: {emit: [figma]}\n", "ds/generated/figma/Primitives/Value.tokens.json": `{"x":{"$type":"number","$value":1},"$extensions":{"com.figma.modeName":"Value"}}`})
	require.NoError(t, err)
	assert.Nil(t, p)
	assert.True(t, slices.ContainsFunc(findings, func(d diag.Diagnostic) bool { return d.Rule == "no-tokens" }))
}

func TestLoadBaseIgnoresGeneratedFigmaModesAndTheirDigest(t *testing.T) {
	base := MemFS{"airframe.yaml": "version: 1\nplatforms:\n  design: {emit: [figma]}\n", "design-system/tokens/main.tokens.json": `{"x":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`}
	app := MemFS{"airframe.yaml": "version: 1\n" + extendsCfg, "design-system/tokens/app.tokens.json": `{"action":{"$type":"number","$value":"{x}","$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`}
	before, ds, err := LoadWith(app, memSource{fsys: base}, "")
	require.NoError(t, err)
	require.Empty(t, ds)
	generated := "design-system/generated/figma/Primitives/Value.tokens.json"
	base[generated] = `{"foreign":{"$type":"number","$value":4},"$extensions":{"com.figma.modeName":"Value"}}`
	after, ds, err := LoadWith(app, memSource{fsys: base}, "")
	require.NoError(t, err)
	require.Empty(t, ds)
	assert.Equal(t, before.TokenFiles, after.TokenFiles)
	assert.Equal(t, before.Base.Digest, after.Base.Digest)
	assert.NotContains(t, after.Sources, BasePrefix+"reef-ui/"+generated)
}

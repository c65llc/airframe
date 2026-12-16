// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type cssImportResult struct {
	Files       map[string]string `json:"files"`
	Existing    []string          `json:"existing"`
	Stale       []string          `json:"stale"`
	Summary     string            `json:"summary"`
	Failed      bool              `json:"failed"`
	Diagnostics struct {
		Errors []struct {
			Rule string `json:"rule"`
		} `json:"errors"`
	} `json:"diagnostics"`
}

func TestImportCSSPlansWhatTheCLIWrites(t *testing.T) {
	fixture := readFiles(t, "testdata/import")
	project := Files{"airframe.yaml": fixture["airframe.yaml"]}
	sheets := Files{"theme.css": fixture["theme.css"]}
	var r cssImportResult
	mustCall(t, "importCSS", map[string]any{"files": project, "sheets": sheets}, &r)
	assert.False(t, r.Failed)
	assert.Regexp(t, `; equivalent in \d+ environments`, r.Summary)
	assert.Contains(t, r.Files, "design-system/tokens/primitive.tokens.json")
	assert.Empty(t, r.Existing)
	assert.Empty(t, r.Stale)

	// An earlier import's semantic file, which this import does not write, is stale.
	project["design-system/tokens/semantic.tokens.json"] = "{}"
	project["design-system/tokens/primitive.tokens.json"] = "{}"
	r = cssImportResult{}
	mustCall(t, "importCSS", map[string]any{"files": project, "sheets": sheets}, &r)
	assert.Len(t, r.Existing, 2)
	for _, s := range r.Stale {
		assert.NotContains(t, r.Files, s)
	}
}

func TestImportCSSReportsFindingsAndWritesNothing(t *testing.T) {
	project := Files{"airframe.yaml": readFiles(t, "testdata/import")["airframe.yaml"]}
	var r cssImportResult
	mustCall(t, "importCSS", map[string]any{"files": project, "sheets": Files{"bad.css": ":root { --a: var(--missing); }"}}, &r)
	assert.True(t, r.Failed)
	assert.Empty(t, r.Files)
	assert.NotEmpty(t, r.Diagnostics.Errors)

	r = cssImportResult{}
	mustCall(t, "importCSS", map[string]any{"files": Files{"airframe.yaml": "version: 2\n"}, "sheets": Files{"a.css": ""}}, &r)
	assert.True(t, r.Failed)
	assert.Contains(t, r.Summary, "airframe.yaml does not load")
}

func TestImportCSSRefusesWithoutStylesheetsOrProject(t *testing.T) {
	ok, _, msg := call(t, "importCSS", map[string]any{"files": Files{"airframe.yaml": "version: 1\n"}, "sheets": Files{}})
	require.False(t, ok)
	assert.Contains(t, msg, "choose one or more stylesheets")
	ok, _, msg = call(t, "importCSS", map[string]any{"files": Files{}, "sheets": Files{"a.css": ""}})
	require.False(t, ok)
	assert.Contains(t, msg, "no airframe.yaml")
}

func TestImportCSSKeepsThePickedOrderSoLaterSheetsWin(t *testing.T) {
	project := Files{"airframe.yaml": readFiles(t, "testdata/import")["airframe.yaml"]}
	sheets := Files{"base.css": ":root { --space: 4px; }", "adjust.css": ":root { --space: 8px; }"}
	primitive := func(order []string) string {
		var r cssImportResult
		mustCall(t, "importCSS", map[string]any{"files": project, "sheets": sheets, "order": order}, &r)
		require.False(t, r.Failed, r.Summary)
		return r.Files["design-system/tokens/primitive.tokens.json"]
	}
	assert.Contains(t, primitive([]string{"base.css", "adjust.css"}), `"value": 8,`)
	assert.Contains(t, primitive([]string{"adjust.css", "base.css"}), `"value": 4,`)
	// Without an order the sheets go in name order: base.css last.
	assert.Equal(t, primitive([]string{"adjust.css", "base.css"}), primitive(nil))
}

func TestImportCSSRefusesAnOrderThatDoesNotNameEachSheetOnce(t *testing.T) {
	project := Files{"airframe.yaml": "version: 1\n"}
	sheets := Files{"a.css": "", "b.css": ""}
	for _, order := range [][]string{{"a.css"}, {"a.css", "a.css"}, {"a.css", "c.css"}} {
		ok, _, msg := call(t, "importCSS", map[string]any{"files": project, "sheets": sheets, "order": order})
		require.False(t, ok, order)
		assert.Contains(t, msg, "choose the stylesheets again")
	}
}

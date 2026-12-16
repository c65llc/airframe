// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const extractFixture = "internal/selftest/fixtures/flag/comp-pattern-unmodelled"

// TestExtractShouldListTheBoardsAndReportOneAsTheCLIDoes: with no board
// extract lists the comps boards; with one it gives extract --json's report.
func TestExtractShouldListTheBoardsAndReportOneAsTheCLIDoes(t *testing.T) {
	f := readFiles(t, extractFixture)
	var r struct {
		Boards []string `json:"boards"`
		Report *struct {
			Board    string `json:"board"`
			Patterns []struct {
				Class    string `json:"class"`
				Kind     string `json:"kind"`
				Modelled bool   `json:"modelled"`
			} `json:"patterns"`
			Problems []string `json:"problems"`
		} `json:"report"`
	}
	mustCall(t, "extract", map[string]any{"files": f}, &r)
	assert.Equal(t, []string{"design/home.html"}, r.Boards)
	assert.Nil(t, r.Report)

	mustCall(t, "extract", map[string]any{"files": f, "board": "design/home.html"}, &r)
	require.NotNil(t, r.Report)
	assert.Equal(t, "design/home.html", r.Report.Board)
	assert.NotEmpty(t, r.Report.Patterns)
	assert.Equal(t, []string{}, r.Report.Problems)
}

func TestExtractShouldListNoBoardsAsAnEmptyList(t *testing.T) {
	f := readFiles(t, extractFixture)
	f["airframe.yaml"] = "version: 1\ncontent: design-system\n"
	ok, value, msg := call(t, "extract", map[string]any{"files": f})
	require.True(t, ok, msg)
	assert.JSONEq(t, `{"boards":[]}`, string(value))
}

func TestExtractShouldRefuseABadBoardOrProject(t *testing.T) {
	f := readFiles(t, extractFixture)
	for board, want := range map[string]string{
		"../x.html":        `board: "../x.html" is not a path from the project root`,
		"design/home.png":  "design/home.png is not an HTML board",
		"design/gone.html": "design/gone.html",
	} {
		ok, _, msg := call(t, "extract", map[string]any{"files": f, "board": board})
		assert.False(t, ok, board)
		assert.Contains(t, msg, want, board)
	}
	ok, _, msg := call(t, "extract", map[string]any{"files": map[string]string{"x.html": ""}})
	assert.False(t, ok)
	assert.Contains(t, msg, "no airframe.yaml in files")
	ok, _, _ = call(t, "extract", "not an object")
	assert.False(t, ok)
}

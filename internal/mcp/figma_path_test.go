// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeFigmaSourcePathMatchesAcrossHosts(t *testing.T) {
	for _, test := range []struct{ input, expected string }{
		{"DS/TOKENS/MAIN.TOKENS.JSON", "ds/tokens/main.tokens.json"},
		{"DS/TOKENS/CAFÉ.TOKENS.JSON", "ds/tokens/cafe\u0301.tokens.json"},
		{"ds/tokens/cafe\u0301.tokens.json", "ds/tokens/cafe\u0301.tokens.json"},
		{"DS/TOKENS/한글.TOKENS.JSON", "ds/tokens/한글.tokens.json"},
		{"DS/TOKENS/other.tokens.json", "ds/tokens/other.tokens.json"},
	} {
		t.Run(test.input, func(t *testing.T) { assert.Equal(t, test.expected, normalizeFigmaSourcePath(test.input)) })
	}
}

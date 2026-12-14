// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestFigmaDescriptionFactsUseOnlyKnownExportSuffix(t *testing.T) {
	for _, test := range []struct{ incoming, authored, exported, want string }{
		{"Original\n\ntier: primitive", "Original", "Original\n\ntier: primitive", "Original"},
		{"Changed\n\ntier: primitive", "Original", "Original\n\ntier: primitive", "Changed"},
		{"tier: primitive", "Original", "Original\n\ntier: primitive", ""},
		{"Changed", "Original", "Original\n\ntier: primitive", "Changed"},
		{"Changed\n\n", "Original", "Original", "Changed\n\n"},
	} {
		assert.Equal(t, test.want, stripFigmaDescriptionFacts(test.incoming, test.authored, test.exported))
	}
}

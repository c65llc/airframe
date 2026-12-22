// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package rulingref

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNearestAndNoun(t *testing.T) {
	ix := &Index{rulings: map[string]ruling{"primary-button": {noun: "Primary button"}, "cart-row-target-height": {}, "tabs": {}}}
	for id, want := range map[string]string{
		"primary-buton":       "primary-button", // a slip
		"cart-row-min-height": "cart-row-target-height",
		"cart.row_min-height": "cart-row-target-height",
		"plant-card":          "",
		"":                    "",
	} {
		assert.Equal(t, want, ix.Nearest(id), id)
	}
	assert.Equal(t, "Primary button", ix.Noun("primary-button"))
	assert.Empty(t, ix.Noun("tabs"))
	var none *Index
	assert.Empty(t, none.Nearest("tabs"))
	assert.Empty(t, none.Noun("tabs"))
	assert.Empty(t, none.File())
}

func TestLinkProblemSaysWhyItStopped(t *testing.T) {
	assert.Contains(t, linkProblem("gantry.yaml", "", errors.New("denied")).Message, "gantry project cannot be read: denied")
	assert.Contains(t, linkProblem("gantry.yaml", "docs", nil).Message, "docs is a symlink")
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcpgit

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/c65llc/airframe/internal/gitfs"
)

// A git that is off or missing reaches the model as a plain reason and the
// fix, never as a raw error; anything else stays private.
func TestPublicNamesGitThatIsOffOrMissing(t *testing.T) {
	text, ok := Git{}.Public(fmt.Errorf("open: %w", gitfs.ErrDenied))
	assert.True(t, ok)
	assert.Contains(t, text, "git access is turned off")
	assert.Contains(t, text, gitfs.DenyEnv)

	text, ok = Git{}.Public(gitfs.ErrNoGit)
	assert.True(t, ok)
	assert.Contains(t, text, "git is not installed")

	_, ok = Git{}.Public(errors.New("/private/path: boom"))
	assert.False(t, ok)
}

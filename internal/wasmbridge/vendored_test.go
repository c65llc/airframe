// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// appFiles is this repository's web/app, the app's own design project,
// which extends app-design and carries its vendored copy: every file but
// installed packages and build output.
func appFiles(t *testing.T) map[string]string {
	t.Helper()
	root := filepath.Join("..", "..", "web", "app")
	files := map[string]string{}
	require.NoError(t, filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "node_modules" || strings.HasPrefix(d.Name(), "dist") || d.Name() == "test-results") {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = string(b)
		return nil
	}))
	return files
}

// TestThisRepoAppOpensFromItsVendoredBase: the hosts, which have no git,
// open web/app as the CLI does: scope has them read the vendored copy and
// the lock, the copy matches the lock, lint finds nothing (as `airframe
// --root web/app lint --strict` does), and the base's tokens are there,
// marked with the base's name.
func TestThisRepoAppOpensFromItsVendoredBase(t *testing.T) {
	all := appFiles(t)
	require.Contains(t, all, ".airframe/base/app-design/airframe.yaml", "run airframe extends vendor in web/app")
	files, full := hostSelect(t, all)
	assert.Contains(t, full, ".airframe/base/app-design/airframe.yaml")
	assert.Contains(t, full, ".airframe/base/app-design/design-system/tokens/semantic.tokens.json")
	assert.Contains(t, full, "airframe.lock.json")
	for name := range all {
		if strings.HasPrefix(name, ".airframe/base/") {
			assert.Contains(t, full, name, "every file of the copy is read, so its digest can be checked")
		}
	}

	var report struct {
		Errors, Warnings []struct{ Rule, Message string }
	}
	mustCall(t, "lint", map[string]any{"files": files, "strict": true}, &report)
	assert.Empty(t, report.Errors)
	assert.Empty(t, report.Warnings)

	var v struct {
		Tokens []struct{ Name, Layer, File string } `json:"tokens"`
	}
	mustCall(t, "values", map[string]any{"files": files}, &v)
	base, own := 0, 0
	for _, tok := range v.Tokens {
		if tok.Layer == "app-design" {
			base++
			assert.True(t, strings.HasPrefix(tok.File, "extends/app-design/"), tok.File)
		} else {
			own++
			assert.Empty(t, tok.Layer)
		}
	}
	assert.Positive(t, base)
	assert.Positive(t, own)

	// The build the app runs writes nothing: the outputs and the lock the
	// core makes from the copy are the ones on disk.
	var built struct {
		Files map[string]string `json:"files"`
	}
	mustCall(t, "build", map[string]any{"files": files}, &built)
	assert.Empty(t, built.Files)
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/schema"
	"github.com/c65llc/airframe/internal/tokens"
)

// readTree is every file under dir, by slash path from it; nil when dir
// is missing.
func readTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil
	}
	out := map[string]string{}
	require.NoError(t, filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		out[filepath.ToSlash(rel)] = string(b)
		return nil
	}))
	return out
}

// lockDigest is the digest airframe.lock.json in dir records.
func lockDigest(t *testing.T, dir string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, emit.LockFile))
	require.NoError(t, err)
	var doc struct {
		Extends struct{ Commit, Digest string }
	}
	require.NoError(t, json.Unmarshal(b, &doc))
	return doc.Extends.Digest
}

// TestExtendsVendor: vendor writes the base's files at the pin, from its
// folder, into .airframe/base/<name>/ and the lock recording their
// digest; the copy loads with no git (project.Vendored, as airframe.wasm
// reads it) as the CLI loads the pin; lint finds a copy that drifted, and
// vendor puts it right, removing what it did not write.
func TestExtendsVendor(t *testing.T) {
	for _, sub := range []string{"", "app-design"} {
		t.Run("path="+sub, func(t *testing.T) {
			f := newExtendsFixtureAt(t, sub)
			vdir := filepath.Join(f.dir, ".airframe", "base", "reef-ui")

			code, out, stderr := run("--root", f.dir, "extends", "vendor")
			require.Equal(t, ExitOK, code, stderr)
			digest := lockDigest(t, f.dir)
			assert.Regexp(t, `^sha256:[0-9a-f]{64}$`, digest)
			assert.Equal(t, "wrote airframe.lock.json\nvendored reef-ui at <A> into .airframe/base/reef-ui/ (2 files, "+digest+"); commit it with airframe.lock.json\n", f.mask(out))
			assert.Equal(t, map[string]string{
				"airframe.yaml":                         "version: 1\n",
				"design-system/tokens/base.tokens.json": baseA,
			}, readTree(t, vdir), "the base's folder, not the repo's root project")

			lock, err := os.ReadFile(filepath.Join(f.dir, emit.LockFile))
			require.NoError(t, err)
			var doc any
			require.NoError(t, json.Unmarshal(lock, &doc))
			assert.Empty(t, schema.Validate("lock", doc))

			_, out, _ = run("--root", f.dir, "build", "--check")
			assert.NotContains(t, out, emit.LockFile, "the lock vendor writes is the one build writes")
			_, out, stderr = run("--root", f.dir, "lint")
			assert.NotContains(t, out+stderr, "extends-vendor-stale")
			assert.NotContains(t, out+stderr, "emitted-stale: airframe.lock.json")

			// Read as the apps read it: no git, the copy and the lock.
			p, ds, err := project.LoadWith(os.DirFS(f.dir), project.Vendored{}, "")
			require.NoError(t, err)
			require.NotNil(t, p, "%v", ds)
			assert.Empty(t, ds)
			assert.Equal(t, tokens.LayerBase, p.Tokens.Tokens["status-waiting-ink"].Layer)
			assert.Equal(t, digest, p.Base.Digest)
			assert.Equal(t, string(lock), string(emit.Lock(p)), "the apps build the same lock")

			// Again: nothing to do.
			code, out, stderr = run("--root", f.dir, "extends", "vendor")
			require.Equal(t, ExitOK, code, stderr)
			assert.Equal(t, ".airframe/base/reef-ui/ already holds reef-ui at <A> (2 files, "+digest+")\n", f.mask(out))

			// A hand edit and a stray file are found, by the CLI and by the
			// copy's own check.
			edited := strings.Replace(baseA, "[0.6, 0.1, 80]", "[0.6, 0.1, 90]", 1)
			require.NotEqual(t, baseA, edited)
			require.NoError(t, os.WriteFile(filepath.Join(vdir, "design-system", "tokens", "base.tokens.json"), []byte(edited), 0o600))
			require.NoError(t, os.MkdirAll(filepath.Join(vdir, "notes", "old"), 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(vdir, "notes", "old", "x.md"), []byte("x\n"), 0o600))
			code, out, _ = run("--root", f.dir, "lint")
			assert.Equal(t, ExitFindings, code)
			assert.Contains(t, out, "extends-vendor-stale")
			assert.Contains(t, f.mask(out), "is not the base at the pinned commit <A>")
			_, ds, err = project.LoadWith(os.DirFS(f.dir), project.Vendored{}, "")
			require.NoError(t, err)
			require.Len(t, ds, 1)
			assert.Equal(t, "extends-vendor-stale", ds[0].Rule)

			code, out, stderr = run("--root", f.dir, "extends", "vendor")
			require.Equal(t, ExitOK, code, stderr)
			assert.Contains(t, f.mask(out), "vendored reef-ui at <A>")
			assert.NotContains(t, out, "wrote airframe.lock.json", "the lock did not change")
			assert.Len(t, readTree(t, vdir), 2, "the stray file is removed")
			assert.NoDirExists(t, filepath.Join(vdir, "notes"), "and the folders it left empty")
			_, out, stderr = run("--root", f.dir, "lint")
			assert.NotContains(t, out+stderr, "extends-vendor-stale")
		})
	}
}

// TestExtendsUpdateRevendors: extends update moves a vendored copy and the
// lock with the pin, so they never part; an app with no copy gets none.
func TestExtendsUpdateRevendors(t *testing.T) {
	f := newExtendsFixture(t)
	code, _, stderr := run("--root", f.dir, "extends", "update", "--dry-run")
	require.Equal(t, ExitOK, code, stderr)
	assert.NoDirExists(t, filepath.Join(f.dir, ".airframe"))

	code, _, stderr = run("--root", f.dir, "extends", "vendor")
	require.Equal(t, ExitOK, code, stderr)
	code, out, stderr := run("--root", f.dir, "extends", "update")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, f.mask(out), "vendored reef-ui at <B> into .airframe/base/reef-ui/")
	assert.Equal(t, baseB, readTree(t, filepath.Join(f.dir, ".airframe", "base", "reef-ui"))["design-system/tokens/base.tokens.json"])
	p, ds, err := project.LoadWith(os.DirFS(f.dir), project.Vendored{}, "")
	require.NoError(t, err)
	require.NotNil(t, p, "%v", ds)
	assert.NotContains(t, rulesOf(ds), "extends-vendor-stale", "the copy and the lock are the new pin's")
	assert.Contains(t, p.Tokens.Tokens, "ink-nav-muted")

	// Without a copy, update writes none.
	g := newExtendsFixture(t)
	code, _, stderr = run("--root", g.dir, "extends", "update")
	require.Equal(t, ExitOK, code, stderr)
	assert.NoDirExists(t, filepath.Join(g.dir, ".airframe"))
}

// TestExtendsVendorRefusals: a working tree is not the pin, so it is not
// vendored; vendor takes no arguments or flags, and a project with no
// extends block has nothing to vendor.
func TestExtendsVendorRefusals(t *testing.T) {
	f := newExtendsFixture(t)
	t.Setenv("AIRFRAME_EXTENDS_DIR", f.base.Dir)
	code, _, stderr := run("--root", f.dir, "extends", "vendor")
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr, "AIRFRAME_EXTENDS_DIR")
	assert.NoDirExists(t, filepath.Join(f.dir, ".airframe"))
	t.Setenv("AIRFRAME_EXTENDS_DIR", "")

	code, _, stderr = run("--root", f.dir, "extends", "vendor", "x")
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr, "takes no arguments")
	code, _, stderr = run("--root", f.dir, "extends", "vendor", "--to", "main")
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr, "--to does not apply to extends vendor")

	dir := t.TempDir()
	writeApp(t, dir, map[string]string{"airframe.yaml": "version: 1\n", "design-system/a.tokens.json": `{"x": {"$type": "number", "$value": 1, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}}}`})
	code, _, stderr = run("--root", dir, "extends", "vendor")
	assert.Equal(t, ExitUsage, code)
	assert.True(t, strings.Contains(stderr, "no extends block"), stderr)
}

func rulesOf(ds []diag.Diagnostic) []string {
	var out []string
	for _, d := range ds {
		out = append(out, d.Rule)
	}
	return out
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"maps"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/tokens"
)

const reefPin = "254d15f0123456789abcdef0123456789abcdef0"

// bytesOf is m's files as bytes.
func bytesOf(m MemFS) map[string][]byte {
	out := map[string][]byte{}
	for k, v := range m {
		out[k] = []byte(v)
	}
	return out
}

// lockFor is an airframe.lock.json for reef-ui at commit, path p, with
// digest.
func lockFor(commit, p, digest string) string {
	path := ""
	if p != "" {
		path = fmt.Sprintf(`, "path": %q`, p)
	}
	return fmt.Sprintf(`{"version": 1, "extends": {"name": "reef-ui", "repo": "https://github.com/dalbrecht/reef-ui.git", "commit": %q%s, "digest": %q}, "tokens": []}`,
		commit, path, digest)
}

// vendored is app with base vendored into .airframe/base/reef-ui/ and a
// lock recording the pin and the base's digest, as airframe extends
// vendor leaves it.
func vendored(app, base MemFS) MemFS {
	out := maps.Clone(app)
	for name, body := range base {
		out[VendorPath("reef-ui")+"/"+name] = body
	}
	out[LockFile] = lockFor(reefPin, "", BaseDigest(bytesOf(base)))
	return out
}

func TestBaseDigest(t *testing.T) {
	a := BaseDigest(map[string][]byte{"airframe.yaml": []byte("version: 1\n"), "x/a.tokens.json": []byte("{}\n")})
	assert.Regexp(t, `^sha256:[0-9a-f]{64}$`, a)
	assert.Equal(t, a, BaseDigest(map[string][]byte{"x/a.tokens.json": []byte("{}\r\n"), "airframe.yaml": []byte("version: 1\r\n")}),
		"order and CRLF line endings do not count")
	assert.NotEqual(t, a, BaseDigest(map[string][]byte{"airframe.yaml": []byte("version: 1\n"), "x/b.tokens.json": []byte("{}\n")}), "a path counts")
	assert.NotEqual(t, a, BaseDigest(map[string][]byte{"airframe.yaml": []byte("version: 1\n"), "x/a.tokens.json": []byte("{ }\n")}), "content counts")
	assert.NotEqual(t, a, BaseDigest(map[string][]byte{"airframe.yaml": []byte("version: 1\n")}), "a file counts")
}

// TestBaseDigestIsSha256sum: the digest is the SHA-256 of sha256sum's
// output over the files, so a shell can check a copy.
func TestBaseDigestIsSha256sum(t *testing.T) {
	got := BaseDigest(map[string][]byte{"b.json": []byte("{}\n"), "airframe.yaml": []byte("version: 1\n")})
	// sha256sum airframe.yaml b.json | sha256sum
	list := sha256hex("version: 1\n") + "  airframe.yaml\n" + sha256hex("{}\n") + "  b.json\n"
	assert.Equal(t, "sha256:"+sha256hex(list), got)
	// A known value, so the definition cannot drift: printf 'version: 1\n' | sha256sum.
	assert.Equal(t, "09bfcc6a14b83e2192b8673677725c84883ee9cd0c70e45c9ec09daa8f2b2847", sha256hex("version: 1\n"))
}

// TestVendoredBaseLoads: the Vendored source reads the base from the
// app's copy, as the git source reads the pin: the same tokens, layered
// alike, and the same lock digest.
func TestVendoredBaseLoads(t *testing.T) {
	app := vendored(appOf(""), reefUI())
	p, ds, err := LoadWith(app, Vendored{}, "")
	require.NoError(t, err)
	require.NotNil(t, p, "%v", ds)
	assert.Empty(t, ds)
	assert.Equal(t, VendorPath("reef-ui"), p.Base.Vendored)
	assert.Equal(t, reefPin, p.Base.Commit)
	assert.Equal(t, BaseDigest(bytesOf(reefUI())), p.Base.Digest)
	assert.Equal(t, tokens.LayerBase, p.Tokens.Tokens["ink"].Layer)
	assert.True(t, p.IsBase("extends/reef-ui/design-system/tokens/semantic.tokens.json"))
	assert.Contains(t, p.Components, "button")

	git, gds := loadWith(t, appOf(""), reefUI())
	require.Empty(t, gds)
	assert.Equal(t, git.Base.Digest, p.Base.Digest, "the git source and the copy read the same files")
	assert.Equal(t, git.TokenFiles, p.TokenFiles)
}

// TestVendoredBaseInSubfolder: the copy holds the base's directory, so a
// base with extends.path is read from it without descending again.
func TestVendoredBaseInSubfolder(t *testing.T) {
	app := appOf("")
	app["airframe.yaml"] = strings.Replace(app["airframe.yaml"], "commit: "+reefPin+"\n", "commit: "+reefPin+"\n  path: app-design\n", 1)
	app = vendored(app, reefUI())
	app[LockFile] = lockFor(reefPin, "app-design", BaseDigest(bytesOf(reefUI())))
	p, ds, err := LoadWith(app, Vendored{}, "")
	require.NoError(t, err)
	require.NotNil(t, p, "%v", ds)
	assert.Empty(t, ds)
	assert.Equal(t, "app-design", p.Base.Path)
}

// TestNotVendored: with no copy, the Vendored source refuses the base,
// saying how to make one.
func TestNotVendored(t *testing.T) {
	p, ds, err := LoadWith(appOf(""), Vendored{}, "")
	require.NoError(t, err)
	assert.Nil(t, p)
	d := only(t, ds, "extends-unsupported")
	assert.Equal(t, diag.Error, d.Severity)
	assert.Equal(t, config.File, d.File)
	assert.Equal(t, "extends", d.Path)
	assert.Equal(t, `base "reef-ui" has no vendored copy in .airframe/base/reef-ui/, and this build of Airframe has no git to fetch it; run airframe extends vendor with the airframe CLI and commit .airframe/base/reef-ui/ and airframe.lock.json`, d.Message)
	assert.Equal(t, diag.DocsURL("extends-unsupported"), d.Docs)

	_, _, bds := Vendored{}.Base(&config.Extends{Name: "reef-ui", Line: 2}, "")
	assert.Equal(t, []string{"extends-unsupported"}, rules(bds))
}

// TestVendoredStale: a copy that is not the pin's, as the lock records
// it, is extends-vendor-stale; the project still loads from it, so the
// apps can show it and say what is wrong.
func TestVendoredStale(t *testing.T) {
	good := vendored(appOf(""), reefUI())
	cases := map[string]struct {
		edit func(MemFS)
		want string
	}{
		"a file edited": {func(m MemFS) {
			m[".airframe/base/reef-ui/design-system/invariants.yaml"] = baseInv + "\n"
		}, "a file there was edited, added or removed"},
		"a file added": {func(m MemFS) {
			m[".airframe/base/reef-ui/notes.md"] = "hello\n"
		}, "a file there was edited, added or removed"},
		"a file removed": {func(m MemFS) {
			delete(m, ".airframe/base/reef-ui/design-system/retired.yaml")
		}, "a file there was edited, added or removed"},
		"no lock":                    {func(m MemFS) { delete(m, LockFile) }, "there is no airframe.lock.json"},
		"a lock that does not parse": {func(m MemFS) { m[LockFile] = "{" }, "airframe.lock.json does not parse"},
		"the pin moved": {func(m MemFS) {
			m["airframe.yaml"] = strings.Replace(m["airframe.yaml"], reefPin, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", 1)
		}, "airframe.lock.json was built for base \"reef-ui\" (https://github.com/dalbrecht/reef-ui.git at commit " + reefPin + ")"},
		"no digest": {func(m MemFS) { m[LockFile] = lockFor(reefPin, "", "") }, "records no digest"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			app := maps.Clone(good)
			c.edit(app)
			p, ds, err := LoadWith(app, Vendored{}, "")
			require.NoError(t, err)
			require.NotNil(t, p, "%v", ds)
			d := only(t, ds, "extends-vendor-stale")
			assert.Equal(t, diag.Error, d.Severity)
			assert.Equal(t, config.File, d.File)
			assert.Equal(t, "extends", d.Path)
			assert.Equal(t, 4, d.Line, "the extends key")
			assert.Contains(t, d.Message, c.want)
			assert.True(t, strings.HasSuffix(d.Message, "; run airframe extends vendor and commit .airframe/base/reef-ui/ and airframe.lock.json"), d.Message)
			assert.Equal(t, diag.DocsURL("extends-vendor-stale"), d.Docs)
		})
	}
}

// TestGitBaseChecksTheCopy: read from git at the pin, an app's copy is
// checked against the files read; with none, or with the base read from a
// working tree or at another commit, nothing is.
func TestGitBaseChecksTheCopy(t *testing.T) {
	_, ds := loadWith(t, vendored(appOf(""), reefUI()), reefUI())
	assert.Empty(t, ds, "a copy of the pin")

	_, ds = loadWith(t, appOf(""), reefUI())
	assert.Empty(t, ds, "no copy")

	stale := vendored(appOf(""), reefUI())
	stale[".airframe/base/reef-ui/design-system/retired.yaml"] = "[]\n"
	p, ds := loadWith(t, stale, reefUI())
	require.NotNil(t, p)
	d := only(t, ds, "extends-vendor-stale")
	assert.Contains(t, d.Message, "is not the base at the pinned commit "+reefPin)

	p, ds, err := LoadWith(stale, memSource{fsys: reefUI(), local: "/src/reef-ui"}, "")
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.Empty(t, ds, "a working tree is not the pin")

	p, ds, err = LoadWith(stale, otherCommit{memSource{fsys: reefUI()}}, "")
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.Empty(t, ds, "a base read at another commit (extends diff) is not the pin")
}

// otherCommit serves its base as read at another commit than the pin, as
// extends diff and update read the target.
type otherCommit struct{ memSource }

func (o otherCommit) Base(e *config.Extends, d string) (fsys fs.FS, info BaseInfo, ds []diag.Diagnostic) {
	fsys, info, ds = o.memSource.Base(e, d)
	info.Commit = "0000000000000000000000000000000000000001"
	return fsys, info, ds
}

func sha256hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// TestVendoredNotInContent: with content: . the copy's token files are
// under the app's content too; they stay the base's, not the app's.
func TestVendoredNotInContent(t *testing.T) {
	app := appOf("")
	app["airframe.yaml"] = strings.Replace(app["airframe.yaml"], "version: 1\n", "version: 1\ncontent: .\n", 1)
	app = vendored(app, reefUI())
	p, ds, err := LoadWith(app, Vendored{}, "")
	require.NoError(t, err)
	require.NotNil(t, p, "%v", ds)
	assert.Empty(t, ds)
	for _, f := range p.TokenFiles {
		assert.False(t, InVendor(f), "%s is read as the app's", f)
	}
	assert.Equal(t, tokens.LayerBase, p.Tokens.Tokens["ink"].Layer)

	assert.True(t, InVendor(".airframe/base/reef-ui/x.tokens.json"))
	assert.True(t, InVendor("./.airframe/base"))
	assert.False(t, InVendor(".airframe/basement/x.tokens.json"))
	assert.False(t, InVendor("design-system/.airframe/base/x.tokens.json"))
}

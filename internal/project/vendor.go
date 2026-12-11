// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
)

// VendorDir is the folder of an app that holds the vendored copy of its
// base, which airframe extends vendor writes: base reef-ui's files, as
// the loader reads them from the base's directory at the pinned commit,
// are under .airframe/base/reef-ui/. A build of Airframe with no git (the
// WebAssembly core, in the web, desktop and VS Code apps) reads the base
// from there; the CLI reads it from git and checks the copy matches.
const VendorDir = ".airframe/base"

// LockFile is the lock airframe build writes at the root of a project
// that extends a base. It records the pin and the digest of the base's
// files, which a vendored copy is checked against.
const LockFile = "airframe.lock.json"

// VendorPath is the folder of the vendored copy of base name.
func VendorPath(name string) string { return VendorDir + "/" + name }

// InVendor reports whether p, a slash path from the app's root, is in
// VendorDir.
func InVendor(p string) bool {
	return strings.HasPrefix(path.Clean(p)+"/", VendorDir+"/")
}

// BaseDigest is the digest of a base's files, keyed by their slash paths
// from the base's directory: "sha256:" and the SHA-256 of one line per
// file, in path order, as sha256sum prints it (the hex SHA-256 of the
// file's bytes, two spaces, the path, a newline). CRLF line endings count
// as LF, so a checkout that converts them does not change it.
func BaseDigest(files map[string][]byte) string {
	var list bytes.Buffer
	for _, name := range slices.Sorted(maps.Keys(files)) {
		sum := sha256.Sum256(bytes.ReplaceAll(files[name], []byte("\r\n"), []byte("\n")))
		list.WriteString(hex.EncodeToString(sum[:]) + "  " + name + "\n")
	}
	sum := sha256.Sum256(list.Bytes())
	return "sha256:" + hex.EncodeToString(sum[:])
}

// VendoredFiles is every file of app's vendored copy of base name, keyed
// by its slash path from that folder: nil, with no error, when there is
// no copy.
func VendoredFiles(app fs.FS, name string) (map[string][]byte, error) {
	dir := VendorPath(name)
	fi, err := fs.Stat(app, dir)
	if errors.Is(err, fs.ErrNotExist) || err == nil && !fi.IsDir() {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	err = fs.WalkDir(app, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(app, p)
		if err != nil {
			return err
		}
		out[strings.TrimPrefix(p, dir+"/")] = b
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	return out, nil
}

// Vendored is the BaseSource of a build of Airframe with no git (the
// WebAssembly core): it reads the base from the app's vendored copy
// (VendorPath), which loadBase checks against airframe.lock.json. With no
// copy, the base is extends-unsupported, saying how to make one.
type Vendored struct{}

// appBaseSource is a BaseSource that reads the base from the app's own
// files, so the loader gives it the app's FS.
type appBaseSource interface {
	BaseIn(app fs.FS, e *config.Extends, appDir string) (fs.FS, BaseInfo, []diag.Diagnostic)
}

var _ appBaseSource = Vendored{}

// Base refuses e: without the app's files there is no vendored copy.
func (Vendored) Base(e *config.Extends, _ string) (fs.FS, BaseInfo, []diag.Diagnostic) {
	return nil, BaseInfo{}, []diag.Diagnostic{notVendored(e)}
}

// BaseIn serves app's vendored copy of the base e names, as the base's
// directory (the loader does not descend into e.Path again), or refuses
// it with extends-unsupported when app has none.
func (Vendored) BaseIn(app fs.FS, e *config.Extends, _ string) (fs.FS, BaseInfo, []diag.Diagnostic) {
	dir := VendorPath(e.Name)
	fi, err := fs.Stat(app, path.Join(dir, config.File))
	if err != nil || fi.IsDir() {
		return nil, BaseInfo{}, []diag.Diagnostic{notVendored(e)}
	}
	sub, err := fs.Sub(app, dir)
	if err != nil { // dir is a valid path, so never
		return nil, BaseInfo{}, []diag.Diagnostic{notVendored(e)}
	}
	return sub, BaseInfo{Name: e.Name, Repo: e.Repo, Commit: e.Commit, Vendored: dir}, nil
}

// notVendored is extends-unsupported for the base e names: this build
// cannot fetch it, and the app has no vendored copy to read.
func notVendored(e *config.Extends) diag.Diagnostic {
	return onExtends(diag.Diagnostic{Rule: "extends-unsupported", Severity: diag.Error,
		Message: fmt.Sprintf("%s has no vendored copy in %s/, and this build of Airframe has no git to fetch it; run airframe extends vendor with the airframe CLI and commit %s/ and %s",
			e.Label(), VendorPath(e.Name), VendorPath(e.Name), LockFile)}, "extends", e.Line)
}

// lockPin is the part of airframe.lock.json a vendored copy is checked
// against.
type lockPin struct {
	Extends struct {
		Name   string `json:"name"`
		Repo   string `json:"repo"`
		Commit string `json:"commit"`
		Path   string `json:"path"`
		Digest string `json:"digest"`
	} `json:"extends"`
}

// vendorChecks is extends-vendor-stale when app's vendored copy of the
// base e names does not hold the base at the pin. info is the base as the
// loader read it, its Digest set. Read from the copy (Vendored), the copy
// is checked against airframe.lock.json: the lock must name the same
// base, repo, commit and path as airframe.yaml, and its digest must be
// the copy's. Read from git at the pin, an app's copy, when it has one, is
// checked against the files read. A base read from a working tree, or at
// another commit (extends diff and update), checks nothing.
func vendorChecks(app fs.FS, e *config.Extends, info BaseInfo) ([]diag.Diagnostic, error) {
	dir := VendorPath(e.Name)
	stale := func(format string, a ...any) []diag.Diagnostic {
		return []diag.Diagnostic{onExtends(diag.Diagnostic{Rule: "extends-vendor-stale", Severity: diag.Error,
			Message: e.Label() + ": " + fmt.Sprintf(format, a...) + "; run airframe extends vendor and commit " + dir + "/ and " + LockFile}, "extends", e.Line)}
	}
	if info.Vendored == "" && (info.Local != "" || info.Commit != e.Commit) {
		return nil, nil
	}
	files, err := VendoredFiles(app, e.Name)
	if err != nil || files == nil {
		return nil, err
	}
	got := BaseDigest(files)
	if info.Vendored == "" {
		if got != info.Digest {
			return stale("the vendored copy in %s/ (%s) is not the base at the pinned commit %s (%s)", dir, got, e.Commit, info.Digest), nil
		}
		return nil, nil
	}
	b, err := fs.ReadFile(app, LockFile)
	if errors.Is(err, fs.ErrNotExist) {
		return stale("the vendored copy in %s/ cannot be checked: there is no %s", dir, LockFile), nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", LockFile, err)
	}
	var lock lockPin
	if err := json.Unmarshal(b, &lock); err != nil {
		return stale("the vendored copy in %s/ cannot be checked: %s does not parse: %v", dir, LockFile, err), nil
	}
	l := lock.Extends
	switch {
	case l.Name != e.Name || l.Repo != e.Repo || l.Commit != e.Commit || l.Path != e.Path:
		return stale("%s was built for base %q (%s at commit %s%s), not the pin airframe.yaml names (%s at commit %s%s), so the vendored copy in %s/ cannot be trusted",
			LockFile, l.Name, l.Repo, l.Commit, pathSuffix(l.Path), e.Repo, e.Commit, pathSuffix(e.Path), dir), nil
	case l.Digest == "":
		return stale("%s records no digest of the base, so the vendored copy in %s/ cannot be checked", LockFile, dir), nil
	case l.Digest != got:
		return stale("the vendored copy in %s/ (%s) is not the base at the pin %s records (%s): a file there was edited, added or removed", dir, got, LockFile, l.Digest), nil
	}
	return nil, nil
}

// pathSuffix is ", path <p>" for a base in a subfolder of its repo, else "".
func pathSuffix(p string) string {
	if p == "" {
		return ""
	}
	return ", path " + p
}

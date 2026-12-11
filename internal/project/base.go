// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"io/fs"

	"github.com/c65llc/airframe/internal/component"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/invariants"
	"github.com/c65llc/airframe/internal/retired"
)

// BaseInfo describes the base project an app extends, as its BaseSource
// found it. Local is the directory read in place of the pinned commit,
// "" when the pin was read: the base repo's working tree, which Path is
// under. Vendored is the app's folder the base was read from instead
// (VendorPath, by the Vendored source), "" otherwise. Path is
// extends.path, the base's directory in its repo ("" for the root).
// Digest is BaseDigest of every file the loader read from the base, and
// Config the base's own airframe.yaml; both are unset until the loader
// has read the base.
type BaseInfo struct {
	Name, Repo, Commit, Local string
	Path, Vendored, Digest    string
	Config                    *config.Config
	// Components is the ID of every component the base declares, sorted,
	// whether or not an app file is laid over it.
	Components []string
}

// BaseSource turns an app's extends block into the base repo's files:
// the whole tree from the repo's root, whatever e.Path says. The loader
// descends into e.Path itself, so every source serves a base in a
// subfolder alike, except a source that reads the app's vendored copy,
// which is the base's directory already (BaseInfo.Vendored). appDir is the
// app's absolute root when known, "" otherwise. A source that cannot
// supply the base returns a nil FS and at least one error diagnostic on
// airframe.yaml's extends line.
type BaseSource interface {
	Base(e *config.Extends, appDir string) (fs.FS, BaseInfo, []diag.Diagnostic)
}

// Unsupported is the BaseSource of a build that cannot run git: every
// base is refused with extends-unsupported.
type Unsupported struct{}

// Base refuses e with one extends-unsupported error.
func (Unsupported) Base(e *config.Extends, _ string) (fs.FS, BaseInfo, []diag.Diagnostic) {
	return nil, BaseInfo{}, []diag.Diagnostic{onExtends(diag.Diagnostic{Rule: "extends-unsupported", Severity: diag.Error,
		Message: "extends needs git, which this build of Airframe does not have; run the airframe CLI"}, "extends", e.Line)}
}

// DefaultBase is the BaseSource Load uses. It refuses every base; the
// airframe CLI replaces it with the git-backed source, and airframe.wasm
// with Vendored.
var DefaultBase BaseSource = Unsupported{}

// baseLayer is what loadBase read from a base: its token files by virtual
// path, and its invariants and retired treatments, which name their files
// by virtual path too.
type baseLayer struct {
	info       BaseInfo
	tokens     map[string][]byte
	invariants []invariants.Invariant
	retired    []retired.Treatment
	components map[string]*component.Component
}

// onExtends places d (its rule, severity and message set) on airframe.yaml
// at path and line in the extends block, linked to its rule's page.
func onExtends(d diag.Diagnostic, path string, line int) diag.Diagnostic {
	d.File, d.Path, d.Line, d.Docs = config.File, path, line, diag.DocsURL(d.Rule)
	return d
}

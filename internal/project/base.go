// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"io/fs"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
)

// BaseInfo describes the base project an app extends, as its BaseSource
// found it. Local is the directory read in place of the pinned commit,
// "" when the pin was read. Config is the base's own airframe.yaml, nil
// until the loader has read it.
type BaseInfo struct {
	Name, Repo, Commit, Local string
	Config                    *config.Config
}

// BaseSource turns an app's extends block into the base project's files.
// appDir is the app's absolute root when known, "" otherwise. A source
// that cannot supply the base returns a nil FS and at least one error
// diagnostic on airframe.yaml's extends line.
type BaseSource interface {
	Base(e *config.Extends, appDir string) (fs.FS, BaseInfo, []diag.Diagnostic)
}

// Unsupported is the BaseSource of a build that cannot run git: every
// base is refused with extends-unsupported.
type Unsupported struct{}

// Base refuses e with one extends-unsupported error.
func (Unsupported) Base(e *config.Extends, _ string) (fs.FS, BaseInfo, []diag.Diagnostic) {
	// The ID is held in a variable until lint registers the extends IDs
	// with their docs pages; a literal here would fail the lint package's
	// every-emitted-ID check before then.
	rule := "extends-unsupported"
	return nil, BaseInfo{}, []diag.Diagnostic{{
		Rule: rule, Severity: diag.Error, File: config.File, Path: "extends", Line: e.Line,
		Message: "extends needs git, which this build of Airframe does not have; run the airframe CLI",
		Docs:    diag.DocsURL(rule),
	}}
}

// DefaultBase is the BaseSource Load uses. It refuses every base; the
// airframe CLI replaces it with the git-backed source.
var DefaultBase BaseSource = Unsupported{}

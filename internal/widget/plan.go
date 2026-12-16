// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package widget

import (
	"slices"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/rename"
)

// Declaration is what declaring a widget writes: File, its token file,
// and Files, that file's formatted text and every component file that now
// lists one of its tokens, by path from the project root. Minted are the
// tokens, in Declare's order. Diagnostics are the project's findings with
// Files laid over it, and Loaded whether it loaded at all.
type Declaration struct {
	File        string
	Files       map[string][]byte
	Minted      []Minted
	Diagnostics []diag.Diagnostic
	Loaded      bool
}

// Refused reports whether d must not be written: the project would not
// load, or would load with an error, with its files written.
func (d Declaration) Refused() bool {
	return !d.Loaded || slices.ContainsFunc(d.Diagnostics, func(x diag.Diagnostic) bool { return x.Severity == diag.Error })
}

// Plan declares w in p, as `airframe widget declare` does, writing
// nothing: it mints the tokens (Declare), formats the token file, lists
// the component tokens in their components (ComponentFiles) and loads the
// project with those files laid over it, aliases checked, for Diagnostics.
// Declare's and ComponentFiles' errors (ErrUnknownTokens, ErrNameClash,
// ErrComponent) are returned as they are.
func Plan(p *project.Project, w *Widget) (Declaration, error) {
	data, minted, err := Declare(p, w)
	if err != nil {
		return Declaration{}, err
	}
	out, err := format.Tokens(data)
	if err != nil {
		return Declaration{}, err
	}
	files, err := ComponentFiles(p, minted)
	if err != nil {
		return Declaration{}, err
	}
	file := File(p, w.ID)
	files[file] = out
	np, ds, err := p.Reload(rename.Overlay(p.FS, files))
	if err != nil {
		return Declaration{}, err
	}
	if np != nil && np.Tokens != nil {
		// Load parses; aliases are checked apart. A token the new file
		// drops may still be aliased, and picks can alias each other.
		ds = append(ds, np.Tokens.Check()...)
	}
	return Declaration{File: file, Files: files, Minted: minted, Diagnostics: ds, Loaded: np != nil}, nil
}

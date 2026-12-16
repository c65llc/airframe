// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/rename"
)

// RenameResult is rename's value: airframe rename's plan, and every file
// it would write. Files holds the changed sources, the edited consumer
// files and the outputs the renamed project builds that differ from the
// files sent, as rename then build writes them. Stale lists the colorset
// folders left stale that the CLI removes (each holds only what airframe
// wrote), which the app cannot (no host deletes): they are left to delete
// by hand. Kept lists the stale ones the CLI keeps, as they hold files
// airframe did not write (Foreign): those are for the user to look at,
// not to delete. A plan the CLI refuses has Refused (its message) and
// Diagnostics, and no files.
type RenameResult struct {
	Old         string            `json:"old"`
	New         string            `json:"new"`
	OldPath     string            `json:"oldPath,omitempty"`
	NewPath     string            `json:"newPath,omitempty"`
	Edits       []RenameEdit      `json:"edits"`
	Moves       []RenameMove      `json:"moves"`
	Manual      []RenameManual    `json:"manual"`
	Files       map[string]string `json:"files"`
	Stale       []string          `json:"stale"`
	Kept        []KeptColorset    `json:"kept"`
	Refused     string            `json:"refused,omitempty"`
	Diagnostics json.RawMessage   `json:"diagnostics"`
}

// KeptColorset is a stale colorset folder the CLI keeps: Foreign are its
// entries airframe did not write.
type KeptColorset struct {
	Dir     string   `json:"dir"`
	Foreign []string `json:"foreign"`
}

// RenameEdit is a rename.Edit.
type RenameEdit struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

// RenameMove is a rename.Move.
type RenameMove struct {
	File      string `json:"file"`
	Line      int    `json:"line"`
	From      string `json:"from"`
	To        string `json:"to"`
	Reordered bool   `json:"reordered"`
}

// RenameManual is a rename.Manual: a reference left to finish by hand.
type RenameManual struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

// runRename is `airframe rename old new [--path]` planned over files
// (rename.Codemod), without --base: following a base's rename needs the
// pin moved first, which the app does not do. Refusals are values, as the
// CLI prints them and exits 1; only bad arguments and I/O are errors.
func runRename(f Files, old, new, dotted string) (any, error) {
	m, err := f.fs("files")
	if err != nil {
		return nil, err
	}
	res := RenameResult{Old: old, New: new, Edits: []RenameEdit{}, Moves: []RenameMove{}, Manual: []RenameManual{},
		Files: map[string]string{}, Stale: []string{}, Kept: []KeptColorset{}, Diagnostics: lintReport(nil)}
	p, ds, err := project.LoadWith(m, baseSource, "")
	if err != nil {
		return nil, err
	}
	if p == nil || hasErrors(ds) {
		res.Refused = "rename: the project does not load cleanly; fix it first"
		res.Diagnostics = lintReport(ds)
		return res, nil
	}
	pl, err := rename.Codemod(p, old, new, dotted)
	var refusal *rename.Refusal
	if errors.As(err, &refusal) {
		res.Refused = refusal.Msg
		res.Diagnostics = lintReport(refusal.Diagnostics)
		return res, nil
	}
	if err != nil {
		return nil, err
	}
	res.OldPath, res.NewPath = strings.Join(pl.OldPath, "."), strings.Join(pl.NewPath, ".")
	for _, e := range pl.Edits {
		res.Edits = append(res.Edits, RenameEdit{e.File, e.Line, e.Col, e.Old, e.New})
	}
	for _, mv := range pl.Moves {
		res.Moves = append(res.Moves, RenameMove{mv.File, mv.Line, mv.From, mv.To, mv.Reordered})
	}
	for _, mn := range pl.Manual {
		res.Manual = append(res.Manual, RenameManual{mn.File, mn.Line, mn.Message})
	}
	maps.Copy(res.Files, stringsOf(pl.Files))
	maps.Copy(res.Files, stringsOf(pl.Consumers))
	// Codemod refuses a renamed project that does not build, so this build
	// has no errors; its warnings are build's to report.
	gen, _ := emit.Build(pl.After, nil)
	for _, name := range slices.Sorted(maps.Keys(gen)) {
		if disk, ok := m[name]; ok && bytes.Equal(lf([]byte(disk)), gen[name]) {
			continue
		}
		res.Files[name] = string(gen[name])
	}
	stale, err := emit.StaleColorsets(m, gen)
	if err != nil {
		return nil, err
	}
	remove, keep, err := emit.SortStaleColorsets(m, stale)
	if err != nil {
		return nil, err
	}
	for _, s := range remove {
		res.Stale = append(res.Stale, s.Dir)
	}
	for _, s := range keep {
		res.Kept = append(res.Kept, KeptColorset{s.Dir, s.Foreign})
	}
	return res, nil
}

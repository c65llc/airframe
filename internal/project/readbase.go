// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"slices"
	"strings"
	"unicode"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
)

// BaseReader is an optional read-only selection capability beside BaseSource.
// ReadBase must select the actual provider without fetching or creating caches.
// app is the caller's owned app filesystem; appDir is its absolute root when
// known. A caller must close every returned owned FS that implements io.Closer,
// even when err is nonnil. Implementations retain original provider failures.
// Revalidate checks provider/settings selection, not the bytes later read.
type BaseReader interface {
	ReadBase(app fs.FS, e *config.Extends, appDir string) (BaseRead, error)
}

// BaseRead retains one actual provider selection without certifying its contents.
type BaseRead struct {
	// FS is the selected provider root, with BaseSource's existing root semantics.
	FS fs.FS
	// Info retains the selected base identity; loader-derived fields remain unset.
	Info BaseInfo
	// Diagnostics retain the original selection findings, including failures.
	Diagnostics []diag.Diagnostic
	// Provider names the actual selection mode, independently of the configured pin.
	Provider string
	// Revalidate, when nonnil, refuses changed provider/settings selection before adoption.
	// It is not a source-byte or complete-observation revalidator.
	Revalidate func() error
}

var _ BaseReader = Vendored{}
var _ BaseReader = Unsupported{}

func baseReadFailure(cause error) error {
	return fmt.Errorf("could not select read-only base inputs: %w; check extends settings and the vendored copy, then retry", cause)
}

// readBaseStat retains close failures from the generic FS fallback.
func readBaseStat(app fs.FS, name string) (info fs.FileInfo, err error) {
	if source, ok := app.(fs.StatFS); ok {
		return source.Stat(name)
	}
	file, err := app.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return file.Stat()
}

func baseReadSettings(e *config.Extends) func() error {
	snapshot := *e
	snapshot.Overrides = slices.Clone(e.Overrides)
	snapshot.Exempt = slices.Clone(e.Exempt)
	for i := range snapshot.Exempt {
		snapshot.Exempt[i].Tokens = slices.Clone(e.Exempt[i].Tokens)
	}
	return func() error {
		if !reflect.DeepEqual(snapshot, *e) {
			return baseReadFailure(fmt.Errorf("base settings changed: %w", fs.ErrInvalid))
		}
		return nil
	}
}

// ReadBase refuses a provider that cannot supply read-only base inputs.
// It preserves the existing unsupported diagnostic and never performs I/O.
func (source Unsupported) ReadBase(_ fs.FS, e *config.Extends, _ string) (BaseRead, error) {
	result := BaseRead{Provider: "unsupported"}
	if e != nil {
		_, _, result.Diagnostics = source.Base(e, "")
	}
	return result, baseReadFailure(fs.ErrInvalid)
}

// ReadBase selects the app's existing vendored base without fetching or writing.
// The supplied app FS remains owned by the caller. A missing config, directory
// in its place or original provider failure is refused with its cause retained.
// Revalidate captures the complete extends settings by value, including nested
// exemption token lists; content observations require separate revalidation.
func (Vendored) ReadBase(app fs.FS, e *config.Extends, _ string) (BaseRead, error) {
	result := BaseRead{Provider: "vendored"}
	if e == nil || e.Name == "." || !fs.ValidPath(e.Name) || len(e.Name) > 1024 || strings.ContainsAny(e.Name, `\/:`) || strings.IndexFunc(e.Name, unicode.IsControl) >= 0 {
		return result, baseReadFailure(fs.ErrInvalid)
	}
	result.Revalidate = baseReadSettings(e)
	directory := VendorPath(e.Name)
	result.Info = BaseInfo{Name: e.Name, Repo: e.Repo, Commit: e.Commit, Vendored: directory}
	if app == nil {
		return result, baseReadFailure(fs.ErrInvalid)
	}
	info, err := readBaseStat(app, directory+"/"+config.File)
	if err != nil || info.IsDir() {
		result.Diagnostics = []diag.Diagnostic{notVendored(e)}
		if err == nil {
			err = fs.ErrInvalid
		}
		return result, baseReadFailure(err)
	}
	result.FS, err = fs.Sub(app, directory)
	if err != nil {
		return result, baseReadFailure(err)
	}
	return result, nil
}

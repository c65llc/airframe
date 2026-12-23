// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/readinputs"
)

// ReadInputs is the complete qualified observation set of one owned load.
// It describes optimistic source validation, not an atomic filesystem snapshot.
type ReadInputs struct {
	// Version identifies the source-observation contract.
	Version int `json:"version"`
	// Sources contains the sorted project and selected base roles.
	Sources []ReadSource `json:"sources"`
}

// ReadSource identifies one physical provider or explicit project alias.
type ReadSource struct {
	// ID is project or extends/<base>; it is never a host path.
	ID string `json:"id"`
	// Provider is the actual source mode, independently of its configured pin.
	Provider string `json:"provider"`
	// Root is relative to the selected provider; native bases start at repo root.
	Root string `json:"root"`
	// ProjectRoot is a vendored alias within the observed project provider.
	ProjectRoot string `json:"projectRoot,omitempty"`
	// Base is the independently configured base name.
	Base string `json:"base,omitempty"`
	// Commit is the configured pin, not a claim that local bytes match it.
	Commit string `json:"configuredCommit,omitempty"`
	// RepositoryDigest identifies the configured repository, not its contents.
	RepositoryDigest string `json:"repositoryDigest,omitempty"`
	// Observations are copied consumed reads; aliases use the project's reads.
	Observations []readinputs.Observation `json:"observations"`
}

// InputDiagnosticsError retains original findings when a read is incomplete.
// Its message directs callers to lint without exposing provider paths or text.
type InputDiagnosticsError struct {
	// Diagnostics contains the loader's original findings, including warnings.
	Diagnostics []diag.Diagnostic
}

func (*InputDiagnosticsError) Error() string {
	return "project inputs did not load completely; run airframe lint, fix the named diagnostics and retry"
}

type inputReadScope struct {
	source    ReadSource
	view      *readinputs.View
	selection BaseRead
	closer    io.Closer
}

type inputReadOwner struct {
	app    fs.FS
	source BaseSource
	scopes []*inputReadScope
	fault  error
}

var inputProviderName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func readInputIsNil(input any) bool {
	value := reflect.ValueOf(input)
	return !value.IsValid() || value.Kind() == reflect.Pointer && value.IsNil()
}

func readInputFailure(name, reason string, cause error) error {
	return &readinputs.Error{Path: name, Reason: reason, Cause: cause}
}

// Base selects through the owned app view, never through legacy Base.
func (owner *inputReadOwner) Base(e *config.Extends, directory string) (fs.FS, BaseInfo, []diag.Diagnostic) {
	app := owner.app
	reader, supported := owner.source.(BaseReader)
	if !supported || readInputIsNil(owner.source) {
		owner.fault = readInputFailure(config.File, "base provider has no read-only input capability", fs.ErrInvalid)
		return nil, BaseInfo{}, nil
	}
	selected, err := reader.ReadBase(app, e, directory)
	scope := &inputReadScope{selection: selected}
	if closer, ok := selected.FS.(io.Closer); ok && !readInputIsNil(selected.FS) {
		scope.closer = closer
	}
	owner.scopes = append(owner.scopes, scope)
	if readInputIsNil(selected.FS) || !inputProviderName.MatchString(selected.Provider) || selected.Revalidate == nil {
		err = errors.Join(err, fs.ErrInvalid)
	}
	if slices.ContainsFunc(selected.Diagnostics, func(d diag.Diagnostic) bool { return d.Severity == diag.Error }) {
		err = errors.Join(err, &InputDiagnosticsError{Diagnostics: slices.Clone(selected.Diagnostics)})
	}
	if err != nil {
		owner.fault = readInputFailure("extends/"+e.Name, "base provider refused complete read inputs", err)
		return nil, selected.Info, selected.Diagnostics
	}
	scope.source = ReadSource{ID: "extends/" + e.Name, Provider: selected.Provider, Root: ".", Base: e.Name,
		Commit: e.Commit, RepositoryDigest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(e.Repo)))}
	if selected.Info.Vendored != "" {
		scope.source.ProjectRoot = selected.Info.Vendored
		scope.source.Observations = []readinputs.Observation{}
		// The selected FS already delegates to the observed project view.
		// A second byte recorder would stream through its deliberately refused Open.
		return borrowedInputAlias{FS: selected.FS}, selected.Info, selected.Diagnostics
	}
	scope.view = readinputs.New(selected.FS)
	// The loader sees no closer: this owner holds the provider until final seal.
	return scope.view, selected.Info, selected.Diagnostics
}

// withObserved adds what the observers know to the error of a read that
// stopped early. The loader reports a failure that is absence among other
// causes as a missing file; only its observer still holds the rest.
func (owner *inputReadOwner) withObserved(err error) error {
	for _, scope := range owner.scopes {
		if scope.view == nil {
			continue
		}
		if _, observed := scope.view.Seal(); observed != nil && !errors.Is(err, observed) {
			err = errors.Join(err, observed)
		}
	}
	return err
}

type borrowedInputAlias struct{ fs.FS }

func (alias borrowedInputAlias) ReadFile(name string) ([]byte, error) {
	return fs.ReadFile(alias.FS, name)
}
func (alias borrowedInputAlias) ReadDir(name string) ([]fs.DirEntry, error) {
	return fs.ReadDir(alias.FS, name)
}
func (alias borrowedInputAlias) Stat(name string) (fs.FileInfo, error) {
	return fs.Stat(alias.FS, name)
}

// ReadWith loads borrowed fsys with read-only src selection, runs consume, then
// validates settings and seals all actual loader/report reads before closing
// owned bases. appDir is the known absolute app root, or empty. consume must only
// build an answer: publish it only after ReadWith succeeds and do not retain the
// Project or its borrowed FS. Nil consumers, unsupported/incomplete providers,
// error diagnostics, mutations and any read/validation/close failure return an
// empty result with original causes retained. Ordinary LoadWith is unchanged.
func ReadWith(fsys fs.FS, src BaseSource, appDir string, consume func(*Project, []diag.Diagnostic) error) (inputs ReadInputs, err error) {
	if consume == nil {
		return ReadInputs{}, readInputFailure(config.File, "read consumer is required", fs.ErrInvalid)
	}
	view := readinputs.New(fsys)
	owner := &inputReadOwner{app: view, source: src, scopes: []*inputReadScope{{source: ReadSource{ID: "project", Provider: "project", Root: "."}, view: view}}}
	defer func() {
		for _, scope := range slices.Backward(owner.scopes) {
			if scope.closer != nil {
				if closed := scope.closer.Close(); closed != nil {
					err = errors.Join(err, readInputFailure(config.File, "base provider could not close", closed))
				}
			}
		}
		if err != nil {
			inputs = ReadInputs{}
		}
	}()
	p, diagnostics, loaded := LoadWith(view, owner, appDir)
	err = errors.Join(loaded, owner.fault)
	if p == nil || slices.ContainsFunc(diagnostics, func(d diag.Diagnostic) bool { return d.Severity == diag.Error }) {
		err = errors.Join(err, &InputDiagnosticsError{Diagnostics: slices.Clone(diagnostics)})
	}
	if err != nil {
		return ReadInputs{}, owner.withObserved(err)
	}
	if consumed := consume(p, diagnostics); consumed != nil {
		return ReadInputs{}, owner.withObserved(consumed)
	}
	// Validation callbacks run before final source sealing, so any callback read
	// or provider-state change precedes the source observations being qualified.
	for _, scope := range owner.scopes {
		if scope.selection.Revalidate != nil {
			if changed := scope.selection.Revalidate(); changed != nil {
				return ReadInputs{}, readInputFailure(config.File, "base selection changed during the read", changed)
			}
		}
	}
	inputs = ReadInputs{Version: 1, Sources: []ReadSource{}}
	for _, scope := range owner.scopes {
		source := scope.source
		if scope.view != nil {
			snapshot, sealed := scope.view.Seal()
			if sealed != nil {
				return ReadInputs{}, sealed
			}
			source.Observations = snapshot.Observations
		}
		inputs.Sources = append(inputs.Sources, source)
	}
	slices.SortFunc(inputs.Sources, func(a, b ReadSource) int { return strings.Compare(a.ID, b.ID) })
	return inputs, nil
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ownedReadFiles struct {
	MemFS
	closes     int
	closeError error
}

func (f *ownedReadFiles) Open(name string) (fs.File, error) {
	if f.closes != 0 {
		return nil, fs.ErrClosed
	}
	return f.MemFS.Open(name)
}
func (f *ownedReadFiles) Close() error { f.closes++; return f.closeError }

type readonlyLoadSource struct {
	files      fs.FS
	failure    error
	validation error
	provider   string
	calls      int
	incomplete bool
}

func (*readonlyLoadSource) Base(*config.Extends, string) (fs.FS, BaseInfo, []diag.Diagnostic) {
	panic("a read-only request must never invoke legacy Base")
}
func (s *readonlyLoadSource) ReadBase(_ fs.FS, e *config.Extends, _ string) (BaseRead, error) {
	s.calls++
	check := baseReadSettings(e)
	result := BaseRead{FS: s.files, Info: BaseInfo{Name: e.Name, Repo: e.Repo, Commit: e.Commit}, Provider: s.provider,
		Revalidate: func() error { return errors.Join(check(), s.validation) }}
	if s.provider == "missing-validation" {
		result.Revalidate = nil
	}
	if s.incomplete {
		result.Diagnostics = []diag.Diagnostic{{Rule: "extends-unavailable", Severity: diag.Error, File: config.File, Message: "original provider diagnostic"}}
	}
	return result, s.failure
}

func TestReadWithHoldsBaseUntilAllReadsAndValidationFinish(t *testing.T) {
	files := &ownedReadFiles{MemFS: reefUI()}
	source := &readonlyLoadSource{files: files, provider: "git-tree"}
	called := false
	inputs, err := ReadWith(appOf(""), source, "", func(p *Project, diagnostics []diag.Diagnostic) error {
		called = true
		require.NotNil(t, p.Base)
		require.Empty(t, diagnostics)
		assert.Zero(t, files.closes)
		_, err := fs.ReadFile(p.FS, "optional-report-input")
		require.ErrorIs(t, err, fs.ErrNotExist)
		return nil
	})
	require.NoError(t, err)
	assert.True(t, called)
	assert.Equal(t, 1, source.calls)
	assert.Equal(t, 1, files.closes)
	require.Len(t, inputs.Sources, 2)
	assert.Equal(t, "extends/reef-ui", inputs.Sources[0].ID)
	assert.Equal(t, "git-tree", inputs.Sources[0].Provider)
	assert.Equal(t, ".", inputs.Sources[0].Root)
	assert.NotEmpty(t, inputs.Sources[0].Observations)
	assert.Equal(t, "project", inputs.Sources[1].ID)
	found := false
	for _, observation := range inputs.Sources[1].Observations {
		if observation.Path == "optional-report-input" && observation.Kind == "missing" {
			found = true
		}
	}
	assert.True(t, found)
}

func TestReadWithRetainsSelectionConsumerValidationAndCloseCauses(t *testing.T) {
	original := errors.New("original provider failure")
	closeFailure := errors.New("original close failure")
	for _, stage := range []string{"selection", "consumer", "validation"} {
		t.Run(stage, func(t *testing.T) {
			files := &ownedReadFiles{MemFS: reefUI(), closeError: closeFailure}
			source := &readonlyLoadSource{files: files, provider: "git-tree"}
			if stage == "selection" {
				source.failure = original
			}
			if stage == "validation" {
				source.validation = original
			}
			called := false
			inputs, err := ReadWith(appOf(""), source, "", func(*Project, []diag.Diagnostic) error {
				called = true
				if stage == "consumer" {
					return original
				}
				return nil
			})
			require.ErrorIs(t, err, original)
			require.ErrorIs(t, err, closeFailure)
			assert.Equal(t, stage != "selection", called)
			assert.Equal(t, 1, files.closes)
			assert.Equal(t, ReadInputs{}, inputs)
		})
	}
}

func TestReadWithRefusesIncompleteOrUnsupportedProviders(t *testing.T) {
	for _, mode := range []string{"missing files", "invalid identity", "diagnostic", "missing validation", "typed nil files"} {
		t.Run(mode, func(t *testing.T) {
			files := &ownedReadFiles{MemFS: reefUI()}
			source := &readonlyLoadSource{files: files, provider: "git-tree"}
			if mode == "missing files" {
				source.files = nil
			}
			if mode == "typed nil files" {
				var missing *ownedReadFiles
				source.files = missing
			}
			if mode == "invalid identity" {
				source.provider = "bad/provider"
			}
			if mode == "missing validation" {
				source.provider = "missing-validation"
			}
			if mode == "diagnostic" {
				source.incomplete = true
			}
			inputs, err := ReadWith(appOf(""), source, "", func(*Project, []diag.Diagnostic) error {
				t.Fatal("incomplete provider cannot produce an answer")
				return nil
			})
			require.Error(t, err)
			assert.Equal(t, ReadInputs{}, inputs)
			expectedCloses := 1
			if mode == "missing files" || mode == "typed nil files" {
				expectedCloses = 0
			}
			assert.Equal(t, expectedCloses, files.closes)
		})
	}
	var typedNil *readonlyLoadSource
	for _, source := range []BaseSource{nil, typedNil, memSource{fsys: reefUI()}} {
		_, err := ReadWith(appOf(""), source, "", func(*Project, []diag.Diagnostic) error { t.Fatal("unsupported provider cannot answer"); return nil })
		require.ErrorIs(t, err, fs.ErrInvalid)
	}
}

func TestReadWithRefusesLateSourceAndSettingsChanges(t *testing.T) {
	for _, change := range []string{"app bytes", "base bytes", "directory", "settings"} {
		t.Run(change, func(t *testing.T) {
			app := appOf("")
			files := &ownedReadFiles{MemFS: reefUI()}
			source := &readonlyLoadSource{files: files, provider: "git-tree"}
			inputs, err := ReadWith(app, source, "", func(p *Project, _ []diag.Diagnostic) error {
				switch change {
				case "app bytes":
					app["design-system/app.tokens.json"] = "{}"
				case "base bytes":
					files.MemFS["design-system/tokens/primitive.tokens.json"] = "{}"
				case "directory":
					files.MemFS["design-system/tokens/new.tokens.json"] = "{}"
				case "settings":
					p.Config.Extends.Commit = strings.Repeat("0", 40)
				}
				return nil
			})
			require.Error(t, err)
			assert.Equal(t, ReadInputs{}, inputs)
			assert.Equal(t, 1, files.closes)
		})
	}
}

func TestReadWithVendoredAliasKeepsAppBorrowed(t *testing.T) {
	app := &ownedReadFiles{MemFS: vendored(appOf(""), reefUI())}
	inputs, err := ReadWith(app, Vendored{}, "", func(p *Project, _ []diag.Diagnostic) error {
		require.NotNil(t, p.Base)
		return nil
	})
	require.NoError(t, err)
	assert.Zero(t, app.closes)
	require.Len(t, inputs.Sources, 2)
	alias := inputs.Sources[0]
	assert.Equal(t, "vendored", alias.Provider)
	assert.Equal(t, VendorPath("reef-ui"), alias.ProjectRoot)
	assert.Empty(t, alias.Observations)
	assert.NotEmpty(t, inputs.Sources[1].Observations)
}

func TestReadWithRefusesMissingConsumerAndInvalidProject(t *testing.T) {
	_, err := ReadWith(MemFS{}, nil, "", nil)
	require.ErrorIs(t, err, fs.ErrInvalid)
	_, err = ReadWith(MemFS{}, nil, "", func(*Project, []diag.Diagnostic) error { t.Fatal("invalid project cannot answer"); return nil })
	require.Error(t, err)
	var findings *InputDiagnosticsError
	require.ErrorAs(t, err, &findings)
	assert.Contains(t, err.Error(), "run airframe lint")
	require.Len(t, findings.Diagnostics, 1)
	assert.Equal(t, "config-missing", findings.Diagnostics[0].Rule)
}

func TestReadWithCloseFailureDiscardsAnOtherwiseCompleteAnswer(t *testing.T) {
	original := errors.New("close failed after a complete answer")
	files := &ownedReadFiles{MemFS: reefUI(), closeError: original}
	source := &readonlyLoadSource{files: files, provider: "git-tree"}
	called := false
	result, err := ReadWith(appOf(""), source, "", func(*Project, []diag.Diagnostic) error { called = true; return nil })
	assert.True(t, called)
	require.ErrorIs(t, err, original)
	assert.Equal(t, ReadInputs{}, result)
	assert.Equal(t, 1, files.closes)
}

func TestReadWithNoBaseDoesNotRequireAProviderOrOwnTheApp(t *testing.T) {
	app := &ownedReadFiles{MemFS: MemFS{"airframe.yaml": cfg, "design-system/a.tokens.json": tokA}}
	result, err := ReadWith(app, nil, "", func(p *Project, diagnostics []diag.Diagnostic) error {
		require.NotNil(t, p.Tokens)
		require.Empty(t, diagnostics)
		return nil
	})
	require.NoError(t, err)
	require.Len(t, result.Sources, 1)
	assert.Equal(t, "project", result.Sources[0].ID)
	assert.Zero(t, app.closes)
}

type failingReadLoadFS struct{ cause error }

func (f failingReadLoadFS) Open(string) (fs.File, error) { return nil, f.cause }

func TestReadWithRetainsOriginalAppReadFailure(t *testing.T) {
	original := errors.New("original app read failure")
	result, err := ReadWith(failingReadLoadFS{cause: original}, nil, "", func(*Project, []diag.Diagnostic) error { t.Fatal("failed app cannot answer"); return nil })
	require.ErrorIs(t, err, original)
	assert.Equal(t, ReadInputs{}, result)
}

func TestReadWithRetainsACauseTheLoaderReportsAsAbsence(t *testing.T) {
	original := errors.New("original close failure")
	_, err := ReadWith(failingReadLoadFS{cause: errors.Join(fs.ErrNotExist, original)}, nil, "", func(*Project, []diag.Diagnostic) error {
		t.Fatal("failed app cannot answer")
		return nil
	})
	require.ErrorIs(t, err, original)
	var findings *InputDiagnosticsError
	require.ErrorAs(t, err, &findings)
	assert.Equal(t, "config-missing", findings.Diagnostics[0].Rule)
}

func TestReadWithRetainsAnObserverFailureBesideTheConsumers(t *testing.T) {
	consumer := errors.New("consumer failure")
	app := MemFS{"airframe.yaml": cfg, "design-system/a.tokens.json": tokA}
	_, err := ReadWith(app, nil, "", func(p *Project, _ []diag.Diagnostic) error {
		_, opened := p.FS.Open("airframe.yaml")
		require.Error(t, opened)
		return consumer
	})
	require.ErrorIs(t, err, consumer)
	require.ErrorIs(t, err, fs.ErrInvalid)
}

func TestReadWithRefusesPartialProjectWithStaleVendoredCopy(t *testing.T) {
	app := vendored(appOf(""), reefUI())
	app[LockFile] = "{}"
	ordinary, diagnostics, err := LoadWith(app, Vendored{}, "")
	require.NoError(t, err)
	require.NotNil(t, ordinary, "legacy loading still returns its partial project")
	require.Contains(t, rules(diagnostics), "extends-vendor-stale")
	result, err := ReadWith(app, Vendored{}, "", func(*Project, []diag.Diagnostic) error {
		t.Fatal("stale vendored copy cannot produce provenance")
		return nil
	})
	require.Error(t, err)
	var findings *InputDiagnosticsError
	require.ErrorAs(t, err, &findings)
	assert.Contains(t, rules(findings.Diagnostics), "extends-vendor-stale")
	assert.Equal(t, ReadInputs{}, result)
}

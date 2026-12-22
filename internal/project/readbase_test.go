// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"errors"
	"github.com/c65llc/airframe/internal/config"
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestReadBaseVendoredPreservesSelectionWithoutChangingLegacyProvider(t *testing.T) {
	var reader BaseReader = Vendored{}
	e := &config.Extends{Name: "suite", Repo: "configured-repo", Commit: "pin", Path: "base/path"}
	app := fstest.MapFS{VendorPath("suite") + "/airframe.yaml": &fstest.MapFile{Data: []byte("version: 1\n")}}
	selected, err := reader.ReadBase(app, e, "")
	if err != nil {
		t.Fatal(err)
	}
	if selected.Provider != "vendored" || selected.Info.Vendored != VendorPath("suite") || selected.Info.Commit != "pin" {
		t.Fatalf("wrong source: %#v", selected.Info)
	}
	data, err := fs.ReadFile(selected.FS, "airframe.yaml")
	if err != nil || string(data) != "version: 1\n" {
		t.Fatalf("wrong bytes %q: %v", data, err)
	}
	if err := selected.Revalidate(); err != nil {
		t.Fatal(err)
	}
	e.Commit = "changed"
	if err := selected.Revalidate(); err == nil {
		t.Fatal("changed settings accepted")
	}
	legacy, _, ds := (Vendored{}).BaseIn(app, &config.Extends{Name: "suite"}, "")
	if legacy == nil || len(ds) != 0 {
		t.Fatal("legacy behavior changed")
	}
}

type refusedBaseStat struct{ cause error }

func (f refusedBaseStat) Open(string) (fs.File, error) { return nil, f.cause }

func TestReadBaseRetainsOriginalFailureAndRejectsUnsupportedOrInvalidInputs(t *testing.T) {
	cause := errors.New("original provider refusal")
	_, err := (Vendored{}).ReadBase(refusedBaseStat{cause}, &config.Extends{Name: "suite"}, "")
	if !errors.Is(err, cause) {
		t.Fatalf("lost original cause: %v", err)
	}
	for _, e := range []*config.Extends{nil, {Name: "../outside"}, {Name: "."}, {Name: "a/b"}} {
		if _, err := (Vendored{}).ReadBase(fstest.MapFS{}, e, ""); err == nil {
			t.Fatal("invalid selection accepted")
		}
	}
	selected, err := (Unsupported{}).ReadBase(fstest.MapFS{}, &config.Extends{Name: "suite"}, "")
	if err == nil || selected.FS != nil || len(selected.Diagnostics) != 1 {
		t.Fatal("unsupported selection accepted")
	}
	_, err = (Vendored{}).ReadBase(fstest.MapFS{}, &config.Extends{Name: "suite"}, "")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing cause lost: %v", err)
	}
}

func TestReadBaseRevalidatesNestedSettingsAndRejectsNonFileConfig(t *testing.T) {
	e := &config.Extends{Name: "suite", Overrides: []config.Override{{Token: "surface", Reason: "original"}}, Exempt: []config.Exempt{{Invariant: "contrast", Tokens: []string{"ink"}, Reason: "original"}}}
	app := fstest.MapFS{VendorPath("suite") + "/airframe.yaml": &fstest.MapFile{Data: []byte("version: 1\n")}}
	selected, err := (Vendored{}).ReadBase(app, e, "")
	if err != nil {
		t.Fatal(err)
	}
	e.Exempt[0].Tokens[0] = "changed"
	if selected.Revalidate() == nil {
		t.Fatal("nested mutation accepted")
	}
	e.Exempt[0].Tokens[0] = "ink"
	e.Overrides[0].Reason = "changed"
	if selected.Revalidate() == nil {
		t.Fatal("override mutation accepted")
	}
	e.Overrides[0].Reason = "original"
	if err := selected.Revalidate(); err != nil {
		t.Fatal(err)
	}
	directory := fstest.MapFS{VendorPath("suite") + "/airframe.yaml": &fstest.MapFile{Mode: fs.ModeDir}}
	if _, err := (Vendored{}).ReadBase(directory, e, ""); !errors.Is(err, fs.ErrInvalid) {
		t.Fatalf("directory accepted: %v", err)
	}
	if _, err := (Vendored{}).ReadBase(nil, e, ""); err == nil {
		t.Fatal("nil app accepted")
	}
	if _, err := (Unsupported{}).ReadBase(nil, nil, ""); err == nil {
		t.Fatal("nil unsupported selection accepted")
	}
}

type ownedReadBase struct {
	fstest.MapFS
	closed bool
}

func (f *ownedReadBase) Close() error { f.closed = true; return nil }

type refusedBaseSub struct {
	fstest.MapFS
	owned *ownedReadBase
	cause error
}

func (f refusedBaseSub) Sub(string) (fs.FS, error) { return f.owned, f.cause }

func TestReadBaseRetainsReturnedResourceOwnershipWithOriginalSubFailure(t *testing.T) {
	cause := errors.New("original sub-provider failure")
	owned := &ownedReadBase{}
	app := refusedBaseSub{MapFS: fstest.MapFS{VendorPath("suite") + "/airframe.yaml": &fstest.MapFile{Data: []byte("version: 1\n")}}, owned: owned, cause: cause}
	selected, err := (Vendored{}).ReadBase(app, &config.Extends{Name: "suite"}, "")
	if !errors.Is(err, cause) || selected.FS != owned {
		t.Fatalf("ownership/cause lost: %v", err)
	}
	if err := owned.Close(); err != nil || !owned.closed {
		t.Fatal("returned scope not closed")
	}
}

type readBaseFileFailure struct {
	fs.File
	statFailure  error
	closeFailure error
	closed       bool
}

func (f *readBaseFileFailure) Stat() (fs.FileInfo, error) {
	if f.statFailure != nil {
		return nil, f.statFailure
	}
	return f.File.Stat()
}
func (f *readBaseFileFailure) Close() error {
	f.closed = true
	return errors.Join(f.File.Close(), f.closeFailure)
}

type readBaseFileFS struct{ file *readBaseFileFailure }

func (f readBaseFileFS) Open(string) (fs.File, error) { return f.file, nil }

func TestReadBaseRetainsCloseFailureBesideAnyStatFailure(t *testing.T) {
	for _, statFailure := range []error{nil, fs.ErrNotExist} {
		original, err := (fstest.MapFS{"config": &fstest.MapFile{Data: []byte("version: 1\n")}}).Open("config")
		if err != nil {
			t.Fatal(err)
		}
		closeFailure := errors.New("original close failure")
		file := &readBaseFileFailure{File: original, statFailure: statFailure, closeFailure: closeFailure}
		selected, err := (Vendored{}).ReadBase(readBaseFileFS{file}, &config.Extends{Name: "suite"}, "")
		if !file.closed || selected.FS != nil || !errors.Is(err, closeFailure) {
			t.Fatalf("close cause/resource lost: %v", err)
		}
		if statFailure != nil && !errors.Is(err, statFailure) {
			t.Fatalf("stat cause lost: %v", err)
		}
	}
}

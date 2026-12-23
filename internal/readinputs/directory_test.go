// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package readinputs_test

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/readinputs"
)

type directoryFailureFS struct {
	fs.FS
	readCause, closeCause *error
	closes                *int
}

func (f directoryFailureFS) Open(name string) (fs.File, error) {
	file, err := f.FS.Open(name)
	if err != nil {
		return nil, err
	}
	return directoryFailureFile{File: file, readCause: f.readCause, closeCause: f.closeCause, closes: f.closes}, nil
}

type directoryFailureFile struct {
	fs.File
	readCause, closeCause *error
	closes                *int
}

func (f directoryFailureFile) ReadDir(count int) ([]fs.DirEntry, error) {
	if *f.readCause != nil {
		return nil, *f.readCause
	}
	return f.File.(fs.ReadDirFile).ReadDir(count)
}

func (f directoryFailureFile) Close() error {
	*f.closes++
	return errors.Join(f.File.Close(), *f.closeCause)
}

func TestDirectoryFallbackRetainsReadAndCloseFailures(t *testing.T) {
	closeCause := errors.New("directory close refused")
	for _, readCause := range []error{nil, errors.New("directory read refused"), fs.ErrNotExist} {
		t.Run("read-"+errorName(readCause), func(t *testing.T) {
			closes := 0
			view := readinputs.New(directoryFailureFS{FS: fstest.MapFS{"record.md": {Data: []byte("record")}}, readCause: &readCause, closeCause: &closeCause, closes: &closes})
			_, err := fs.ReadDir(view, ".")
			require.ErrorIs(t, err, closeCause)
			if readCause != nil {
				assert.ErrorIs(t, err, readCause)
			}
			assert.Equal(t, 1, closes)
			snapshot, err := view.Seal()
			require.ErrorIs(t, err, closeCause)
			assert.Empty(t, snapshot.Observations)
		})
	}
}

func errorName(err error) string {
	if err == nil {
		return "success"
	}
	return err.Error()
}

func TestDirectoryFallbackClosesAndRejectsRevalidationCloseFailure(t *testing.T) {
	var readCause, closeCause error
	closes := 0
	view := readinputs.New(directoryFailureFS{FS: fstest.MapFS{"record.md": {Data: []byte("record")}}, readCause: &readCause, closeCause: &closeCause, closes: &closes})
	entries, err := fs.ReadDir(view, ".")
	require.NoError(t, err)
	require.Len(t, entries, 1)
	_, err = view.Seal()
	require.NoError(t, err)
	assert.Equal(t, 2, closes)
	closeCause = errors.New("directory revalidation close refused")
	snapshot, err := view.Seal()
	require.ErrorIs(t, err, closeCause)
	assert.Equal(t, 3, closes)
	assert.Empty(t, snapshot.Observations)
}

type fileOnlyFS struct {
	fs.FS
	closeCause error
	closes     *int
}
type fileOnly struct {
	fs.File
	closeCause error
	closes     *int
}

func (f fileOnlyFS) Open(name string) (fs.File, error) {
	file, err := f.FS.Open(name)
	if err != nil {
		return nil, err
	}
	return fileOnly{File: file, closeCause: f.closeCause, closes: f.closes}, nil
}
func (f fileOnly) Close() error { *f.closes++; return errors.Join(f.File.Close(), f.closeCause) }

func TestDirectoryFallbackWithoutReadDirStillRetainsCloseFailure(t *testing.T) {
	cause := errors.New("unsupported directory close refused")
	closes := 0
	view := readinputs.New(fileOnlyFS{FS: fstest.MapFS{"record.md": {Data: []byte("record")}}, closeCause: cause, closes: &closes})
	_, err := fs.ReadDir(view, ".")
	require.ErrorIs(t, err, cause)
	assert.ErrorIs(t, err, fs.ErrInvalid)
	assert.Equal(t, 1, closes)
	_, err = view.Seal()
	require.ErrorIs(t, err, cause)
}

type followingLinkFS struct {
	fs.FS
	target    fs.FileInfo
	cause     error
	statCalls *int
}

func (f followingLinkFS) Stat(string) (fs.FileInfo, error) { *f.statCalls++; return f.target, f.cause }

func TestSymbolicEntryInfoRefusesInsteadOfFollowingItsTarget(t *testing.T) {
	files := fstest.MapFS{"link": {Mode: fs.ModeSymlink, Data: []byte("target")}, "target": {Data: []byte("target bytes")}}
	target, err := fs.Stat(files, "target")
	require.NoError(t, err)
	for _, cause := range []error{nil, fs.ErrNotExist} {
		t.Run(errorName(cause), func(t *testing.T) {
			statCalls := 0
			view := readinputs.New(followingLinkFS{FS: files, target: target, cause: cause, statCalls: &statCalls})
			entries, err := fs.ReadDir(view, ".")
			require.NoError(t, err)
			require.Len(t, entries, 2)
			assert.Equal(t, fs.ModeSymlink, entries[0].Type())
			_, err = entries[0].Info()
			require.ErrorIs(t, err, fs.ErrInvalid)
			assert.Zero(t, statCalls, "entry metadata must not follow the target")
			_, err = view.Seal()
			require.ErrorIs(t, err, fs.ErrInvalid)
		})
	}
}

type boundedDirectorySource struct {
	total          int
	requests       []int
	unbounded      int
	closes         int
	emptyBatch     bool
	oversizedBatch bool
	readCause      error
	closeCause     error
}

func (s *boundedDirectorySource) Open(string) (fs.File, error) {
	file, err := (fstest.MapFS{"source": {Mode: fs.ModeDir}}).Open("source")
	return &boundedDirectoryFile{File: file, source: s}, err
}
func (s *boundedDirectorySource) ReadDir(string) ([]fs.DirEntry, error) {
	s.unbounded++
	return nil, errors.New("unbounded ReadDirFS must not be invoked")
}

type boundedDirectoryFile struct {
	fs.File
	source   *boundedDirectorySource
	position int
}

func (f *boundedDirectoryFile) ReadDir(count int) ([]fs.DirEntry, error) {
	f.source.requests = append(f.source.requests, count)
	if f.source.emptyBatch {
		return nil, nil
	}
	if f.source.oversizedBatch {
		count++
	}
	if count <= 0 {
		return nil, errors.New("unbounded ReadDirFile must not be invoked")
	}
	entries := []fs.DirEntry{}
	for range min(count, f.source.total-f.position) {
		entries = append(entries, boundedDirectoryEntry{name: fmt.Sprintf("entry-%08d", f.position)})
		f.position++
	}
	if f.source.readCause != nil {
		return entries, f.source.readCause
	}
	if f.position == f.source.total {
		return entries, io.EOF
	}
	return entries, nil
}
func (f *boundedDirectoryFile) Close() error {
	f.source.closes++
	return errors.Join(f.File.Close(), f.source.closeCause)
}

type boundedDirectoryEntry struct{ name string }

func (e boundedDirectoryEntry) Name() string               { return e.name }
func (e boundedDirectoryEntry) Type() fs.FileMode          { return 0 }
func (e boundedDirectoryEntry) IsDir() bool                { return false }
func (e boundedDirectoryEntry) Info() (fs.FileInfo, error) { return nil, fs.ErrInvalid }

func TestDirectoryBudgetBoundsEnumerationBeforeListingAllocation(t *testing.T) {
	source := &boundedDirectorySource{total: 1_000_000_000}
	view := readinputs.New(source)
	entries, err := view.ReadDir("source")
	require.ErrorContains(t, err, "entry limit")
	assert.Empty(t, entries)
	assert.Zero(t, source.unbounded)
	assert.Equal(t, []int{16385}, source.requests)
	assert.Equal(t, 1, source.closes)
	_, err = view.Seal()
	require.Error(t, err)
}

func TestDirectoryRevalidationStopsAtPreviousMembershipPlusOne(t *testing.T) {
	source := &boundedDirectorySource{total: 2}
	view := readinputs.New(source)
	entries, err := view.ReadDir("source")
	require.NoError(t, err)
	require.Len(t, entries, 2)
	source.total = 1_000_000_000
	_, err = view.Seal()
	require.ErrorContains(t, err, "changed")
	assert.Zero(t, source.unbounded)
	assert.Equal(t, 3, source.requests[len(source.requests)-1])
	assert.Equal(t, 2, source.closes)
}

func TestDirectoryRemainingBudgetBoundsTheNextDiscovery(t *testing.T) {
	source := &boundedDirectorySource{total: 8193}
	view := readinputs.New(source)
	_, err := view.ReadDir("first")
	require.NoError(t, err)
	source.total = 1_000_000_000
	entries, err := view.ReadDir("second")
	require.ErrorContains(t, err, "entry limit")
	assert.Empty(t, entries)
	assert.Equal(t, 8192, source.requests[len(source.requests)-1])
	assert.Equal(t, 2, source.closes)
}

func TestDirectoryEmptyBatchesCannotSpinAndCleanupCauseSurvives(t *testing.T) {
	original := errors.New("directory close failed")
	source := &boundedDirectorySource{total: 1, emptyBatch: true, closeCause: original}
	view := readinputs.New(source)
	_, err := view.ReadDir("source")
	require.ErrorIs(t, err, io.ErrNoProgress)
	require.ErrorIs(t, err, original)
	assert.Len(t, source.requests, 1)
	assert.Equal(t, 1, source.closes)
}

func TestDirectoryProviderCannotOverproduceOrHideReadAndCloseCauses(t *testing.T) {
	readCause := errors.New("directory read failed")
	closeCause := errors.New("directory close failed")
	source := &boundedDirectorySource{total: 1_000_000_000, oversizedBatch: true, readCause: readCause, closeCause: closeCause}
	view := readinputs.New(source)
	entries, err := view.ReadDir("source")
	require.ErrorIs(t, err, readCause)
	require.ErrorIs(t, err, closeCause)
	assert.Empty(t, entries)
	assert.Equal(t, 1, source.closes)
	_, err = view.Seal()
	require.ErrorIs(t, err, readCause)
	require.ErrorIs(t, err, closeCause)
}

func TestDirectoryObservationLimitRefusesAnotherDiscovery(t *testing.T) {
	files := fstest.MapFS{}
	for index := range 4096 {
		files[fmt.Sprintf("records/%d", index)] = &fstest.MapFile{}
	}
	view := readinputs.New(files)
	for index := range 4096 {
		_, err := view.Stat(fmt.Sprintf("records/%d", index))
		require.NoError(t, err)
	}
	entries, err := view.ReadDir("records")
	require.ErrorContains(t, err, "observation")
	assert.Nil(t, entries)
	_, err = view.Seal()
	require.Error(t, err)
}

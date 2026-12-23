// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package readinputs_test

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/c65llc/airframe/internal/readinputs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSubtreeMetadataAndReadsStayOnTheOriginalView(t *testing.T) {
	files := fstest.MapFS{"source/nested/file": {Data: []byte("source bytes")}}
	view := readinputs.New(files)
	subtree, err := fs.Sub(view, "source")
	require.NoError(t, err)
	info, err := fs.Stat(subtree, "nested/file")
	require.NoError(t, err)
	assert.Equal(t, int64(12), info.Size())
	nested, err := fs.Sub(subtree, "nested")
	require.NoError(t, err)
	data, err := fs.ReadFile(nested, "file")
	require.NoError(t, err)
	assert.Equal(t, "source bytes", string(data))
	entries, err := fs.ReadDir(nested, ".")
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "file", entries[0].Name())
	snapshot, err := view.Seal()
	require.NoError(t, err)
	assert.Len(t, snapshot.Observations, 3)
	for _, observation := range snapshot.Observations {
		assert.Contains(t, observation.Path, "source/nested")
	}
	files["source/nested/file"].Data = []byte("changed")
	_, err = view.Seal()
	require.Error(t, err)
}

func TestSubtreeRootAndInvalidOperationsCannotEscapeTracking(t *testing.T) {
	for _, operation := range []string{"root", "invalid sub", "invalid read", "invalid directory", "invalid stat", "invalid open", "streaming"} {
		t.Run(operation, func(t *testing.T) {
			view := readinputs.New(fstest.MapFS{"source/file": {Data: []byte("bytes")}})
			root, err := fs.Sub(view, ".")
			require.NoError(t, err)
			assert.Same(t, view, root)
			direct, err := view.Sub(".")
			require.NoError(t, err)
			assert.Same(t, view, direct)
			subtree, err := fs.Sub(view, "source")
			require.NoError(t, err)
			switch operation {
			case "root":
				_, err = fs.ReadFile(subtree, "file")
			case "invalid sub":
				_, err = subtree.(fs.SubFS).Sub("../escape")
			case "invalid read":
				_, err = fs.ReadFile(subtree, "../escape")
			case "invalid directory":
				_, err = fs.ReadDir(subtree, "../escape")
			case "invalid stat":
				_, err = fs.Stat(subtree, "../escape")
			case "invalid open":
				_, err = subtree.Open("../escape")
			case "streaming":
				_, err = subtree.Open("file")
			}
			if operation == "root" {
				require.NoError(t, err)
				_, err = view.Seal()
				require.NoError(t, err)
			} else {
				require.Error(t, err)
				_, err = view.Seal()
				require.Error(t, err)
			}
		})
	}
	view := readinputs.New(nil)
	_, err := fs.Sub(view, "source")
	require.Error(t, err)
}

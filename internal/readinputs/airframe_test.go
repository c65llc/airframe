// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package readinputs_test

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/readinputs"
	"github.com/c65llc/airframe/internal/report"
)

func airframeConsumerFixture(t *testing.T) fstest.MapFS {
	t.Helper()
	source := os.DirFS(filepath.Join("..", "..", "testdata", "consumers"))
	files := fstest.MapFS{}
	require.NoError(t, fs.WalkDir(source, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		data, err := fs.ReadFile(source, name)
		if err == nil {
			files[name] = &fstest.MapFile{Data: data}
		}
		return err
	}))
	return files
}

func TestAirframeProjectAndNativeConsumerReadsShareOneView(t *testing.T) {
	for _, mutation := range []string{"none", "token bytes", "native bytes", "new Swift consumer", "new Kotlin consumer"} {
		t.Run(mutation, func(t *testing.T) {
			files := airframeConsumerFixture(t)
			view := readinputs.New(files)
			loaded, _, err := project.LoadWith(view, project.Unsupported{}, "")
			require.NoError(t, err)
			require.NotNil(t, loaded)
			require.NotNil(t, loaded.Components["button"])
			component, err := report.DescribeComponent(loaded, loaded.Components["button"])
			require.NoError(t, err)
			assert.NotEmpty(t, component.Consumers["apple"])
			assert.NotEmpty(t, component.Consumers["android"])
			snapshot, err := view.Seal()
			require.NoError(t, err)
			captured := map[string]bool{}
			for _, observation := range snapshot.Observations {
				if observation.Kind == "file" {
					captured[observation.Path] = true
				}
			}
			for name := range loaded.Sources {
				assert.True(t, captured[name], "loaded project source %s is in the same read set", name)
			}
			for _, name := range []string{"apple/Sources/ButtonStyle.swift", "android/src/button/Button.kt"} {
				assert.True(t, captured[name], "native consumer %s is in the same read set", name)
			}
			switch mutation {
			case "token bytes":
				files["design-system/tokens/semantic.tokens.json"].Data = []byte("{}")
			case "native bytes":
				files["android/src/button/Button.kt"].Data = []byte("// changed consumed source")
			case "new Swift consumer":
				files[path.Join("apple", "Sources", "Added.swift")] = &fstest.MapFile{Data: []byte("// newly discovered consumer")}
			case "new Kotlin consumer":
				files[path.Join("android", "src", "button", "Added.kt")] = &fstest.MapFile{Data: []byte("// newly discovered consumer")}
			}
			_, err = view.Seal()
			if mutation == "none" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

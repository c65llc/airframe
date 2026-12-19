// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const versionNativeBody = `{"base":{"$type":"number","$value":1},"$extensions":{"com.figma.modeName":"Value"}}`

func versionDraft(t *testing.T, files fs.FS, inputs ...string) *importer.FigmaValueDraft {
	t.Helper()
	_, before := draftProject(t, `{}`)
	draft, err := importer.PlanFigmaValues(files, before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, inputs...)
	require.NoError(t, err)
	return draft
}

func TestFigmaInputVersionSealsExactNativeBytesAndPaths(t *testing.T) {
	files := project.MemFS{"Tokens/Value.json": versionNativeBody}
	draft := versionDraft(t, files, ".")
	version := draft.InputVersion()
	assert.Regexp(t, `^sha256:[0-9a-f]{64}$`, version)
	assert.Equal(t, version, versionDraft(t, files, ".").InputVersion())
	draft.Mappings[0].Variable = "mutated"
	draft.Edits[0].Set["$value"] = json.RawMessage("99")
	assert.Equal(t, version, draft.InputVersion())
	files["README.txt"] = "ignored"
	assert.Equal(t, version, versionDraft(t, files, ".").InputVersion())
	for _, body := range []string{
		"  " + versionNativeBody + "\n",
		`{"base":{"$type":"number","$value":1,"$extensions":{"other.tool":{"note":"changed"}}},"$extensions":{"com.figma.modeName":"Value"}}`,
		`{"base":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`,
	} {
		assert.NotEqual(t, version, versionDraft(t, project.MemFS{"Tokens/Value.json": body}, ".").InputVersion())
	}
	assert.NotEqual(t, version, versionDraft(t, project.MemFS{"nested/Tokens/Value.json": versionNativeBody}, ".").InputVersion())
	files["Other/Value.json"] = `{"other":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`
	assert.NotEqual(t, version, versionDraft(t, files, ".").InputVersion())
	assert.Empty(t, ((*importer.FigmaValueDraft)(nil)).InputVersion())
	assert.Empty(t, (&importer.FigmaValueDraft{}).InputVersion())
}

func TestFigmaInputVersionIgnoresInputSelectionOrdering(t *testing.T) {
	files := os.DirFS("testdata/figma-designer")
	first := versionDraft(t, files, "Appearance/light.tokens.json", "Appearance/dark.tokens.json")
	second := versionDraft(t, files, "Appearance/dark.tokens.json", "Appearance/light.tokens.json")
	assert.Equal(t, first.InputVersion(), second.InputVersion())
}

type changingNativeInput struct {
	files   project.MemFS
	changed bool
}

func (f *changingNativeInput) Open(name string) (fs.File, error) {
	file, err := f.files.Open(name)
	if err != nil {
		return nil, err
	}
	if name != "Tokens/Value.json" {
		return file, nil
	}
	return &changingNativeFile{File: file, afterRead: func() {
		if !f.changed {
			f.changed = true
			f.files[name] = `{"base":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`
		}
	}}, nil
}

type changingNativeFile struct {
	fs.File
	didRead   bool
	afterRead func()
}

func (f *changingNativeFile) Read(data []byte) (int, error) {
	n, err := f.File.Read(data)
	f.didRead = f.didRead || n > 0
	return n, err
}
func (f *changingNativeFile) Close() error {
	err := f.File.Close()
	if f.didRead {
		f.afterRead()
	}
	return err
}

func TestFigmaInputVersionUsesConsumedBytesWhenFileChangesAfterRead(t *testing.T) {
	original := versionDraft(t, project.MemFS{"Tokens/Value.json": versionNativeBody}, ".").InputVersion()
	changing := &changingNativeInput{files: project.MemFS{"Tokens/Value.json": versionNativeBody}}
	captured := versionDraft(t, changing, ".")
	require.True(t, changing.changed)
	assert.Equal(t, original, captured.InputVersion())
	assert.NotEqual(t, original, versionDraft(t, changing.files, ".").InputVersion())
}

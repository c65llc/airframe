// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const nativeFigmaMode = `{
 "$extensions":{"com.figma.modeName":"light"},
 "button":{"$type":"color","surface":{
  "$value":{"colorSpace":"srgb","components":[1,1,1],"alpha":1},
  "$description":"Button surface.",
  "$extensions":{
   "com.figma.variableId":"VariableID:1:2",
   "com.figma.aliasData":{"targetVariableName":"gray/white","targetVariableSetName":"Primitives","targetVariableId":"VariableID:example/-1:-1"},
   "com.figma.scopes":["FRAME_FILL","SHAPE_FILL"],
   "com.figma.codeSyntax":{"WEB":"var(--button-surface)"},
   "com.figma.hiddenFromPublishing":true
  }
 }},
 "radius":{"$type":"number","$value":6},
 "radius-copy":{"$type":"number","$value":"{radius}"},
 "flag":{"$type":"boolean","$value":true}
}`

func TestFigmaReaderNativeRecords(t *testing.T) {
	source := fstest.MapFS{"exports/Tokens/light.tokens.json": {Data: []byte(nativeFigmaMode)}, "exports/IMPORT.md": {Data: []byte("notes")}}
	doc, err := readFigma(source, "exports")
	require.NoError(t, err)
	require.Len(t, doc.Modes, 1)
	mode := doc.Modes[0]
	assert.Equal(t, "Tokens", mode.Collection)
	assert.Equal(t, "light", mode.Name)
	require.Len(t, mode.Variables, 4)
	variable := mode.Variables[0]
	assert.Equal(t, "button/surface", variable.Name)
	assert.Equal(t, "color", variable.Type)
	assert.Equal(t, "Button surface.", variable.Description)
	assert.Equal(t, "VariableID:1:2", variable.Metadata.VariableID)
	require.NotNil(t, variable.Alias)
	assert.Equal(t, "Primitives", variable.Alias.Collection)
	assert.Equal(t, "gray/white", variable.Alias.Name)
	assert.JSONEq(t, `{"colorSpace":"srgb","components":[1,1,1],"alpha":1}`, string(variable.Value))
	assert.Equal(t, []string{"FRAME_FILL", "SHAPE_FILL"}, variable.Metadata.Scopes)
	assert.Equal(t, "var(--button-surface)", variable.Metadata.CodeSyntax["WEB"])
	assert.True(t, variable.Metadata.HiddenFromPublishing)
	require.NotNil(t, mode.Variables[2].Alias)
	assert.Equal(t, "Tokens", mode.Variables[2].Alias.Collection)
	assert.Equal(t, "radius", mode.Variables[2].Alias.Name)
	assert.Equal(t, "boolean", mode.Variables[3].Type)
}

func TestFigmaReaderAppDesign(t *testing.T) {
	doc, err := readFigma(os.DirFS("../emit/testdata/figma/app-design"), ".")
	require.NoError(t, err)
	require.Len(t, doc.Modes, 8)
	count := 0
	for _, mode := range doc.Modes {
		count += len(mode.Variables)
	}
	assert.Equal(t, 271, count)
}

func TestFigmaReaderRejectsInvalidSources(t *testing.T) {
	for _, tc := range []struct{ name, data, problem string }{
		{"syntax", `{`, "JSON"},
		{"duplicate key", `{"$extensions":{},"$extensions":{}}`, "duplicate key"},
		{"root array", `[]`, "object"},
		{"mode missing", `{"x":{"$type":"number","$value":1}}`, "modeName"},
		{"mode wrong type", `{"$extensions":{"com.figma.modeName":1}}`, "modeName"},
		{"type missing", `{"$extensions":{"com.figma.modeName":"Value"},"x":{"$value":1}}`, "type"},
		{"bad type", `{"$extensions":{"com.figma.modeName":"Value"},"x":{"$type":1,"$value":1}}`, "type"},
		{"bad description", `{"$extensions":{"com.figma.modeName":"Value"},"x":{"$type":"number","$value":1,"$description":1}}`, "description"},
		{"extensions array", `{"$extensions":{"com.figma.modeName":"Value"},"x":{"$type":"number","$value":1,"$extensions":[]}}`, "metadata"},
		{"empty segment", `{"$extensions":{"com.figma.modeName":"Value"},"":{"$type":"number","$value":1}}`, "empty segment"},
		{"invalid root token", `{"$extensions":{"com.figma.modeName":"Value"},"$root":{"$type":"number","$value":1}}`, "name and type"},
		{"bad group", `{"$extensions":{"com.figma.modeName":"Value"},"x":1}`, "object"},
		{"bad alias", `{"$extensions":{"com.figma.modeName":"Value"},"x":{"$type":"number","$value":"{a..b}"}}`, "alias"},
		{"bad alias data", `{"$extensions":{"com.figma.modeName":"Value"},"x":{"$type":"number","$value":1,"$extensions":{"com.figma.aliasData":{"targetVariableName":"a"}}}}`, "aliasData"},
		{"bad metadata", `{"$extensions":{"com.figma.modeName":"Value"},"x":{"$type":"number","$value":1,"$extensions":{"com.figma.scopes":1}}}`, "metadata"},
		{"ambiguous name", `{"$extensions":{"com.figma.modeName":"Value"},"a/b":{"$type":"number","$value":1},"a":{"b":{"$type":"number","$value":2}}}`, "repeated"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := readFigma(fstest.MapFS{"Tokens/Value.json": {Data: []byte(tc.data)}}, "Tokens/Value.json")
			require.Error(t, err)
			assert.Nil(t, doc)
			var sourceError *FigmaError
			require.ErrorAs(t, err, &sourceError)
			assert.Equal(t, "Tokens/Value.json", sourceError.File)
			assert.Contains(t, err.Error(), tc.problem)
			assert.Contains(t, err.Error(), "retry")
		})
	}
}

func TestFigmaReaderRejectsRepeatedModesAndUnsafePaths(t *testing.T) {
	source := fstest.MapFS{"Tokens/first.json": {Data: []byte(nativeFigmaMode)}, "Tokens/second.json": {Data: []byte(nativeFigmaMode)}}
	_, err := readFigma(source, "Tokens")
	require.ErrorContains(t, err, "repeated")
	_, err = readFigma(source, "../Tokens")
	require.ErrorContains(t, err, "project-relative")
	_, err = readFigma(source, "missing")
	require.Error(t, err)
	assert.True(t, errors.Is(err, fs.ErrNotExist))
	_, err = readFigma(fstest.MapFS{"README.md": {Data: []byte("notes")}}, ".")
	require.ErrorContains(t, err, "no mode files")
}

func TestFigmaReaderRejectsOversizedAndDeepInputs(t *testing.T) {
	_, err := readFigma(fstest.MapFS{"Tokens/Value.json": {Data: []byte(strings.Repeat(" ", (16<<20)+1))}}, "Tokens")
	require.ErrorContains(t, err, "16 MiB")
	deep := strings.Repeat(`{"group":`, 65) + `{"$type":"number","$value":1}` + strings.Repeat(`}`, 65)
	deep = `{"$extensions":{"com.figma.modeName":"Value"},"root":` + deep + `}`
	_, err = readFigma(fstest.MapFS{"Tokens/Value.json": {Data: []byte(deep)}}, "Tokens")
	require.ErrorContains(t, err, "depth")
}

func TestFigmaReaderRejectsSymlinkInputs(t *testing.T) {
	source := fstest.MapFS{
		"Tokens/Value.json": {Data: []byte(nativeFigmaMode)},
		"linked":            {Mode: fs.ModeSymlink, Data: []byte("Tokens")},
	}
	for _, input := range []string{"linked", "linked/Value.json", "."} {
		_, err := readFigma(source, input)
		require.ErrorContains(t, err, "symlink")
	}
}

func TestFigmaReaderPreservesVariableAndGroupOfSameName(t *testing.T) {
	data := `{"$extensions":{"com.figma.modeName":"Value"},"clash":{"$type":"number","$value":1,"child":{"$value":2}},"other":{"$type":"number","$root":{"$value":3},"child":{"$value":4}}}`
	doc, err := readFigma(fstest.MapFS{"Tokens/Value.json": {Data: []byte(data)}}, "Tokens")
	require.NoError(t, err)
	require.Len(t, doc.Modes[0].Variables, 4)
	var names []string
	for _, variable := range doc.Modes[0].Variables {
		names = append(names, variable.Name)
	}
	assert.Equal(t, []string{"clash", "clash/child", "other", "other/child"}, names)
}

func TestFigmaReaderRejectsNullAliasMetadata(t *testing.T) {
	data := strings.Replace(nativeFigmaMode, `{"targetVariableName":"gray/white","targetVariableSetName":"Primitives","targetVariableId":"VariableID:example/-1:-1"}`, `null`, 1)
	_, err := readFigma(fstest.MapFS{"Tokens/Value.json": {Data: []byte(data)}}, "Tokens")
	require.ErrorContains(t, err, "aliasData")
}

func TestFigmaReaderEnforcesFileAndByteBudgets(t *testing.T) {
	files := fstest.MapFS{}
	for i := 0; i < 1025; i++ {
		files[fmt.Sprintf("Tokens/%04d.json", i)] = &fstest.MapFile{Data: []byte(fmt.Sprintf(`{"$extensions":{"com.figma.modeName":"%d"},"x":{"$type":"number","$value":1}}`, i))}
	}
	_, err := readFigma(files, ".")
	require.ErrorContains(t, err, "1,024")
	body := `{"$extensions":{"com.figma.modeName":"Value"},"x":{"$type":"number","$value":1}}`
	data := []byte(body + strings.Repeat(" ", (16<<20)-len(body)))
	files = fstest.MapFS{}
	for i := 0; i < 5; i++ {
		files[fmt.Sprintf("Collection%d/Value.json", i)] = &fstest.MapFile{Data: data}
	}
	_, err = readFigma(files, ".")
	require.ErrorContains(t, err, "64 MiB")
}

func TestFigmaReaderEnforcesRecordBudget(t *testing.T) {
	_, err := parseFigmaMode("Tokens/Value.json", []byte(nativeFigmaMode), 0, figmaExpandedPathByteLimit)
	require.ErrorContains(t, err, "variable/mode records")
}

func TestFigmaReaderRejectsUnconfinedModeAndSpecialFile(t *testing.T) {
	_, err := readFigma(fstest.MapFS{"Value.json": {Data: []byte(nativeFigmaMode)}}, "Value.json")
	require.ErrorContains(t, err, "collection folder")
	_, err = readFigma(fstest.MapFS{"pipe.json": {Mode: fs.ModeNamedPipe}}, ".")
	require.ErrorContains(t, err, "regular file")
	_, err = readFigma(fstest.MapFS{"Tokens": {Data: []byte("not a directory")}}, "Tokens/Value.json")
	require.ErrorContains(t, err, "inspect export path")
}

type figmaFaultFS struct {
	base                                        fstest.MapFS
	openError, readError, closeError, rootError error
}

func (f figmaFaultFS) Open(name string) (fs.File, error) {
	if name == "." && f.rootError != nil {
		return nil, f.rootError
	}
	if name == "Tokens/Value.json" && f.openError != nil {
		return nil, f.openError
	}
	file, err := f.base.Open(name)
	if err != nil || name != "Tokens/Value.json" {
		return file, err
	}
	return figmaFaultFile{File: file, readError: f.readError, closeError: f.closeError}, nil
}
func (f figmaFaultFS) ReadDir(name string) ([]fs.DirEntry, error) { return f.base.ReadDir(name) }

type figmaFaultFile struct {
	fs.File
	readError, closeError error
}

func (f figmaFaultFile) Read(data []byte) (int, error) {
	if f.readError != nil {
		return 0, f.readError
	}
	return f.File.Read(data)
}
func (f figmaFaultFile) Close() error { return errors.Join(f.File.Close(), f.closeError) }

func TestFigmaReaderPreservesFilesystemCauses(t *testing.T) {
	cause := errors.New("export unavailable")
	for _, source := range []figmaFaultFS{{openError: cause}, {readError: cause}, {closeError: cause}} {
		source.base = fstest.MapFS{"Tokens/Value.json": {Data: []byte(nativeFigmaMode)}}
		doc, err := readFigma(source, "Tokens")
		require.ErrorIs(t, err, cause)
		assert.Nil(t, doc)
		assert.Contains(t, err.Error(), cause.Error())
	}
	_, err := readFigma(figmaFaultFS{rootError: fs.ErrNotExist}, ".")
	require.Error(t, err)
	assert.True(t, errors.Is(err, fs.ErrNotExist))
}

func TestFigmaReaderRealNativeExport(t *testing.T) {
	document, err := readFigma(os.DirFS("testdata/figma-native"), ".")
	require.NoError(t, err)
	require.Len(t, document.Modes, 1)
	mode := document.Modes[0]
	assert.Equal(t, "Value", mode.Name)
	require.Len(t, mode.Variables, 4)
	variables := map[string]figmaVariable{}
	for _, variable := range mode.Variables {
		variables[variable.Name] = variable
	}
	assert.Equal(t, "number", variables["radius-md"].Type)
	assert.JSONEq(t, `6`, string(variables["radius-md"].Value))
	require.NotNil(t, variables["button/radius"].Alias)
	assert.Equal(t, "Tokens", variables["button/radius"].Alias.Collection)
	assert.Equal(t, "radius-md", variables["button/radius"].Alias.Name)
	require.NotNil(t, variables["button/border"].Alias)
	assert.Equal(t, "Appearance", variables["button/border"].Alias.Collection)
	assert.Equal(t, "border-control", variables["button/border"].Alias.Name)
	assert.Equal(t, "VariableID:example:button/border", variables["button/border"].Metadata.VariableID)
}

func TestFigmaReaderRejectsGroupInRootTokenSlot(t *testing.T) {
	data := `{"$extensions":{"com.figma.modeName":"Value"},"x":{"$type":"number","$root":{"$root":{"$value":1}}}}`
	document, err := readFigma(fstest.MapFS{"Tokens/Value.json": {Data: []byte(data)}}, "Tokens")
	require.ErrorContains(t, err, "$root must be a token")
	assert.Nil(t, document)
}

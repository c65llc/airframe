// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"

	"github.com/c65llc/airframe/internal/ojson"
)

// FigmaError locates an invalid native export by File and Token. Problem
// describes the correction; Cause retains a parser or filesystem failure.
// NextStep overrides the native-export recovery guidance for other inputs.
// Reader failures return no partial document and callers must not write.
type FigmaError struct {
	File, Token, Problem string
	NextStep             string
	Cause                error
}

// Error names the failed source and a next step, including the original cause.
func (e *FigmaError) Error() string {
	where, problem := e.File, e.Problem
	if where == "" {
		where = "Figma export"
	}
	if e.Token != "" {
		where += ":" + e.Token
	}
	if e.Cause != nil {
		problem += ": " + e.Cause.Error()
	}
	nextStep := e.NextStep
	if nextStep == "" {
		nextStep = "fix the export or select its collection folder, then retry"
	}
	return fmt.Sprintf("%s: %s; %s", where, problem, nextStep)
}

// Unwrap preserves the parser or filesystem cause for diagnostics.
func (e *FigmaError) Unwrap() error { return e.Cause }

type figmaAlias struct{ Collection, Name string }
type figmaAliasData struct {
	Name         string `json:"targetVariableName"`
	Collection   string `json:"targetVariableSetName"`
	VariableID   string `json:"targetVariableId"`
	CollectionID string `json:"targetVariableSetId"`
}
type figmaMetadata struct {
	VariableID           string            `json:"com.figma.variableId"`
	AliasData            *figmaAliasData   `json:"com.figma.aliasData"`
	Scopes               []string          `json:"com.figma.scopes"`
	CodeSyntax           map[string]string `json:"com.figma.codeSyntax"`
	HiddenFromPublishing bool              `json:"com.figma.hiddenFromPublishing"`
}
type figmaVariable struct {
	Name, Type, Description string
	Value                   json.RawMessage
	Metadata                figmaMetadata
	Alias                   *figmaAlias
}
type figmaMode struct {
	Collection, Name, File string
	Variables              []figmaVariable
}
type figmaDocument struct{ Modes []figmaMode }

// readFigma reads unzipped native mode files, preserving values and identity
// before mapping. Collection names come from containing folders, never values.
func readFigma(fsys fs.FS, inputs ...string) (*figmaDocument, error) {
	document := &figmaDocument{}
	seen := map[struct{ collection, mode string }]bool{}
	totalBytes, totalVariables, files, totalPathBytes := 0, 0, 0, 0
	for _, input := range inputs {
		if len(input) > figmaPathByteLimit {
			return nil, &FigmaError{File: boundedFigmaLocation(input), Problem: "input path exceeds4096 bytes; select a closer collection folder"}
		}
		if !fs.ValidPath(input) {
			return nil, &FigmaError{File: input, Problem: "input must be a project-relative path"}
		}
		if err := figmaNoSymlinks(fsys, input); err != nil {
			return nil, err
		}
		err := fs.WalkDir(fsys, input, func(name string, entry fs.DirEntry, walkError error) error {
			if len(name) > figmaPathByteLimit {
				return &FigmaError{File: boundedFigmaLocation(name), Problem: "native file path exceeds4096 bytes; select a closer collection folder", Cause: walkError}
			}
			if walkError != nil {
				return &FigmaError{File: name, Problem: "cannot read export", Cause: walkError}
			}
			if entry.Type()&fs.ModeSymlink != 0 {
				return &FigmaError{File: name, Problem: "symlink inputs are not imported"}
			}
			if entry.IsDir() {
				return nil
			}
			if !entry.Type().IsRegular() {
				return &FigmaError{File: name, Problem: "input must be a regular file"}
			}
			if !strings.HasSuffix(name, ".json") {
				return nil
			}
			files++
			if files > 1024 {
				return &FigmaError{File: name, Problem: "export exceeds 1,024 mode files; split the input"}
			}
			data, err := figmaReadBytes(fsys, name)
			if err != nil {
				return err
			}
			totalBytes += len(data)
			if totalBytes > 64<<20 {
				return &FigmaError{File: name, Problem: "export exceeds 64 MiB; split the input"}
			}
			mode, err := parseFigmaMode(name, data, 100000-totalVariables, figmaExpandedPathByteLimit-totalPathBytes)
			if err != nil {
				return err
			}
			key := struct{ collection, mode string }{mode.Collection, mode.Name}
			if seen[key] {
				return &FigmaError{File: name, Problem: "repeated collection/mode " + mode.Collection + "/" + mode.Name}
			}
			seen[key] = true
			totalVariables += len(mode.Variables)
			for _, variable := range mode.Variables {
				totalPathBytes += len(variable.Name)
			}
			document.Modes = append(document.Modes, mode)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if len(document.Modes) == 0 {
		return nil, &FigmaError{Problem: "export contains no mode files"}
	}
	return document, nil
}

// Checking every explicit path segment also rejects symlinked parent folders;
// WalkDir alone only rejects links encountered below its starting point.
func figmaNoSymlinks(fsys fs.FS, input string) error {
	if input == "." {
		return nil
	}
	parent := "."
	for _, part := range strings.Split(input, "/") {
		entries, err := fs.ReadDir(fsys, parent)
		if err != nil {
			return &FigmaError{File: input, Problem: "cannot inspect export path", Cause: err}
		}
		found := false
		for _, entry := range entries {
			if entry.Name() != part {
				continue
			}
			found = true
			if entry.Type()&fs.ModeSymlink != 0 {
				return &FigmaError{File: input, Problem: "symlink inputs are not imported"}
			}
			break
		}
		if !found {
			return &FigmaError{File: input, Problem: "cannot find export", Cause: fs.ErrNotExist}
		}
		parent = path.Join(parent, part)
	}
	return nil
}

func figmaReadBytes(fsys fs.FS, name string) ([]byte, error) {
	file, err := fsys.Open(name)
	if err != nil {
		return nil, &FigmaError{File: name, Problem: "cannot open export", Cause: err}
	}
	data, readError := io.ReadAll(io.LimitReader(file, (16<<20)+1))
	if err := errors.Join(readError, file.Close()); err != nil {
		return nil, &FigmaError{File: name, Problem: "cannot read export", Cause: err}
	}
	if len(data) > 16<<20 {
		return nil, &FigmaError{File: name, Problem: "file exceeds 16 MiB; split the collection"}
	}
	return data, nil
}

// figmaFolderCollection is the collection a mode file's folder names.
// Airframe's export writes a combined collection's " × " as " x " in its
// folder, since Go module zips refuse ×; reading it back gives the name
// Figma and aliases use. A folder of Figma's own export, named exactly as
// its collection, is unchanged unless that name has " x " in it.
func figmaFolderCollection(folder string) string {
	return strings.ReplaceAll(folder, " x ", " × ")
}

func parseFigmaMode(file string, data []byte, remainingVariables, remainingPathBytes int) (figmaMode, error) {
	mode := figmaMode{File: file, Collection: figmaFolderCollection(path.Base(path.Dir(file)))}
	fail := func(token, problem string, cause error) error {
		return &FigmaError{File: file, Token: token, Problem: problem, Cause: cause}
	}
	node, err := ojson.Parse(data)
	if err != nil {
		return mode, fail("", "invalid JSON export", err)
	}
	if node.Kind != ojson.Object {
		return mode, fail("", "mode must be a JSON object", nil)
	}
	extensions := node.Fields["$extensions"]
	if extensions == nil || extensions.Kind != ojson.Object {
		return mode, fail("", "missing com.figma.modeName", nil)
	}
	name := extensions.Fields["com.figma.modeName"]
	if name == nil || name.Kind != ojson.String || strings.TrimSpace(name.Str) == "" {
		return mode, fail("", "com.figma.modeName must be a non-empty string", nil)
	}
	if len(name.Str) > figmaPathByteLimit {
		return mode, fail("", "mode name exceeds4096 bytes; shorten it and export again", nil)
	}
	mode.Name = name.Str
	if mode.Collection == "." {
		return mode, fail("", "place the mode file in its named collection folder", nil)
	}
	names := map[string]bool{}
	var visit func(*ojson.Node, []string, string) error
	visit = func(group *ojson.Node, parts []string, inherited string) error {
		if len(parts) > 64 {
			return fail(boundedFigmaLocation(parts[len(parts)-1]), "group depth exceeds 64; simplify the export", nil)
		}
		pathBytes, isBounded := figmaPathBytes(parts)
		if !isBounded {
			return fail(boundedFigmaLocation(parts[len(parts)-1]), fmt.Sprintf("variable path exceeds4096 bytes at line %d; shorten its groups and export again", group.Line), nil)
		}
		tokenName := strings.Join(parts, "/")
		if group.Kind != ojson.Object {
			return fail(tokenName, "token or group must be an object", nil)
		}
		if own := group.Fields["$type"]; own != nil {
			if own.Kind != ojson.String {
				return fail(tokenName, "token type must be a string", nil)
			}
			inherited = own.Str
		}
		if value, ok := group.Fields["$value"]; ok {
			if len(parts) == 0 || strings.TrimSpace(inherited) == "" {
				return fail(tokenName, "token must have a name and type", nil)
			}
			if pathBytes > remainingPathBytes {
				return fail(boundedFigmaLocation(tokenName), fmt.Sprintf("expanded variable paths exceed64 MiB at line %d; select fewer modes or split the collection exports", group.Line), nil)
			}
			if names[tokenName] {
				return fail(tokenName, "repeated variable path", nil)
			}
			names[tokenName] = true
			if len(mode.Variables) >= remainingVariables {
				return fail(tokenName, "export exceeds 100,000 variable/mode records; split the input", nil)
			}
			variable := figmaVariable{Name: tokenName, Type: inherited, Value: ojson.Marshal(value, "")}
			if description := group.Fields["$description"]; description != nil {
				if description.Kind != ojson.String {
					return fail(tokenName, "description must be a string", nil)
				}
				variable.Description = description.Str
			}
			if metadata := group.Fields["$extensions"]; metadata != nil {
				if metadata.Kind != ojson.Object {
					return fail(tokenName, "metadata must be an object", nil)
				}
				if aliasData := metadata.Fields["com.figma.aliasData"]; aliasData != nil && aliasData.Kind != ojson.Object {
					return fail(tokenName, "aliasData must be an object naming its target", nil)
				}
				if err := json.Unmarshal(ojson.Marshal(metadata, ""), &variable.Metadata); err != nil {
					return fail(tokenName, "invalid metadata", err)
				}
			}
			if alias := variable.Metadata.AliasData; alias != nil {
				if alias.Name == "" || alias.Collection == "" {
					return fail(tokenName, "aliasData must name a target variable and collection", nil)
				}
				if len(alias.Collection) > figmaPathByteLimit || len(alias.Name) > figmaPathByteLimit {
					return fail(tokenName, "alias path exceeds4096 bytes; shorten its target variable or collection name", nil)
				}
				variable.Alias = &figmaAlias{Collection: alias.Collection, Name: alias.Name}
			} else if value.Kind == ojson.String && strings.HasPrefix(value.Str, "{") && strings.HasSuffix(value.Str, "}") {
				target := strings.TrimSuffix(strings.TrimPrefix(value.Str, "{"), "}")
				if len(target) > figmaPathByteLimit {
					return fail(tokenName, "alias path exceeds4096 bytes; shorten its target and export again", nil)
				}
				segments := strings.Split(target, ".")
				for _, segment := range segments {
					if segment == "" {
						return fail(tokenName, "alias has an empty path segment", nil)
					}
				}
				variable.Alias = &figmaAlias{Collection: mode.Collection, Name: strings.Join(segments, "/")}
			}
			mode.Variables = append(mode.Variables, variable)
			remainingPathBytes -= pathBytes
		}
		for _, key := range group.Keys {
			if key == "$root" {
				root := group.Fields[key]
				if root.Kind != ojson.Object || root.Fields["$value"] == nil {
					return fail(tokenName, "$root must be a token with $value, not a group", nil)
				}
				if err := visit(root, parts, inherited); err != nil {
					return err
				}
				continue
			}
			if strings.HasPrefix(key, "$") {
				continue
			}
			if key == "" {
				return fail(tokenName, "variable path has an empty segment", nil)
			}
			if err := visit(group.Fields[key], append(append([]string(nil), parts...), key), inherited); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(node, nil, ""); err != nil {
		return mode, err
	}
	return mode, nil
}

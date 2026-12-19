// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
)

// FigmaImportWriteResult reports committed primary and generated paths. A derived
// output failure is returned separately so a successful canonical edit remains
// successful. Callers must surface OutputError and recommend rebuilding outputs.
type FigmaImportWriteResult struct {
	Written     []string
	Generated   []string
	OutputError error
}

// PreviewFigmaImportRoot plans against root and its current identity lock, binding
// the version to the root's absolute resolved name. Supply no IdentityLock: disk
// is authoritative. Native paths remain relative to native. For example, pass an
// opened project root, os.DirFS(exportDir), options and ".". Nothing is written.
func PreviewFigmaImportRoot(root *os.Root, native fs.FS, options FigmaImportOptions, paths ...string) (*FigmaImportPlan, error) {
	if root == nil {
		return nil, figmaWriteError("the project root is unavailable", nil)
	}
	if options.IdentityLock != nil {
		return nil, figmaWriteError("IdentityLock must be omitted when planning from disk", nil)
	}
	if options.FileKey != "" {
		file, err := root.Open(FigmaIdentityFile)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, figmaWriteError("cannot open the project identity lock", err)
		}
		if err == nil {
			data, readErr := io.ReadAll(io.LimitReader(file, (16<<20)+1))
			closeErr := file.Close()
			if readErr != nil {
				return nil, figmaWriteError("cannot read the project identity lock", readErr)
			}
			if closeErr != nil {
				return nil, figmaWriteError("cannot close the project identity lock", closeErr)
			}
			options.IdentityLock = data
		}
	}
	result, err := PlanFigmaImport(root.FS(), native, options, paths...)
	if err != nil {
		return nil, err
	}
	name, err := filepath.Abs(root.Name())
	if err == nil {
		name, err = filepath.EvalSymlinks(name)
	}
	if err != nil {
		return nil, figmaWriteError("cannot identify the project root", err)
	}
	version := newFigmaVersionHash("airframe-figma-root-intent-v1")
	version.frame([]byte(result.intentVersion))
	version.frame([]byte(name))
	result.intentVersion = version.version()
	result.PlanVersion, err = figmaImportResultVersion(result)
	if err != nil {
		return nil, err
	}
	result.sealedVersion = result.PlanVersion
	return result, nil
}

// ApplyFigmaImportRoot freshly previews and checks expected before any writes.
// Force authorizes replacing existing primary files, independently of preview
// approval. Sources and identity bytes are staged together; partial rename errors
// return the paths already committed. Outputs are best-effort after primary
// success. This is optimistic conflict checking, not a filesystem transaction.
// For example, pass the reviewed PreviewFigmaImportRoot.PlanVersion and explicit
// force after the caller's write-permission and approval checks have succeeded.
func ApplyFigmaImportRoot(root *os.Root, native fs.FS, options FigmaImportOptions, expected string, force bool, paths ...string) (*FigmaImportWriteResult, error) {
	return applyFigmaImportRoot(root, native, options, expected, force, project.WriteStaged, paths...)
}

// applyFigmaImportRoot accepts the staged filesystem writer so the boundary
// between primary and derived writes is testable without relying on the
// process's filesystem privileges.
func applyFigmaImportRoot(root *os.Root, native fs.FS, options FigmaImportOptions, expected string, force bool, write func(*os.Root, map[string][]byte) ([]string, error), paths ...string) (*FigmaImportWriteResult, error) {
	fresh, err := PreviewFigmaImportRoot(root, native, options, paths...)
	if err != nil {
		return nil, err
	}
	if err := CheckFigmaImportVersion(fresh, expected); err != nil {
		return nil, err
	}
	all := maps.Clone(fresh.Edit.Sources)
	for name, data := range fresh.Edit.Outputs {
		if _, exists := all[name]; exists {
			return nil, figmaWriteError("generated output overlaps a canonical file: "+name, nil)
		}
		all[name] = data
	}
	if err := checkFigmaWritePaths(root, all); err != nil {
		return nil, err
	}
	if !force {
		for _, name := range slices.Sorted(maps.Keys(fresh.Edit.Sources)) {
			if name == FigmaIdentityFile {
				continue
			}
			if _, err := root.Lstat(filepath.FromSlash(name)); err == nil {
				return nil, figmaWriteError("canonical file already exists: "+name+"; use force to authorize replacement", nil)
			} else if !errors.Is(err, fs.ErrNotExist) {
				return nil, figmaWriteError("cannot inspect canonical target "+name, err)
			}
		}
	}
	result := &FigmaImportWriteResult{}
	result.Written, err = write(root, fresh.Edit.Sources)
	if err != nil {
		return result, figmaWriteError("cannot finish writing canonical import files; some listed files may already be committed", err)
	}
	result.Generated, err = write(root, fresh.Edit.Outputs)
	if err != nil {
		result.OutputError = figmaWriteError("canonical import succeeded but generated outputs could not be completed", err)
	}
	return result, nil
}

func checkFigmaWritePaths(root *os.Root, files map[string][]byte) error {
	seen := map[string]string{}
	names := slices.Sorted(maps.Keys(files))
	for _, name := range names {
		clean, err := ProjectFile("import target", name)
		if err != nil {
			return err
		}
		if clean != name {
			return figmaWriteError("import target is not a clean relative path: "+name, nil)
		}
		folded := normalizeFigmaSourcePath(name)
		if old, exists := seen[folded]; exists {
			return figmaWriteError("import targets collide: "+old+" and "+name, nil)
		}
		seen[folded] = name
	}
	for _, name := range names {
		parts := strings.Split(name, "/")
		for i, part := range parts {
			if strings.EqualFold(part, ".git") {
				return figmaWriteError("import target enters .git: "+name, nil)
			}
			prefix := strings.Join(parts[:i+1], "/")
			if i < len(parts)-1 {
				if parent, exists := seen[normalizeFigmaSourcePath(prefix)]; exists {
					return figmaWriteError("import targets collide: "+parent+" is a parent of "+name, nil)
				}
			}
			info, err := root.Lstat(filepath.FromSlash(prefix))
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return figmaWriteError("cannot inspect import target "+prefix, err)
			}
			if info.Mode()&fs.ModeSymlink != 0 {
				return figmaWriteError("import target contains a symbolic link: "+prefix, nil)
			}
			if i == len(parts)-1 && !info.Mode().IsRegular() || i < len(parts)-1 && !info.IsDir() {
				return figmaWriteError("import target has an incompatible file type: "+prefix, nil)
			}
		}
	}
	return nil
}

func figmaWriteError(problem string, cause error) error {
	return &importer.FigmaError{Problem: problem, Cause: cause, NextStep: "check the named project path, then review a fresh import preview before retrying; rebuild generated outputs if canonical files were committed"}
}

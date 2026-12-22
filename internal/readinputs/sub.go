// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package readinputs

import (
	"io/fs"
	"path"
)

// Sub keeps file, directory and metadata reads on this observed provider.
// Generic fs.Sub does not implement StatFS and would try the deliberately
// unsupported streaming Open. A subtree borrows the view and owns no handles.
func (v *View) Sub(directory string) (fs.FS, error) {
	if err := v.validate(directory); err != nil {
		return nil, err
	}
	if directory == "." {
		return v, nil
	}
	return inputSubtree{view: v, directory: directory}, nil
}

type inputSubtree struct {
	view      *View
	directory string
}

func (s inputSubtree) resolve(name string) (string, error) {
	if err := s.view.validate(name); err != nil {
		return "", err
	}
	return path.Join(s.directory, name), nil
}
func (s inputSubtree) Open(name string) (fs.File, error) {
	full, err := s.resolve(name)
	if err != nil {
		return nil, err
	}
	return s.view.Open(full)
}
func (s inputSubtree) ReadFile(name string) ([]byte, error) {
	full, err := s.resolve(name)
	if err != nil {
		return nil, err
	}
	return s.view.ReadFile(full)
}
func (s inputSubtree) ReadDir(name string) ([]fs.DirEntry, error) {
	full, err := s.resolve(name)
	if err != nil {
		return nil, err
	}
	return s.view.ReadDir(full)
}
func (s inputSubtree) Stat(name string) (fs.FileInfo, error) {
	full, err := s.resolve(name)
	if err != nil {
		return nil, err
	}
	return s.view.Stat(full)
}
func (s inputSubtree) Sub(directory string) (fs.FS, error) {
	full, err := s.resolve(directory)
	if err != nil {
		return nil, err
	}
	return s.view.Sub(full)
}

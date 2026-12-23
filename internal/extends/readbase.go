// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package extends

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/gitfs"
	"github.com/c65llc/airframe/internal/project"
)

// ReadBase selects an existing native base without fetching or creating a cache.
// It preserves ordinary Base's diagnostics and explicit working-tree fallback,
// naming the actual provider rather than certifying that a fallback is pinned.
// The caller closes the returned FS even on error. Revalidate checks settings,
// provider mode, root identity and Git binary selection; it does not attest to
// file contents, Git objects, configuration files or complete read observations.
func (Source) ReadBase(_ fs.FS, settings *config.Extends, appDir string) (project.BaseRead, error) {
	if settings == nil {
		return project.BaseRead{}, nativeReadFailure(fs.ErrInvalid)
	}
	snapshot := *settings
	snapshot.Overrides = slices.Clone(settings.Overrides)
	snapshot.Exempt = slices.Clone(settings.Exempt)
	for i := range snapshot.Exempt {
		snapshot.Exempt[i].Tokens = slices.Clone(settings.Exempt[i].Tokens)
	}
	result, identity, err := selectReadBase(settings, appDir)
	if err != nil {
		return result, nativeReadFailure(err)
	}
	result.Revalidate = func() (err error) {
		if !reflect.DeepEqual(snapshot, *settings) {
			return nativeReadFailure(fmt.Errorf("base settings changed: %w", fs.ErrInvalid))
		}
		current, currentIdentity, err := selectReadBase(settings, appDir)
		if closer, ok := current.FS.(io.Closer); ok {
			defer func() { err = errors.Join(err, closer.Close()) }()
		}
		if err != nil {
			return nativeReadFailure(err)
		}
		if current.Provider != result.Provider || !reflect.DeepEqual(current.Info, result.Info) ||
			identity.path != currentIdentity.path || identity.binary != currentIdentity.binary ||
			!os.SameFile(identity.directory, currentIdentity.directory) {
			return nativeReadFailure(fmt.Errorf("base provider selection changed: %w", fs.ErrInvalid))
		}
		return nil
	}
	return result, nil
}

type nativeReadIdentity struct {
	path      string
	binary    string
	directory os.FileInfo
}

func nativeReadFailure(cause error) error {
	return fmt.Errorf("could not select read-only native base inputs: %w; check extends settings and the existing cache or local directory, then retry", cause)
}

func selectReadBase(settings *config.Extends, appDir string) (project.BaseRead, nativeReadIdentity, error) {
	files, info, diagnostics, root, err := (Source{Offline: true}).selectBase(settings, appDir)
	result := project.BaseRead{FS: files, Info: info, Diagnostics: diagnostics}
	identity := nativeReadIdentity{}
	if err != nil {
		return result, identity, err
	}
	result.Provider = "local-directory"
	if info.Local == "" {
		result.Provider = "git-tree"
		identity.binary, err = gitfs.Binary()
		if err != nil {
			return result, identity, err
		}
	}
	identity.path, err = filepath.Abs(root)
	if err != nil {
		return result, identity, err
	}
	identity.directory, err = directoryIdentity(identity.path)
	return result, identity, err
}

// directoryIdentity describes the directory now at path. On Windows os.Stat
// looks the file ID up by path only when os.SameFile first asks, so a directory
// replaced in between would pass for the original; an open handle fixes it now.
func directoryIdentity(path string) (_ os.FileInfo, err error) {
	directory, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, directory.Close()) }()
	return directory.Stat()
}

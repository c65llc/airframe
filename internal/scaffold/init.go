// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package scaffold

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
)

// ErrUnknownProfile is Init's error for a profile Profiles does not list.
var ErrUnknownProfile = errors.New("unknown profile")

// Init is every file `airframe init --profile profile` leaves in an empty
// folder: the profile's files, then the outputs the build that follows
// writes, so the new project starts clean. "" is Default. A profile whose
// files do not load or build is a bug in the profile, and an error.
func Init(profile string) (map[string][]byte, error) {
	if profile == "" {
		profile = Default
	}
	files, ok := Files(profile)
	if !ok {
		return nil, fmt.Errorf("%w %s; use %s", ErrUnknownProfile, profile, strings.Join(Profiles(), ", "))
	}
	m := project.MemFS{}
	for name, b := range files {
		m[name] = string(b)
	}
	p, ds, err := project.Load(m)
	if err != nil {
		return nil, err
	}
	if p == nil || hasErrors(ds) {
		return nil, fmt.Errorf("profile %s does not load: %d problem(s)", profile, len(ds))
	}
	gen, bds := emit.Build(p, nil)
	if hasErrors(bds) {
		return nil, fmt.Errorf("profile %s does not build: %d problem(s)", profile, len(bds))
	}
	for _, name := range slices.Sorted(maps.Keys(gen)) {
		if !bytes.Equal(files[name], gen[name]) {
			files[name] = gen[name]
		}
	}
	return files, nil
}

func hasErrors(ds []diag.Diagnostic) bool {
	return slices.ContainsFunc(ds, func(d diag.Diagnostic) bool { return d.Severity == diag.Error })
}

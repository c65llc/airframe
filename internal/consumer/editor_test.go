// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package consumer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/project"
)

// ScanFile finds in a file exactly what Scan finds there: its references,
// problems and exemptions, for every consumer file of the fixture, an
// app-local property another file defines included.
func TestScanFileIsScanOfOneFile(t *testing.T) {
	m := fixture(t, true, nil)
	p, _, err := project.Load(m)
	require.NoError(t, err)
	all, err := Scan(p)
	require.NoError(t, err)
	files := map[string]bool{}
	for _, paths := range all.Paths {
		for _, f := range paths {
			files[f] = true
		}
	}
	require.NotEmpty(t, files)
	for f := range files {
		one, err := ScanFile(p, f)
		require.NoError(t, err)
		assert.Equal(t, refsIn(all, f), nilIfEmpty(one.Refs), f)
		assert.Equal(t, problemsIn(all, f), nilIfEmptyP(one.Problems), f)
		var exempt []Exemption
		for _, e := range all.Exempt {
			if e.File == f {
				exempt = append(exempt, e)
			}
		}
		assert.Equal(t, exempt, nilIfEmptyE(one.Exempt), f)
		assert.Equal(t, all.Files, one.Files)
	}
}

func nilIfEmpty(r []Reference) []Reference {
	if len(r) == 0 {
		return nil
	}
	return r
}

func nilIfEmptyP(r []Problem) []Problem {
	if len(r) == 0 {
		return nil
	}
	return r
}

func nilIfEmptyE(r []Exemption) []Exemption {
	if len(r) == 0 {
		return nil
	}
	return r
}

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import "github.com/c65llc/airframe/internal/tokendiff"

// Compared is what diff compares and finds: its two sides and the diff.
// internal/refdiff, which reads the sides from git, builds it; it lives
// here so that the packages printing it need not link git.
type Compared struct {
	Diff     tokendiff.Diff
	From, To tokendiff.Side
}

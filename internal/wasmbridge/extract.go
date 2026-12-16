// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"fmt"
	"io/fs"

	"github.com/c65llc/airframe/internal/lint"
)

// extracted is extract's result: the HTML boards the comps globs match
// and, when a board was named, what airframe extract --json prints for it.
type extracted struct {
	Boards []string            `json:"boards"`
	Report *lint.ExtractReport `json:"report,omitempty"`
}

// runExtract is the app's Extract Patterns…: the comps boards in files,
// and the patterns board repeats when board is set.
func runExtract(f Files, board string) (any, error) {
	if board != "" && !fs.ValidPath(board) {
		return nil, fmt.Errorf("board: %q is not a path from the project root", board)
	}
	p, _, err := f.load()
	if err != nil {
		return nil, err
	}
	out := extracted{Boards: lint.CompBoards(p)}
	if out.Boards == nil {
		out.Boards = []string{}
	}
	if board == "" {
		return out, nil
	}
	rep, err := lint.Extract(p, board)
	if err != nil {
		return nil, err
	}
	out.Report = &rep
	return out, nil
}

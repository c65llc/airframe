// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

//go:build js

package project

import (
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/invariants"
	"github.com/c65llc/airframe/internal/tokens"
)

// The WebAssembly core runs no git, so it never reads a base: every
// extends block is extends-unsupported (Unsupported), whatever src is,
// and the rest of base_load.go is left out of airframe.wasm.

func loadBase(cfg *config.Config, _ BaseSource, appDir string, _ map[string][]byte) (*baseLayer, []diag.Diagnostic, error) {
	_, _, ds := Unsupported{}.Base(cfg.Extends, appDir)
	return nil, ds, nil
}

func (p *Project) baseTokenProblems([]diag.Diagnostic) []diag.Diagnostic { return nil }

func (l *baseLayer) dropDuplicates(invs []invariants.Invariant) ([]invariants.Invariant, []diag.Diagnostic) {
	return invs, nil
}

func overridableInApp(*tokens.Set) []diag.Diagnostic { return nil }

func overrideChecks(*config.Extends, *tokens.Set) []diag.Diagnostic { return nil }

func exemptChecks(*config.Extends, []invariants.Invariant) []diag.Diagnostic { return nil }

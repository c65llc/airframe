// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import "github.com/c65llc/airframe/internal/emit"

func runFigmaConnect(inv *invocation) int {
	if !inv.noArgs() {
		return ExitUsage
	}
	inv.offline = true
	dir, p, diagnostics, err := inv.load()
	if err != nil {
		return inv.fail(err)
	}
	return inv.build(dir, p, diagnostics, []string{emit.FigmaConnectFormat}, *inv.bools["check"])
}

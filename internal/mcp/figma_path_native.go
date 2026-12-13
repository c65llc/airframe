// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

//go:build !js

package mcp

import (
	"strings"

	"golang.org/x/text/unicode/norm"
)

func normalizeFigmaSourcePath(name string) string {
	return norm.NFD.String(strings.ToLower(name))
}

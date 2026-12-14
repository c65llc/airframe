// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

//go:build js && wasm

package mcp

import (
	"strings"
	"syscall/js"
)

// The host already provides canonical normalization; reusing it keeps duplicate
// Unicode tables out of the core while matching native path protection.
func normalizeFigmaSourcePath(name string) string {
	return js.Global().Get("String").New(strings.ToLower(name)).Call("normalize", "NFD").String()
}

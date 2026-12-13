// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import "fmt"

const figmaPathByteLimit = 4096
const figmaExpandedPathByteLimit = 64 << 20

func boundedFigmaLocation(value string) string {
	location := fmt.Sprintf("%.160s", value)
	if len(location) < len(value) {
		return location + "…"
	}
	return location
}

// Check shared prefixes before Join can allocate a copy for every descendant.
func figmaPathBytes(parts []string) (int, bool) {
	size := max(0, len(parts)-1)
	for _, part := range parts {
		if len(part) > figmaPathByteLimit-size {
			return 0, false
		}
		size += len(part)
	}
	return size, true
}

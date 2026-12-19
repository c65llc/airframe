// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"maps"
	"slices"
)

// InputVersion returns a SHA256 fingerprint of the exact native JSON paths and
// bytes consumed by value planning, independent of input argument ordering.
// Ignored non-JSON files do not affect it. Nil/unplanned drafts return empty.
// The fingerprint is sealed independently of public edits/mappings, reads no
// files and grants no write access. For example, bind it into a preview version
// and compare a freshly planned draft's version before committing an import.
func (d *FigmaValueDraft) InputVersion() string {
	if d == nil {
		return ""
	}
	return d.inputVersion
}

func figmaInputVersion(document *figmaDocument) string {
	digest := sha256.New()
	// SHA256 Write never returns an error. Length framing and fixed-size file
	// digests keep arbitrary path bytes from changing record boundaries.
	_, _ = digest.Write([]byte("airframe-figma-native-input-v1"))
	var length [8]byte
	for _, name := range slices.Sorted(maps.Keys(document.inputDigests)) {
		binary.BigEndian.PutUint64(length[:], uint64(len(name)))
		_, _ = digest.Write(length[:])
		_, _ = digest.Write([]byte(name))
		fileDigest := document.inputDigests[name]
		_, _ = digest.Write(fileDigest[:])
	}
	return "sha256:" + hex.EncodeToString(digest.Sum(nil))
}

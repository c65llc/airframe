// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package schema

import _ "embed"

// lockSchema describes airframe.lock.json, which build writes for a
// project that extends a base or emits Tokens Studio. Sibling tools read
// the base token names; it is served by
// airframe schema lock.
//
//go:embed lock.schema.json
var lockSchema []byte

func init() { sources["lock"] = lockSchema }

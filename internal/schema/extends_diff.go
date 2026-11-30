// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package schema

import _ "embed"

// extendsDiffSchema describes airframe extends diff --format json, an
// output rather than a document Airframe reads; it is served by airframe
// schema extends-diff.
//
//go:embed extends-diff.schema.json
var extendsDiffSchema []byte

func init() { sources["extends-diff"] = extendsDiffSchema }

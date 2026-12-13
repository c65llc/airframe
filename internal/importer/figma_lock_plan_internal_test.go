// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaLockIndentPreflightMatchesStandardFormatterAtExactLimit(t *testing.T) {
	for _, data := range []string{`{}`, `{"a":[]}`, `{"a":[1,2,3],"b":{"c":true}}`, `{"text":"[},\\\"","a":[1,{"b":true},[]]}`, `{"utf8":"é", "empty":{}}`} {
		var compact, formatted bytes.Buffer
		require.NoError(t, json.Compact(&compact, []byte(data)))
		require.NoError(t, json.Indent(&formatted, compact.Bytes(), "", "  "))
		size := formatted.Len() + 1
		assert.False(t, fitsFigmaLockIndent(compact.Bytes(), size-1), data)
		assert.True(t, fitsFigmaLockIndent(compact.Bytes(), size), data)
		assert.True(t, fitsFigmaLockIndent(compact.Bytes(), size+1), data)
	}
}

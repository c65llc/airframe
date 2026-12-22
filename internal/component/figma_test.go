// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package component

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaComponentURL(t *testing.T) {
	for _, tc := range []struct{ name, url, key, node string }{
		{"design", "https://www.figma.com/design/Key123/Design?node-id=1-2&mode=dev", "Key123", "1:2"},
		{"legacy file", "https://figma.com/file/Key123?type=design&node-id=13%3A29", "Key123", "13:29"},
		{"branch", "https://www.figma.com/design/Key123/branch/Branch456/Design?node-id=1:2", "Branch456", "1:2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := ParseFigmaComponentURL(tc.url)
			require.NoError(t, err)
			assert.Equal(t, FigmaNode{FileKey: tc.key, ID: tc.node}, parsed)
			c := mustParse(t, "id: tabstrip\nshared: true\nfigma: "+strconv.Quote(tc.url)+"\n")
			assert.Equal(t, tc.url, c.Figma)
		})
	}
}

func TestInvalidFigmaComponentURLs(t *testing.T) {
	for _, value := range []string{
		"", "http://www.figma.com/design/Key?node-id=1-2", "https://www.figma.com.evil.test/design/Key?node-id=1-2",
		"https://user@www.figma.com/design/Key?node-id=1-2", "https://www.figma.com:443/design/Key?node-id=1-2",
		"https://www.figma.com/design/Key?node-id=abc", "https://www.figma.com/design/Key?node-id=1-2&node-id=3-4",
		"https://www.figma.com/design/Key?node-id=1-2&access_token=example-secret", "https://www.figma.com/design/Key?node-id=1-2#fragment",
		"https://www.figma.com/design/Key?node-id=1-2&bad=%ZZ", "https://www.figma.com/design/key/branch?node-id=1-2",
		"https://www.figma.com/design/key/branch/invalid-key?node-id=1-2", "https://www.figma.com/design/key/a/b?node-id=1-2",
		"https://www.figma.com/board/Key?node-id=1-2", "https://www.figma.com/design/Key?other=1-2",
		"https://www.figma.com/design/Key/invalid name?node-id=1-2", "https://www.figma.com/design/Key?node-id=1-2&x=" + strings.Repeat("x", 4097),
	} {
		t.Run(value[:min(len(value), 90)], func(t *testing.T) {
			_, err := ParseFigmaComponentURL(value)
			require.Error(t, err)
			c, ds := Parse(file, []byte("id: tabstrip\nshared: true\nfigma: "+strconv.Quote(value)+"\n"))
			assert.Nil(t, c)
			require.NotEmpty(t, ds)
			assert.Equal(t, "figma", ds[0].Path)
		})
	}
}

func TestFigmaMappingInheritanceAndExplicitReset(t *testing.T) {
	const original = "https://www.figma.com/design/Base/Design?node-id=1-2"
	const override = "https://www.figma.com/design/App/Design?node-id=5-6"
	base := mustParse(t, "id: tabstrip\nshared: true\nfigma: "+strconv.Quote(original)+"\n")
	for _, tc := range []struct{ input, expected string }{
		{"", original}, {"figma: null\n", ""}, {"figma: " + strconv.Quote(override) + "\n", override},
	} {
		c, ds := Over(FromBase(base), file, []byte("id: tabstrip\n"+tc.input))
		require.Empty(t, ds)
		assert.Equal(t, tc.expected, c.Figma)
		assert.Equal(t, original, base.Figma)
	}
}

func TestFigmaMappingRejectsCredentialLikeQueryWithoutEchoingIt(t *testing.T) {
	_, err := ParseFigmaComponentURL("https://www.figma.com/design/Key?node-id=1-2&token=example-secret")
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "example-secret")
}

func TestFigmaComponentLoadingDoesNotEchoRejectedURL(t *testing.T) {
	const sentinel = "fixture-confidential-marker"
	base := mustParse(t, "id: tabstrip\nshared: true\nfigma: https://www.figma.com/design/Base?node-id=1-2\n")
	for _, tc := range []struct{ name, input string }{
		{"userinfo", "https://person:" + sentinel + "@www.figma.com/design/Key?node-id=1-2"},
		{"fragment", "https://www.figma.com/design/Key?node-id=1-2#" + sentinel},
		{"query", "https://www.figma.com/design/Key?node-id=1-2&token=" + sentinel},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := []byte("id: tabstrip\nshared: true\nfigma: " + strconv.Quote(tc.input) + "\n")
			for _, inherited := range []*Component{nil, FromBase(base)} {
				c, findings := Over(inherited, file, data)
				require.Nil(t, c)
				require.NotEmpty(t, findings)
				assert.Equal(t, file, findings[0].File)
				assert.Equal(t, "figma", findings[0].Path)
				assert.Equal(t, 3, findings[0].Line)
				for _, finding := range findings {
					assert.NotContains(t, finding.Message, sentinel)
				}
				assert.Contains(t, findings[0].Message, "copy the component's link from Figma")
			}
		})
	}
}

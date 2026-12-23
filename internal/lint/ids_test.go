// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/importer"
)

func TestAllIDsSortedAndComplete(t *testing.T) {
	ids := AllIDs()
	assert.True(t, slices.IsSorted(ids), ids)
	assert.Len(t, slices.Compact(slices.Clone(ids)), len(ids), "no duplicates")
	for _, id := range ruleIDs() {
		assert.Contains(t, ids, id, "every registered rule")
	}
	for _, id := range []string{
		"alias-cycle", "alias-type-mismatch", "alias-unresolved", "config-missing", "emit-failed",
		"json-syntax", "mode-ambiguous", "mode-base-value", "mode-override-conflict", "mode-unknown",
		"no-tokens", "schema-invalid", "token-name-invalid", "type-unsupported", "yaml-syntax",
	} {
		assert.Contains(t, ids, id, "load/build-time ID")
	}
}

// ruleLiteral matches the ways the code names a rule ID when it builds a
// diagnostic: a Rule field, a rule-ID constant (const id, const RuleID, or
// a Rule… constant such as RuleNoBase), a docs
// link, or the first argument of a diagnostic constructor.
var ruleLiteral = regexp.MustCompile(`(?:Rule:\s*|\.Rule\s*=\s*|const (?:id|RuleID)\s*=\s*|\bRule[A-Z]\w*\s*=\s*|DocsURL\(|\b(?:report|finding|diagnostic)\()"([a-z][a-z0-9-]*)"`)

// importPackages are the directories, relative to the scan's root
// (internal/), whose IDs may be import findings (importer.IDs()) rather
// than lint rules.
var importPackages = []string{"../importer/", "../css/"}

// TestAllIDsCoversEveryEmittedID scans the non-test sources for rule-ID
// literals, so an ID added anywhere without a docs page and a self-test
// fixture fails here rather than shipping. An ID the importer or the CSS
// parser emits counts as known when importer.IDs() lists it: those are
// command findings, documented but not lint rules.
func TestAllIDsCoversEveryEmittedID(t *testing.T) {
	var found, imported []string
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		if strings.Contains(filepath.ToSlash(path), "/testfix/") {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		inImport := slices.ContainsFunc(importPackages, func(p string) bool {
			return strings.HasPrefix(filepath.ToSlash(path), p)
		})
		ids, err := emittedRuleIDs(b)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if inImport && slices.Contains(importer.IDs(), id) {
				imported = append(imported, id)
				continue
			}
			found = append(found, id)
		}
		return nil
	})
	require.NoError(t, err)
	slices.Sort(found)
	found = slices.Compact(found)
	require.NotEmpty(t, found)
	for _, id := range found {
		assert.Contains(t, AllIDs(), id, "%s is emitted but not in AllIDs", id)
	}
	for _, id := range AllIDs() {
		assert.Contains(t, found, id, "%s is in AllIDs but nothing emits it", id)
	}
	slices.Sort(imported)
	assert.Equal(t, importer.IDs(), slices.Compact(imported), "every import ID is named in its package, and only there")
	for _, id := range importer.IDs() {
		assert.NotContains(t, AllIDs(), id, "%s is an import finding, not a lint rule", id)
	}
}

func TestOffRuleExemptionsDropped(t *testing.T) {
	files := map[string]string{"a.tokens.json": `{
  "plain": { "$type": "number", "$value": 1, ` + ext(`"exempt": { "token-unclassified": "legacy import" }`) + ` } }`}
	res := Run(load(t, files), nil, Options{})
	require.Len(t, res.Exemptions, 1)

	cfg := testConfig + "lint:\n  rules: { token-unclassified: off }\n"
	res = Run(loadWith(t, cfg, files), nil, Options{})
	assert.NotNil(t, res.Exemptions, "an empty list, never nil")
	assert.Empty(t, res.Exemptions, "an off rule's exemptions suppressed nothing")
}

// A rule that scanned nothing and gave no reason of its own is marked not
// applicable, so it can never read as a clean check.
func TestEmptyScanIsNotApplicable(t *testing.T) {
	res := Run(load(t, map[string]string{"a.tokens.json": `{ "gap": { "$type": "number", "$value": 4 } }`}), nil, Options{})
	reasons := map[string]string{}
	for _, tl := range res.Tallies {
		if tl.Items == 0 {
			assert.NotEmpty(t, tl.NotApplicable, tl.Rule)
		}
		reasons[tl.Rule] = tl.NotApplicable
	}
	assert.Equal(t, "no tokens in scope", reasons["literal-in-semantic"])
	assert.Equal(t, "no contrast invariants declared", reasons["contrast-below"], "a rule's own reason stays")
}

func TestRuleInventoryDistinguishesSourceIDsFromRealRules(t *testing.T) {
	for _, source := range []string{
		`package lint
        var source = struct{ ID string }{ID:"project"}
        var registry = []Rule{{ID:"registered-rule"}}
        var direct = Rule{ID:"direct-rule"}
        var diagnostic = struct{ Rule string }{Rule:"missing-rule"}
        `,
		`package other
        import lint "github.com/c65llc/airframe/internal/lint"
        var source = struct{ ID string }{ID:"project"}
        var registry = []lint.Rule{{ID:"registered-rule"}}
        var direct = lint.Rule{ID:"direct-rule"}
        var diagnostic = struct{ Rule string }{Rule:"missing-rule"}
        `,
	} {
		ids, err := emittedRuleIDs([]byte(source))
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{"registered-rule", "direct-rule", "missing-rule"}, ids)
		assert.NotContains(t, ids, "project")
	}
	_, err := emittedRuleIDs([]byte("not Go source"))
	require.Error(t, err)
}

// Registered rule IDs need type context: generic record/source IDs are not
// diagnostic rules. Retain the other existing literal forms independently.
func emittedRuleIDs(source []byte) ([]string, error) {
	found := []string{}
	for _, match := range ruleLiteral.FindAllSubmatch(source, -1) {
		found = append(found, string(match[1]))
	}
	file, err := parser.ParseFile(token.NewFileSet(), "input.go", source, 0)
	if err != nil {
		return nil, err
	}
	imports := map[string]bool{}
	for _, imported := range file.Imports {
		location, _ := strconv.Unquote(imported.Path.Value)
		if location == "github.com/c65llc/airframe/internal/lint" {
			name := "lint"
			if imported.Name != nil {
				name = imported.Name.Name
			}
			imports[name] = true
		}
	}
	var isRule func(ast.Expr) bool
	isRule = func(expression ast.Expr) bool {
		switch value := expression.(type) {
		case *ast.Ident:
			return file.Name.Name == "lint" && value.Name == "Rule"
		case *ast.SelectorExpr:
			owner, ok := value.X.(*ast.Ident)
			return ok && imports[owner.Name] && value.Sel.Name == "Rule"
		case *ast.StarExpr:
			return isRule(value.X)
		default:
			return false
		}
	}
	fields := func(literal *ast.CompositeLit) {
		for _, element := range literal.Elts {
			field, ok := element.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			key, ok := field.Key.(*ast.Ident)
			value, literalValue := field.Value.(*ast.BasicLit)
			if ok && key.Name == "ID" && literalValue && value.Kind == token.STRING {
				id, _ := strconv.Unquote(value.Value)
				found = append(found, id)
			}
		}
	}
	ast.Inspect(file, func(node ast.Node) bool {
		literal, ok := node.(*ast.CompositeLit)
		if !ok {
			return true
		}
		if isRule(literal.Type) {
			fields(literal)
			return true
		}
		var element ast.Expr
		switch value := literal.Type.(type) {
		case *ast.ArrayType:
			element = value.Elt
		case *ast.MapType:
			element = value.Value
		}
		if isRule(element) {
			for _, entry := range literal.Elts {
				if pair, ok := entry.(*ast.KeyValueExpr); ok {
					entry = pair.Value
				}
				if record, ok := entry.(*ast.CompositeLit); ok {
					fields(record)
				}
			}
		}
		return true
	})
	slices.Sort(found)
	return slices.Compact(found), nil
}

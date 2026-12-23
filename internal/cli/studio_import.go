// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/css"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/rename"
)

func runTokenSetImport(inv *invocation) int {
	if len(inv.args) != 2 {
		return inv.usageError("import %s takes one export input", inv.args[0])
	}
	isResolver := inv.args[0] == "resolver"
	if isResolver && (inv.value("base") != "" || inv.value("tier-map") != "") {
		return inv.usageError("resolver import uses defaults and tier metadata from the resolver; --base and --tier-map apply to Tokens Studio")
	}
	dir, err := inv.rootDir()
	if err != nil {
		return inv.fail(err)
	}
	input, err := projectPath(dir, inv.args[1])
	if err != nil {
		return inv.fail(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return inv.fail(err)
	}
	defer root.Close()
	cfgData, err := root.ReadFile(config.File)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return inv.fail(err)
	}
	options := importer.StudioOptions{Base: map[string]string{}}
	if bases := inv.value("base"); bases != "" {
		for _, part := range strings.Split(bases, ",") {
			axis, value, ok := strings.Cut(part, ":")
			if !ok || axis == "" || value == "" {
				return inv.usageError("--base takes comma-separated axis:value choices")
			}
			if _, exists := options.Base[axis]; exists {
				return inv.usageError("--base repeats axis %s", axis)
			}
			options.Base[axis] = value
		}
	}
	if filename := inv.value("tier-map"); filename != "" {
		rel, err := projectPath(dir, filename)
		if err != nil {
			return inv.fail(err)
		}
		data, err := root.ReadFile(filepath.FromSlash(rel))
		if err != nil {
			return inv.fail(err)
		}
		if err := json.Unmarshal(data, &options.Tiers); err != nil {
			return inv.fail(fmt.Errorf("read tier map %s: %w; use a JSON object of token-path globs to tiers", filename, err))
		}
	}
	var result importer.StudioResult
	if isResolver {
		result, err = importer.ImportResolver(root.FS(), input, cfgData)
	} else {
		result, err = importer.ImportTokensStudio(root.FS(), input, cfgData, options)
	}
	if err != nil {
		return failTokenSetImport(inv, input, err)
	}
	// Existing source participates in validation too: --force permits replacing
	// this import's file, never concealing a collision in a different file.
	planned, problems, err := project.Load(rename.Overlay(root.FS(), result.Files))
	if err != nil {
		return inv.fail(err)
	}
	if planned != nil {
		problems = append(problems, planned.Tokens.Check()...)
	}
	if hasErrors(problems) {
		writeDiags(inv.stdout, problems)
		return ExitFindings
	}
	if planned != nil {
		if err := result.CheckStaged(planned.Tokens); err != nil {
			return failTokenSetImport(inv, input, err)
		}
	}
	names := slices.Sorted(maps.Keys(result.Files))
	for _, name := range names {
		_, err := root.Lstat(filepath.FromSlash(name))
		if err == nil && !*inv.bools["force"] {
			return inv.usageError("%s already exists; review the import with --force --dry-run before using --force", name)
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return inv.fail(err)
		}
	}
	_, _ = fmt.Fprintf(inv.stdout, "imported %d tokens; equivalent in %d contexts across %d tokens (%d comparisons)\n", result.Tokens, result.Contexts, result.Tokens, result.Comparisons)
	for _, inference := range result.Inferences {
		_, _ = fmt.Fprintln(inv.stdout, inference)
	}
	if *inv.bools["dry-run"] {
		for _, name := range names {
			if slices.Contains(result.RetiredWidgets, name) {
				_, _ = fmt.Fprintln(inv.stdout, "would remove", name)
			} else {
				_, _ = fmt.Fprintln(inv.stdout, "would write", name)
			}
		}
		return ExitOK
	}
	written, err := project.WriteStaged(root, result.Files)
	for _, name := range written {
		if !slices.Contains(result.RetiredWidgets, name) {
			_, _ = fmt.Fprintln(inv.stdout, "wrote", name)
		}
	}
	if err != nil {
		return inv.fail(err)
	}
	for _, name := range result.RetiredWidgets {
		filename := filepath.FromSlash(name)
		current, err := root.ReadFile(filename)
		if err != nil {
			return inv.fail(err)
		}
		if !bytes.Equal(current, result.Files[name]) {
			return inv.fail(fmt.Errorf("retired widget %s changed during import; review it before retrying", name))
		}
		if err := root.Remove(filename); err != nil {
			return inv.fail(fmt.Errorf("remove retired widget %s: %w; remove the empty declaration or retry", name, err))
		}
		_, _ = fmt.Fprintln(inv.stdout, "removed", name)
	}
	return ExitOK
}

// failTokenSetImport reports a problem in the import's source as a finding,
// and any other error as a failure.
func failTokenSetImport(inv *invocation, input string, err error) int {
	var problem *importer.StudioError
	if errors.As(err, &problem) {
		rule := css.RuleUnsupportedValue
		if problem.Cause != nil {
			rule = "json-syntax"
		}
		writeDiags(inv.stdout, []diag.Diagnostic{{Rule: rule, Severity: diag.Error, File: input, Message: err.Error(), Docs: diag.DocsURL(rule)}})
		return ExitFindings
	}
	return inv.fail(err)
}

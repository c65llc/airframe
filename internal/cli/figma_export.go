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
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
)

func runExportFigma(inv *invocation) (code int) {
	if !inv.noArgs() {
		return ExitUsage
	}
	// A file export must never fetch a missing git base; it can use its cache.
	inv.offline = true
	output := newBuildOutput(inv, false)
	emptyProjections := []emit.FigmaProjection{}
	output.report.Projections = &emptyProjections
	defer func() { code = output.finish(code) }()
	fail := func(err error) int {
		output.failure(fmt.Sprintf("could not export Figma files: %v; check the named project, destination and cached base, then retry", err))
		return ExitUsage
	}
	dir, p, diagnostics, err := inv.load()
	if err != nil {
		return fail(err)
	}
	output.findings(diagnostics)
	if p == nil || hasErrors(diagnostics) {
		return ExitFindings
	}
	candidates := []config.Platform{}
	for _, platform := range p.Config.Platforms {
		if slices.Contains(platform.Emit, "figma") && (inv.value("platform") == "" || inv.value("platform") == platform.Name) {
			candidates = append(candidates, platform)
		}
	}
	if inv.value("platform") != "" && len(candidates) == 0 {
		return inv.usageError("platform %s does not emit figma; select a configured Figma platform", inv.value("platform"))
	}
	if len(candidates) > 1 {
		return inv.usageError("more than one platform emits figma; select one with --platform NAME")
	}
	if len(candidates) == 0 {
		candidates = append(candidates, config.Platform{Name: "figma", Emit: []string{"figma"}})
	}
	platform := candidates[0]
	files, findings := emit.BuildFigma(p, platform)
	output.findings(findings)
	if hasErrors(findings) {
		return ExitFindings
	}
	projections, err := emit.ReportFigma(p, platform)
	if err != nil {
		return fail(err)
	}
	if err := output.figmaProjections(projections); err != nil {
		return fail(err)
	}
	exportDir := platform.FigmaOutputPath(p.Config.Content)
	customDestination := inv.value("out")
	needsMarker := customDestination != ""
	if needsMarker {
		if !filepath.IsAbs(customDestination) {
			customDestination = filepath.Join(dir, customDestination)
		}
		chosen, err := filepath.Abs(customDestination)
		if err != nil {
			return fail(err)
		}
		configured, err := filepath.Abs(filepath.Join(dir, filepath.FromSlash(exportDir)))
		if err != nil {
			return fail(err)
		}
		needsMarker = chosen != configured
		if needsMarker {
			chosenInfo, chosenError := os.Stat(chosen)
			configuredInfo, configuredError := os.Stat(configured)
			if chosenError == nil && configuredError == nil && os.SameFile(chosenInfo, configuredInfo) {
				needsMarker = false
			}
		}
	}
	if needsMarker {
		// Native files can be exported beneath content in a folder absent from the
		// config. An explicit marker prevents the next load from ingesting them.
		for name, data := range files {
			if !strings.HasSuffix(name, ".tokens.json") {
				continue
			}
			var document map[string]any
			decoder := json.NewDecoder(bytes.NewReader(data))
			decoder.UseNumber()
			if err := decoder.Decode(&document); err != nil {
				return fail(fmt.Errorf("read generated mode %s: %w", name, err))
			}
			extensions, ok := document["$extensions"].(map[string]any)
			if !ok {
				return fail(fmt.Errorf("generated mode %s has no native metadata", name))
			}
			extensions[project.FigmaExportMarker] = "v1"
			encoded, err := json.MarshalIndent(document, "", "  ")
			if err != nil {
				return fail(fmt.Errorf("encode generated mode %s: %w", name, err))
			}
			files[name] = append(encoded, '\n')
		}
	}
	destination := inv.value("out")
	var root *os.Root
	if destination == "" {
		// Configured output paths remain confined even through existing symlinks.
		projectRoot, err := os.OpenRoot(dir)
		if err != nil {
			return fail(err)
		}
		defer func() { _ = projectRoot.Close() }()
		if err := projectRoot.MkdirAll(filepath.FromSlash(exportDir), 0755); err != nil {
			return fail(err)
		}
		root, err = projectRoot.OpenRoot(filepath.FromSlash(exportDir))
		if err != nil {
			return fail(err)
		}
		destination = exportDir
	} else {
		target := destination
		if !filepath.IsAbs(target) {
			target = filepath.Join(dir, target)
		}
		if err := os.MkdirAll(target, 0755); err != nil {
			return fail(err)
		}
		root, err = os.OpenRoot(target)
		if err != nil {
			return fail(err)
		}
	}
	defer func() { _ = root.Close() }()
	// Resolve source identities once so an explicitly chosen directory alias
	// cannot bypass the same protection as a configured output path.
	sourceFiles := map[string]fs.FileInfo{}
	for _, name := range slices.Sorted(maps.Keys(p.Sources)) {
		if p.IsBase(name) {
			continue
		}
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			return fail(err)
		}
		sourceFiles[name] = info
	}
	changed := map[string][]byte{}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		relative := strings.TrimPrefix(name, exportDir+"/")
		if relative == name || !fs.ValidPath(relative) {
			return fail(fmt.Errorf("invalid generated Figma path %q", name))
		}
		previous, err := root.ReadFile(filepath.FromSlash(relative))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fail(err)
		}
		if err == nil {
			target, err := root.Stat(filepath.FromSlash(relative))
			if err != nil {
				return fail(err)
			}
			for _, source := range slices.Sorted(maps.Keys(sourceFiles)) {
				if os.SameFile(target, sourceFiles[source]) {
					return fail(fmt.Errorf("export would replace authored source %s; choose another output folder", source))
				}
			}
		}
		if err == nil && bytes.Equal(lf(previous), files[name]) {
			continue
		}
		changed[relative] = files[name]
	}
	written, err := project.WriteStaged(root, changed)
	for _, name := range written {
		output.written(filepath.ToSlash(filepath.Join(destination, filepath.FromSlash(name))))
	}
	if err != nil {
		return fail(err)
	}
	return ExitOK
}

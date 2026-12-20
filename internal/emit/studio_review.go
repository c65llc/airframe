// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
)

// StudioChangeKind identifies a proposed designer change or concurrent conflict.
type StudioChangeKind string

const (
	StudioAdded           StudioChangeKind = "added"
	StudioChanged         StudioChangeKind = "changed"
	StudioDeleted         StudioChangeKind = "deleted"
	StudioConflict        StudioChangeKind = "conflict"
	StudioMetadataChanged StudioChangeKind = "metadata-changed"
)

// StudioChange names one changed token in its set, or a changed metadata key.
type StudioChange struct {
	Set      string           `json:"set,omitempty"`
	Token    string           `json:"token,omitempty"`
	Metadata string           `json:"metadata,omitempty"`
	Kind     StudioChangeKind `json:"kind"`
}

// CompareStudioSnapshots compares the last accepted emission, current source
// projection and designer's working output. Source-only changes and identical
// converged changes are already explained by the source; a simultaneous
// divergent change to the same token is a conflict. Formatting-only file
// differences do not create synthetic token changes.
func CompareStudioSnapshots(baseline, source, design StudioSnapshot) []StudioChange {
	changes := []StudioChange{}
	for _, set := range studioUnion(baseline.Tokens, design.Tokens) {
		previous := baseline.Tokens[set]
		expected := source.Tokens[set]
		actual := design.Tokens[set]
		for _, name := range studioUnion(previous, actual) {
			if kind := studioChangeKind(previous[name], expected[name], actual[name]); kind != "" {
				changes = append(changes, StudioChange{Set: set, Token: name, Kind: kind})
			}
		}
	}
	for _, name := range studioUnion(baseline.Metadata, design.Metadata) {
		if kind := studioChangeKind(baseline.Metadata[name], source.Metadata[name], design.Metadata[name]); kind != "" {
			if kind != StudioConflict {
				kind = StudioMetadataChanged
			}
			changes = append(changes, StudioChange{Metadata: name, Kind: kind})
		}
	}
	return changes
}

// studioUnion considers accepted and actual keys. A new source-only key
// requires a normal rebuild, not a designer reconciliation.
func studioUnion[V any](baseline, design map[string]V) []string {
	keys := make(map[string]V, len(baseline)+len(design))
	maps.Copy(keys, baseline)
	maps.Copy(keys, design)
	return slices.Sorted(maps.Keys(keys))
}

func studioChangeKind(baseline, source, design string) StudioChangeKind {
	switch {
	case design == baseline || design == source:
		return ""
	case source != baseline:
		return StudioConflict
	case design == "":
		return StudioDeleted
	case baseline == "":
		return StudioAdded
	default:
		return StudioChanged
	}
}

// StudioReview describes working output against the accepted receipt for one
// configured platform. Missing receipts are omitted because they establish
// no designer-change history.
type StudioReview struct {
	SingleFile    bool              `json:"singleFile"`
	Platform      string            `json:"platform"`
	Out           string            `json:"out"`
	Files         int               `json:"files"`
	Compared      int               `json:"compared"`
	Changes       []StudioChange    `json:"changes"`
	SourceFiles   map[string][]byte `json:"-"`
	DesignerFiles map[string][]byte `json:"-"`
}

// ReviewStudio compares the actual designer files with the accepted and
// current source receipts. It does not write outputs or establish a baseline.
func ReviewStudio(p *project.Project) ([]StudioReview, error) {
	return reviewStudio(p, nil)
}

func selectedStudioPlatform(pl config.Platform, filter []string) bool {
	return slices.Contains(pl.Emit, "tokens-studio") && (len(filter) == 0 || slices.Contains(filter, pl.Name) || slices.Contains(filter, "tokens-studio"))
}

func reviewStudio(p *project.Project, filter []string) ([]StudioReview, error) {
	if !HasStudioOutputs(p) || p.FS == nil || p.Tokens == nil || !slices.ContainsFunc(p.Config.Platforms, func(pl config.Platform) bool { return selectedStudioPlatform(pl, filter) }) {
		return nil, nil
	}
	baseline, err := ReadStudioSnapshots(p.FS)
	if err != nil {
		return nil, err
	}
	var reports []StudioReview
	for _, platform := range p.Config.Platforms {
		previous, ok := baseline[platform.Name]
		if !ok || !selectedStudioPlatform(platform, filter) {
			continue
		}
		files, err := TokensStudio(p, platform)
		if err != nil {
			return nil, fmt.Errorf("produce expected Tokens Studio output for %s: %w", platform.Name, err)
		}
		expected, err := SnapshotTokensStudio(files, tsOutPath(p, platform), tsSingle(platform))
		if err != nil {
			return nil, err
		}
		designerFiles, err := readStudioFiles(p.FS, previous.Out, previous.SingleFile)
		if err != nil {
			return nil, fmt.Errorf("review Tokens Studio output %s: %w", previous.Out, err)
		}
		actual, err := snapshotStudioFiles(designerFiles, previous.Out, previous.SingleFile)
		if err != nil {
			return nil, err
		}
		changes := CompareStudioSnapshots(previous, expected, actual)
		if len(changes) > 0 && (previous.Out != expected.Out || previous.SingleFile != expected.SingleFile) {
			changes = append(changes, StudioChange{Metadata: "output-layout", Kind: StudioConflict})
		}
		compared := 0
		for _, set := range studioUnion(previous.Tokens, actual.Tokens) {
			compared += len(studioUnion(previous.Tokens[set], actual.Tokens[set]))
		}
		reports = append(reports, StudioReview{Platform: platform.Name, Out: previous.Out, SingleFile: previous.SingleFile, Files: len(actual.Files), Compared: compared, Changes: changes, SourceFiles: files, DesignerFiles: designerFiles})
	}
	return reports, nil
}

func readStudioFiles(fsys fs.FS, out string, single bool) (map[string][]byte, error) {
	files := map[string][]byte{}
	present, err := studioPathExists(fsys, out, !single)
	if err != nil {
		return nil, err
	}
	if present && single {
		data, err := studioOutputBytes(fsys, out)
		if err != nil {
			return nil, err
		}
		files[out] = data
	}
	if present && !single {
		err = fs.WalkDir(fsys, out, func(name string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.Type()&fs.ModeSymlink != 0 {
				return fmt.Errorf("%s is a symlink; export a regular token set", name)
			}
			if entry.IsDir() || !strings.HasSuffix(name, ".json") {
				return nil
			}
			data, err := studioOutputBytes(fsys, name)
			if err != nil {
				return err
			}
			files[name] = data
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

func snapshotStudioFiles(files map[string][]byte, out string, single bool) (StudioSnapshot, error) {
	if len(files) == 0 {
		return StudioSnapshot{Out: out, SingleFile: single, Files: map[string]string{}, Tokens: map[string]map[string]string{}, Metadata: map[string]string{}}, nil
	}
	return SnapshotTokensStudio(files, out, single)
}

// Refuse links in any path component before reading a committed designer file.
func studioPathExists(fsys fs.FS, name string, directory bool) (bool, error) {
	if !validStudioPath(name) {
		return false, fmt.Errorf("invalid project-relative Studio output %q", name)
	}
	parent := "."
	parts := strings.Split(name, "/")
	for index, part := range parts {
		entries, err := fs.ReadDir(fsys, parent)
		if err != nil {
			return false, err
		}
		entryIndex := slices.IndexFunc(entries, func(entry fs.DirEntry) bool { return entry.Name() == part })
		if entryIndex < 0 {
			return false, nil
		}
		entry := entries[entryIndex]
		shouldBeDir := index < len(parts)-1 || directory
		if entry.Type()&fs.ModeSymlink != 0 || (shouldBeDir && !entry.IsDir()) || (!shouldBeDir && !entry.Type().IsRegular()) {
			return false, fmt.Errorf("%s is not a regular Studio file or directory; check the configured output", path.Join(parent, part))
		}
		parent = path.Join(parent, part)
	}
	return true, nil
}

func studioOutputBytes(fsys fs.FS, name string) ([]byte, error) {
	file, err := fsys.Open(name)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.Join(fmt.Errorf("%s is not a readable regular Studio file", name), err, file.Close())
	}
	data, readErr := io.ReadAll(io.LimitReader(file, (16<<20)+1))
	if err = errors.Join(readErr, file.Close()); err != nil {
		return nil, err
	}
	if len(data) > 16<<20 {
		return nil, fmt.Errorf("Studio file %s exceeds 16 MiB", name)
	}
	return data, nil
}

// RuleStudioUnreconciled is the default-error lint and write guard for designer edits.
const RuleStudioUnreconciled = "tokens-studio-unreconciled"

// StudioReviewFindings names unreconciled designer changes for selected
// platforms. The same findings prevent builds from overwriting those files.
func StudioReviewFindings(p *project.Project, filter []string) ([]diag.Diagnostic, diag.Tally) {
	tally := diag.Tally{Noun: "tokens"}
	if !HasStudioOutputs(p) || p.FS == nil || p.Tokens == nil || !slices.ContainsFunc(p.Config.Platforms, func(pl config.Platform) bool { return selectedStudioPlatform(pl, filter) }) {
		tally.NotApplicable = "no Tokens Studio output selected"
		return nil, tally
	}
	reports, err := reviewStudio(p, filter)
	if err != nil {
		return []diag.Diagnostic{{Rule: RuleStudioUnreconciled, Severity: diag.Error, File: LockFile, Message: fmt.Sprintf("Could not review Tokens Studio output: %v. Inspect the export and run `airframe reconcile tokens-studio --dry-run`.", err), Docs: diag.DocsURL(RuleStudioUnreconciled)}}, tally
	}
	if len(reports) == 0 {
		tally.NotApplicable = "no accepted Tokens Studio receipt"
		return nil, tally
	}
	var findings []diag.Diagnostic
	for _, review := range reports {
		tally.Files += review.Files
		tally.Items += review.Compared
		for _, change := range review.Changes {
			file := review.Out
			key := change.Metadata
			token := ""
			if change.Token != "" {
				key = change.Set + "/" + change.Token
				token = strings.ReplaceAll(change.Token, ".", "-")
				if !review.SingleFile {
					file = path.Join(file, change.Set+".json")
				}
			}
			findings = append(findings, diag.Diagnostic{Rule: RuleStudioUnreconciled, Severity: diag.Error, File: file, Path: key, Token: token, Message: fmt.Sprintf("Tokens Studio %s: %s (%s). Review the change with `airframe reconcile tokens-studio --dry-run` before rebuilding.", review.Platform, key, change.Kind), Docs: diag.DocsURL(RuleStudioUnreconciled)})
		}
	}
	return findings, tally
}

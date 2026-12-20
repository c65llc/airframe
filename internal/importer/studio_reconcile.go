// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
)

// StudioReconcileChange describes a proposed designer edit and the normalized
// Airframe definitions from the current source projection and working output.
// Omitted definitions mean that the token is absent from the respective set.
type StudioReconcileChange struct {
	emit.StudioChange
	Source   map[string]any `json:"source,omitempty"`
	Designer map[string]any `json:"designer,omitempty"`
}

// StudioReconcilePreview reports changes in one platform and retains the
// exact files reviewed for later optimistic approval and proof.
type StudioReconcilePreview struct {
	Platform string                  `json:"platform"`
	Out      string                  `json:"out"`
	Changes  []StudioReconcileChange `json:"changes"`
	Review   emit.StudioReview       `json:"-"`
}

// PreviewStudioReconcile normalizes the immutable source and designer bytes
// compared by the receipt reviewer, disclosing both sides of a conflict.
// It performs no writes and does not select which value should win.
func PreviewStudioReconcile(p *project.Project) ([]StudioReconcilePreview, error) {
	reviews, err := emit.ReviewStudio(p)
	if err != nil {
		return nil, err
	}
	var result []StudioReconcilePreview
	for _, review := range reviews {
		if len(review.Changes) == 0 {
			continue
		}
		index := slices.IndexFunc(p.Config.Platforms, func(pl config.Platform) bool { return pl.Name == review.Platform })
		platform := p.Config.Platforms[index]
		out, _ := emit.StudioOutputLayout(p.Config.Content, platform)
		source, err := readStudio(studioMemoryFiles(review.SourceFiles), out)
		if err != nil {
			return nil, err
		}
		designer := &studioDocument{sets: map[string]map[string]studioToken{}}
		if len(review.DesignerFiles) > 0 {
			designer, err = readStudio(studioMemoryFiles(review.DesignerFiles), review.Out)
			if err != nil {
				return nil, err
			}
		}
		entry := StudioReconcilePreview{Platform: review.Platform, Out: review.Out, Review: review}
		for _, change := range review.Changes {
			planned := StudioReconcileChange{StudioChange: change}
			if token, ok := source.sets[change.Set][change.Token]; ok {
				planned.Source, err = normalizeStudioReviewToken(token)
				if err != nil {
					return nil, fmt.Errorf("normalize source %s/%s: %w", change.Set, change.Token, err)
				}
			}
			if token, ok := designer.sets[change.Set][change.Token]; ok {
				planned.Designer, err = normalizeStudioReviewToken(token)
				if err != nil {
					return nil, fmt.Errorf("normalize designer %s/%s: %w", change.Set, change.Token, err)
				}
			}
			entry.Changes = append(entry.Changes, planned)
		}
		result = append(result, entry)
	}
	return result, nil
}

func studioMemoryFiles(files map[string][]byte) project.MemFS {
	result := project.MemFS{}
	for name, data := range files {
		result[name] = string(data)
	}
	return result
}

// Convert ordered emitter objects to ordinary JSON values for the review API.
func normalizeStudioReviewToken(token studioToken) (map[string]any, error) {
	normalized, err := normalizeStudioToken(token)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(normalized)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

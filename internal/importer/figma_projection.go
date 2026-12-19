// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

type figmaProjection struct {
	records []figmaNormalizedRecord
	remBase float64
}
type figmaProjectedRecord struct {
	figmaNormalizedRecord
	IsValueUnchanged bool
}

// projectFigmaValues uses the real emitter so preservation follows its
// filters, alias flattening, fonts and color mapping without copying policy.
func projectFigmaValues(p *project.Project, platform config.Platform) (*figmaProjection, error) {
	files, remBase, err := projectFigmaFiles(p, platform)
	if err != nil {
		return nil, err
	}
	return readFigmaProjection(p, remBase, files)
}

// projectFigmaFiles builds the native projection before import-specific type
// inference. Drift uses the same files and canonical token types directly.
func projectFigmaFiles(p *project.Project, platform config.Platform) (map[string][]byte, float64, error) {
	if p == nil || p.Config == nil || p.Tokens == nil {
		return nil, 0, &FigmaError{Problem: "projection needs a loaded project; load airframe.yaml before retrying"}
	}
	remBase := float64(16)
	if raw, hasOption := platform.Option("remBase"); hasOption {
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil || value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, 0, &FigmaError{File: config.File, Problem: "platform " + platform.Name + " remBase must be finite and positive; correct options.remBase", Cause: err}
		}
		remBase = value
	} else if _, isPresent := platform.Options["remBase"]; isPresent {
		return nil, 0, &FigmaError{File: config.File, Problem: "platform " + platform.Name + " remBase must be a numeric scalar; correct options.remBase"}
	}
	if err := checkFigmaProjectionWork(p); err != nil {
		return nil, 0, err
	}
	files, err := emit.Figma(p, platform)
	if err != nil {
		return nil, 0, &FigmaError{File: config.File, Problem: "cannot project the current system; fix its Figma platform options or token values", Cause: err}
	}
	return files, remBase, nil
}

func mapFigmaProjection(p *project.Project, files map[string][]byte) (*figmaMapping, error) {
	memory := project.MemFS{}
	for name, data := range files {
		if strings.HasSuffix(name, ".json") {
			memory[name] = string(data)
		}
	}
	if len(memory) == 0 {
		return nil, nil
	}
	document, err := readFigma(memory, ".")
	if err != nil {
		return nil, err
	}
	return mapFigma(p.Config, p.Tokens, document, figmaMappingOptions{})
}

func readFigmaProjection(p *project.Project, remBase float64, files map[string][]byte) (*figmaProjection, error) {
	mapping, err := mapFigmaProjection(p, files)
	if err != nil {
		return nil, err
	}
	if mapping == nil {
		return &figmaProjection{records: []figmaNormalizedRecord{}, remBase: remBase}, nil
	}
	records, err := normalizeFigmaMapping(p.Tokens, mapping, figmaNormalizationOptions{RemBase: remBase})
	if err != nil {
		return nil, err
	}
	return &figmaProjection{records: records, remBase: remBase}, nil
}

// reconcileFigmaProjection marks value/alias cells the planner must leave alone.
// Metadata changes remain independent even when a value is unchanged.
// A broad source context must match every overlapping baseline context.
func reconcileFigmaProjection(baseline *figmaProjection, incoming []figmaNormalizedRecord) ([]figmaProjectedRecord, error) {
	if baseline == nil || baseline.remBase <= 0 || math.IsNaN(baseline.remBase) || math.IsInf(baseline.remBase, 0) {
		return nil, &FigmaError{Problem: "comparison needs a valid exported baseline; project the current system before retrying"}
	}
	type cell struct {
		record  figmaNormalizedRecord
		context config.Context
	}
	index := map[string][]cell{}
	for _, record := range baseline.records {
		index[record.Token] = append(index[record.Token], cell{record, record.Context.Context()})
	}
	result := make([]figmaProjectedRecord, 0, len(incoming))
	for _, record := range incoming {
		context := record.Context.Context()
		hasMatch, isUnchanged := false, true
		for _, expected := range index[record.Token] {
			isCompatible := true
			for axis, value := range context {
				if other, exists := expected.context[axis]; exists && value != other {
					isCompatible = false
					break
				}
			}
			if !isCompatible {
				continue
			}
			hasMatch = true
			if !sameFigmaProjectedValue(expected.record, record, baseline.remBase) {
				isUnchanged = false
				break
			}
		}
		result = append(result, figmaProjectedRecord{record, hasMatch && isUnchanged})
	}
	return result, nil
}

// Eight float64 ULPs allow unit arithmetic, without an absolute floor
// that would hide meaningful edits to small numbers.
const figmaNumericNoise = 8 * (1.0 / (1 << 52))

func sameFigmaNumber(expected, actual float64, allowFloat32 bool) bool {
	near := func(a, b float64) bool {
		return !math.IsNaN(a) && !math.IsNaN(b) && !math.IsInf(a, 0) && !math.IsInf(b, 0) && math.Abs(a-b) <= figmaNumericNoise*max(math.Abs(a), math.Abs(b))
	}
	return near(expected, actual) || (allowFloat32 && near(float64(float32(expected)), actual))
}

// Inputs come from scalar normalization; compare in native units and
// honor alias identity before looking at literal values.
func sameFigmaProjectedValue(expected, actual figmaNormalizedRecord, remBase float64) bool {
	if expected.Type != actual.Type || expected.Value.Alias != actual.Value.Alias {
		return false
	}
	if expected.Value.Alias != "" {
		return true
	}
	switch value := expected.Value.Lit.(type) {
	case float64:
		other, isNumber := actual.Value.Lit.(float64)
		return isNumber && sameFigmaNumber(value, other, true)
	case tokens.Dim:
		other, isDimension := actual.Value.Lit.(tokens.Dim)
		pixels := func(d tokens.Dim) float64 {
			if d.Unit == "rem" {
				return d.V * remBase
			}
			return d.V
		}
		return isDimension && sameFigmaNumber(pixels(value), pixels(other), true)
	case tokens.Duration:
		other, isDuration := actual.Value.Lit.(tokens.Duration)
		seconds := func(d tokens.Duration) float64 {
			if d.Unit == "ms" {
				return d.V / 1000
			}
			return d.V
		}
		milliseconds := func(d tokens.Duration) float64 {
			if d.Unit == "s" {
				return d.V * 1000
			}
			return d.V
		}
		// Native import rounds nonnegative TIMING values to integer milliseconds.
		// Match that exact representation, never a broad duration epsilon.
		return isDuration && (sameFigmaNumber(seconds(value), seconds(other), false) || milliseconds(value) >= 0 && sameFigmaNumber(math.Round(milliseconds(value)), milliseconds(other), false))
	case color.OKLCH:
		other, isColor := actual.Value.Lit.(color.OKLCH)
		red, green, blue := rawFigmaSRGB(expected.Source.Value, value)
		otherRed, otherGreen, otherBlue := rawFigmaSRGB(actual.Source.Value, other)
		return isColor && math.Abs(red-otherRed) <= 0.5/255+figmaNumericNoise && math.Abs(green-otherGreen) <= 0.5/255+figmaNumericNoise && math.Abs(blue-otherBlue) <= 0.5/255+figmaNumericNoise && math.Abs(rawFigmaAlpha(expected.Source.Value, value.Alpha)-rawFigmaAlpha(actual.Source.Value, other.Alpha)) <= 0.001+figmaNumericNoise
	default:
		families, isFamily := expected.Value.Lit.([]string)
		other, isOtherFamily := actual.Value.Lit.([]string)
		return isFamily && isOtherFamily && slices.Equal(families, other)
	}
}

// The real emitter currently probes every loaded axis before discovering which
// ones affect each token. Bound that work before its Cartesian allocation.
func checkFigmaProjectionWork(p *project.Project) error {
	fail := func(problem string) error {
		return &FigmaError{File: config.File, Problem: problem + "; defer unused axes or split the project before importing"}
	}
	if len(p.Tokens.Tokens) == 0 {
		return nil
	}
	count, cost := 1, 1
	for _, axis := range p.Config.Axes {
		if !axis.Deferred() && len(axis.Values) > 1 {
			if count > 4096/len(axis.Values) {
				return fail("Figma projection exceeds 4096 loaded contexts")
			}
			count *= len(axis.Values)
			cost += 1 + len(axis.Values)
		}
	}
	if len(p.Tokens.Tokens) > 1000000/(count*cost) {
		return fail("Figma projection exceeds 1000000 estimated comparisons")
	}
	return nil
}

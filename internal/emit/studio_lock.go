// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/ojson"
)

// StudioSnapshot identifies a Tokens Studio output layout and hashes all of
// its files, individual DTCG token leaves, and set/theme metadata. It stores
// no token values. Token hashes are independent of JSON key order and spacing;
// file hashes normalize CRLF to LF, like the generated-output check.
type StudioSnapshot struct {
	Out        string                       `json:"out"`
	SingleFile bool                         `json:"singleFile"`
	Files      map[string]string            `json:"files"`
	Tokens     map[string]map[string]string `json:"tokens"`
	Metadata   map[string]string            `json:"metadata"`
}

// SnapshotTokensStudio creates a receipt from the complete emitted DTCG file
// map for one platform. Duplicate keys and malformed set layouts are refused.
func SnapshotTokensStudio(files map[string][]byte, out string, single bool) (StudioSnapshot, error) {
	if !validStudioPath(out) || len(files) == 0 || (single && len(files) != 1) {
		return StudioSnapshot{}, fmt.Errorf("invalid Tokens Studio snapshot layout; build a complete output first")
	}
	snapshot := StudioSnapshot{Out: out, SingleFile: single, Files: map[string]string{}, Tokens: map[string]map[string]string{}, Metadata: map[string]string{}}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		data := files[name]
		if len(data) > 16<<20 {
			return StudioSnapshot{}, fmt.Errorf("Tokens Studio snapshot file %s exceeds 16 MiB; split the export", name)
		}
		rel, err := studioRelativeFile(name, out, single)
		if err != nil {
			return StudioSnapshot{}, err
		}
		if _, err := ojson.Parse(data); err != nil {
			return StudioSnapshot{}, fmt.Errorf("Tokens Studio file %s: %w", name, err)
		}
		var value any
		if err := json.Unmarshal(data, &value); err != nil {
			return StudioSnapshot{}, fmt.Errorf("Tokens Studio file %s: %w", name, err)
		}
		snapshot.Files[name] = studioDigest(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
		if single {
			doc, ok := value.(map[string]any)
			if !ok {
				return StudioSnapshot{}, fmt.Errorf("Tokens Studio single-file output %s must be an object", name)
			}
			for _, set := range slices.Sorted(maps.Keys(doc)) {
				content := doc[set]
				if strings.HasPrefix(set, "$") {
					snapshot.Metadata[set] = studioValueDigest(content)
					continue
				}
				if err := snapshot.addSet(set, content); err != nil {
					return StudioSnapshot{}, fmt.Errorf("Tokens Studio file %s: %w", name, err)
				}
			}
			continue
		}
		set := strings.TrimSuffix(rel, ".json")
		if path.Base(set) == set && strings.HasPrefix(set, "$") {
			snapshot.Metadata[set] = studioValueDigest(value)
			continue
		}
		if err := snapshot.addSet(set, value); err != nil {
			return StudioSnapshot{}, fmt.Errorf("Tokens Studio file %s: %w", name, err)
		}
	}
	return snapshot, nil
}

func validStudioPath(name string) bool {
	return name != "." && fs.ValidPath(name) && !strings.ContainsAny(name, `\:`)
}

func studioRelativeFile(name, out string, single bool) (string, error) {
	if !validStudioPath(name) || !strings.HasSuffix(name, ".json") {
		return "", fmt.Errorf("invalid Tokens Studio snapshot file %s; use a project-relative JSON export", name)
	}
	if single {
		if name != out {
			return "", fmt.Errorf("Tokens Studio single-file path %s does not match %s", name, out)
		}
		return name, nil
	}
	rel, ok := strings.CutPrefix(name, out+"/")
	if !ok {
		return "", fmt.Errorf("Tokens Studio file %s is outside output %s", name, out)
	}
	return rel, nil
}

func (s StudioSnapshot) addSet(set string, value any) error {
	group, ok := value.(map[string]any)
	if !ok || set == "" || strings.Contains(set, "#") {
		return fmt.Errorf("invalid token set %q; export W3C DTCG token groups", set)
	}
	s.Tokens[set] = map[string]string{}
	return s.snapshotGroup(set, nil, group)
}

func (s StudioSnapshot) snapshotGroup(set string, parts []string, group map[string]any) error {
	name := strings.Join(parts, ".")
	if _, leaf := group["$value"]; leaf {
		if name == "" {
			return fmt.Errorf("token set %q cannot itself be a token", set)
		}
		s.Tokens[set][name] = studioValueDigest(group)
		return nil
	}
	for _, key := range slices.Sorted(maps.Keys(group)) {
		value := group[key]
		if strings.HasPrefix(key, "$") {
			s.Metadata[set+"#"+name+"/"+key] = studioValueDigest(value)
			continue
		}
		child, ok := value.(map[string]any)
		if !ok || key == "" || strings.ContainsAny(key, ".#/") {
			return fmt.Errorf("invalid W3C DTCG group %s.%s in set %s", name, key, set)
		}
		if err := s.snapshotGroup(set, append(slices.Clone(parts), key), child); err != nil {
			return err
		}
	}
	return nil
}

func studioValueDigest(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		panic("emit: parsed JSON value cannot be marshaled: " + err.Error())
	}
	return studioDigest(data)
}

func studioDigest(data []byte) string {
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

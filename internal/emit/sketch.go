// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"archive/zip"
	"bytes"
	"crypto/sha1" // #nosec G505 -- RFC 9562 UUIDv5 namespacing, not authentication.
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

type sketchObject map[string]any
type sketchUUID [16]byte

var sketchURLNamespace = sketchUUID{0x6b, 0xa7, 0xb8, 0x11, 0x9d, 0xad, 0x11, 0xd1, 0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8}
var sketchRootNamespace = sketchUUIDv5(sketchURLNamespace, "https://uijig.com/sketch")

func sketchUUIDv5(namespace sketchUUID, name string) sketchUUID {
	data := append(slices.Clone(namespace[:]), []byte(name)...)
	digest := sha1.Sum(data) // #nosec G401 -- UUIDv5 stable names, not cryptography.
	var id sketchUUID
	copy(id[:], digest[:])
	id[6] = (id[6] & 0x0f) | 0x50
	id[8] = (id[8] & 0x3f) | 0x80
	return id
}

func (id sketchUUID) String() string {
	return strings.ToUpper(fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:]))
}

type sketchIdentity struct{ namespace sketchUUID }

func (i sketchIdentity) object(kind, name string) string {
	var data bytes.Buffer
	encoder := json.NewEncoder(&data)
	encoder.SetEscapeHTML(false)
	// An array of two strings is always JSON-serializable.
	_ = encoder.Encode([2]string{kind, name})
	return sketchUUIDv5(i.namespace, strings.TrimSuffix(data.String(), "\n")).String()
}

type sketchSettings struct {
	projectID  string
	axes       []config.Axis
	primitives bool
}

const sketchContextLimit = 4096

func sketchOptions(p *project.Project, pl config.Platform) (sketchSettings, error) {
	var settings sketchSettings
	opts, err := pl.SketchOptions()
	if err != nil {
		return settings, err
	}
	settings.projectID = opts.ProjectID
	settings.primitives = opts.Primitives
	axisNames := opts.Axes
	if !opts.AxesSpecified && slices.ContainsFunc(p.Config.Axes, func(a config.Axis) bool { return a.Name == "appearance" && !a.Deferred() }) {
		axisNames = []string{"appearance"}
	}
	if err := p.Config.CheckAxes(axisNames); err != nil {
		return settings, fmt.Errorf("options.sketch.axes: %w", err)
	}
	contexts := 1
	for _, name := range axisNames {
		for _, axis := range p.Config.Axes {
			if axis.Name != name {
				continue
			}
			if len(axis.Values) == 0 || contexts > sketchContextLimit/len(axis.Values) {
				return settings, fmt.Errorf("Sketch library projection exceeds %d mode combinations; select fewer axes", sketchContextLimit)
			}
			contexts *= len(axis.Values)
			settings.axes = append(settings.axes, axis)
		}
	}
	return settings, nil
}

type sketchResource struct {
	Token string `json:"token"`
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	ID    string `json:"id"`
}

type sketchSkipped struct {
	Token  string `json:"token"`
	Type   string `json:"type"`
	Reason string `json:"reason"`
}

type sketchMode struct {
	Key          string           `json:"key"`
	File         string           `json:"file"`
	Resources    []sketchResource `json:"resources"`
	MappedColors []string         `json:"mappedColors"`
	Notes        []sketchNote     `json:"notes,omitempty"`
}

type sketchManifest struct {
	Version    int             `json:"version"`
	ProjectID  string          `json:"projectId"`
	Axes       []string        `json:"axes"`
	FixedModes config.Context  `json:"fixedModes"`
	Modes      []sketchMode    `json:"modes"`
	Skipped    []sketchSkipped `json:"skipped"`
}

// Sketch exports deterministic portable Sketch 146 resource libraries and a
// manifest. Each selected mode has its own document identity and the same
// stable resource IDs. Returned paths are relative to the project.
func Sketch(p *project.Project, pl config.Platform) (map[string][]byte, error) {
	settings, err := sketchOptions(p, pl)
	if err != nil {
		return nil, err
	}
	identity := sketchIdentity{namespace: sketchUUIDv5(sketchRootNamespace, settings.projectID)}
	baseContext := p.Config.Contexts(nil)[0]
	manifest := sketchManifest{Version: 1, ProjectID: settings.projectID, Axes: []string{}, FixedModes: maps.Clone(baseContext), Modes: []sketchMode{}, Skipped: []sketchSkipped{}}
	for _, axis := range settings.axes {
		manifest.Axes = append(manifest.Axes, axis.Name)
		delete(manifest.FixedModes, axis.Name)
	}
	var resources []*tokens.Token
	for _, token := range selected(p, pl, "sketch") {
		why := ""
		switch {
		case token.Retired:
			why = "retired"
		case sketchKind(token.Type) == "":
			why = "no Sketch swatch or shared style representation"
		case token.Type == "color" && token.Tier == "primitive" && !settings.primitives:
			why = "primitive excluded; set options.sketch.primitives"
		}
		if why != "" {
			manifest.Skipped = append(manifest.Skipped, sketchSkipped{Token: token.Name, Type: token.Type, Reason: why})
		} else {
			resources = append(resources, token)
		}
	}
	dir := outPath(p, pl, "sketch")
	files := map[string][]byte{}
	swatchIDs := map[string]string{}
	for _, token := range resources {
		if token.Type == "color" {
			swatchIDs[token.Name] = identity.object("swatch", token.Name)
		}
	}
	for _, selection := range combos(settings.axes) {
		ctx := maps.Clone(baseContext)
		maps.Copy(ctx, selection)
		key, filename := sketchModeName(selection)
		if len(selection) != 0 {
			parsed, err := p.Config.ParseModeKey(key)
			if err != nil || !maps.Equal(parsed.Context(), selection) {
				return nil, fmt.Errorf("Sketch mode %q is ambiguous; use axis and value names that form a valid mode key", key)
			}
		}
		mode := sketchMode{Key: key, File: filename, Resources: []sketchResource{}, MappedColors: []string{}}
		swatches, textStyles, layerStyles := []sketchObject{}, []sketchObject{}, []sketchObject{}
		for _, token := range resources {
			value, err := p.Tokens.Resolve(token.Name, ctx)
			if err != nil {
				return nil, fmt.Errorf("Sketch token %q in %s: %w", token.Name, key, err)
			}
			kind := sketchKind(token.Type)
			resource := sketchResource{Token: token.Name, Kind: kind, Name: strings.Join(token.Path, "/"), ID: identity.object(kind, token.Name)}
			projection := sketchProjection{resource: resource, identity: identity, swatchIDs: swatchIDs}
			if kind == "swatch" {
				rgb, ok := value.Lit.(color.OKLCH)
				if !ok {
					return nil, fmt.Errorf("Sketch color %q resolved to %T", token.Name, value.Lit)
				}
				swatches = append(swatches, sketchClass("swatch", sketchObject{"do_objectID": resource.ID, "name": resource.Name, "value": projection.color(rgb, "")}))
			} else {
				raw := sketchRawValue(p.Tokens, token.Name, ctx)
				style, err := projection.style(value, raw)
				if err != nil {
					return nil, fmt.Errorf("Sketch style %q in %s: %w", token.Name, key, err)
				}
				if kind == "text-style" {
					textStyles = append(textStyles, style)
				} else {
					layerStyles = append(layerStyles, style)
				}
			}
			if projection.mappedColor {
				mode.MappedColors = append(mode.MappedColors, token.Name)
			}
			for _, note := range projection.notes {
				mode.Notes = append(mode.Notes, sketchNote{Token: token.Name, Problem: note})
			}
			mode.Resources = append(mode.Resources, resource)
		}
		data, err := sketchLibraryArchive(identity, key, swatches, textStyles, layerStyles)
		if err != nil {
			return nil, err
		}
		files[path.Join(dir, filename)] = data
		manifest.Modes = append(manifest.Modes, mode)
	}
	data, err := encodeTS(manifest)
	if err != nil {
		return nil, err
	}
	files[path.Join(dir, "manifest.json")] = data
	return files, nil
}

func sketchSegment(value string) string {
	if value != "" && !strings.ContainsFunc(value, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-')
	}) {
		return value
	}
	return "~" + hex.EncodeToString([]byte(value))
}

func sketchModeName(ctx config.Context) (string, string) {
	if len(ctx) == 0 {
		return "base", "library-base.sketch"
	}
	var keys, paths []string
	for _, name := range slices.Sorted(maps.Keys(ctx)) {
		keys = append(keys, name+":"+ctx[name])
		paths = append(paths, sketchSegment(name)+"="+sketchSegment(ctx[name]))
	}
	return strings.Join(keys, "+"), "library-" + strings.Join(paths, "+") + ".sketch"
}

func sketchClass(class string, properties sketchObject) sketchObject {
	properties["_class"] = class
	return properties
}

func sketchLibraryArchive(identity sketchIdentity, key string, swatches, textStyles, layerStyles []sketchObject) ([]byte, error) {
	const pageName = "Library"
	pageID := identity.object("page", pageName)
	pagePath := "pages/" + pageID
	empty := []any{}
	ruler := sketchClass("rulerData", sketchObject{"base": 0, "guides": empty})
	page := sketchClass("page", sketchObject{
		"do_objectID": pageID, "booleanOperation": -1, "hasClickThrough": true,
		"exportOptions":       sketchClass("exportOptions", sketchObject{"exportFormats": empty, "includedLayerIds": empty, "layerOptions": 0, "shouldTrim": false}),
		"frame":               sketchClass("rect", sketchObject{"x": 0, "y": 0, "width": 0, "height": 0, "constrainProportions": false}),
		"horizontalRulerData": ruler, "verticalRulerData": ruler,
		"isFixedToViewport": false, "isFlippedHorizontal": false, "isFlippedVertical": false,
		"isLocked": false, "isTemplate": false, "isVisible": true, "layerListExpandedType": 0,
		"name": pageName, "nameIsFixed": true, "resizingConstraint": 63, "resizingType": 0,
		"rotation": 0, "shouldBreakMaskChain": false, "layers": empty,
	})
	document := sketchClass("document", sketchObject{
		"do_objectID": identity.object("document", key),
		"assets":      sketchClass("assetCollection", sketchObject{"do_objectID": identity.object("container", "assets"), "colorAssets": empty, "gradientAssets": empty, "images": empty, "colors": empty, "gradients": empty, "exportPresets": empty}),
		"colorSpace":  1, "currentPageIndex": 0, "foreignLayerStyles": empty, "foreignSymbols": empty,
		"foreignTextStyles": empty, "foreignSwatches": empty, "perDocumentLibraries": empty,
		"layerStyles":     sketchClass("sharedStyleContainer", sketchObject{"objects": layerStyles}),
		"layerTextStyles": sketchClass("sharedTextStyleContainer", sketchObject{"objects": textStyles}),
		"sharedSwatches":  sketchClass("swatchContainer", sketchObject{"objects": swatches}),
		"pages":           []sketchObject{sketchClass("MSJSONFileReference", sketchObject{"_ref_class": "MSImmutablePage", "_ref": pagePath})},
	})
	created := sketchObject{"commit": "Airframe", "appVersion": "96", "build": 0, "app": "com.bohemiancoding.sketch3", "compatibilityVersion": 99, "version": 146, "variant": "NONAPPSTORE"}
	meta := maps.Clone(created)
	meta["created"] = created
	meta["pagesAndArtboards"] = sketchObject{pageID: sketchObject{"name": pageName, "artboards": sketchObject{}}}
	meta["autosaved"] = 0
	meta["saveHistory"] = empty
	return sketchZIP(map[string]sketchObject{
		"document.json": document, "meta.json": meta,
		"user.json":        {"document": sketchObject{"pageListHeight": 100, "pageListCollapsed": 0}},
		pagePath + ".json": page,
	})
}

func sketchZIP(entries map[string]sketchObject) ([]byte, error) {
	var data bytes.Buffer
	archive := zip.NewWriter(&data)
	for _, name := range slices.Sorted(maps.Keys(entries)) {
		encoded, err := encodeTS(entries[name])
		if err != nil {
			return nil, err
		}
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		header.SetModTime(time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC))
		header.SetMode(0644)
		file, err := archive.CreateHeader(header)
		if err != nil {
			return nil, err
		}
		if _, err := file.Write(encoded); err != nil {
			return nil, err
		}
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return data.Bytes(), nil
}

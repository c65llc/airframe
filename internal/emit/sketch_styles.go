// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"fmt"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/tokens"
)

type sketchNote struct {
	Token   string `json:"token"`
	Problem string `json:"problem"`
}

func sketchKind(typ string) string {
	switch typ {
	case "color":
		return "swatch"
	case "typography":
		return "text-style"
	case "shadow", "border":
		return "layer-style"
	}
	return ""
}

// sketchRawValue follows whole-token aliases so composite property references
// can retain a swatch binding after the effective literal has been resolved.
func sketchRawValue(set *tokens.Set, name string, ctx config.Context) *tokens.Value {
	value, _ := set.ValueFor(name, ctx)
	for value != nil && value.Alias != "" {
		value, _ = set.ValueFor(value.Alias, ctx)
	}
	return value
}

type sketchProjection struct {
	identity    sketchIdentity
	resource    sketchResource
	swatchIDs   map[string]string
	mappedColor bool
	notes       []string
}

func (p *sketchProjection) color(rgb color.OKLCH, reference string) sketchObject {
	if !color.InSRGB(rgb, 1e-9) {
		p.mappedColor = true
	}
	r, g, b := rgb.ToSRGB(color.CSSColor4)
	result := sketchClass("color", sketchObject{"red": zero(r), "green": zero(g), "blue": zero(b), "alpha": zero(rgb.Alpha)})
	if id := p.swatchIDs[reference]; id != "" {
		result["swatchID"] = id
	}
	return result
}

func sketchGraphicsContext() sketchObject {
	return sketchClass("graphicsContextSettings", sketchObject{"blendMode": 0, "opacity": 1})
}

func sketchBorderOptions() sketchObject {
	return sketchClass("borderOptions", sketchObject{"isEnabled": false, "dashPattern": []float64{}, "lineCapStyle": 0, "lineJoinStyle": 0})
}

func (p *sketchProjection) style(value, raw *tokens.Value) (sketchObject, error) {
	style := sketchClass("style", sketchObject{
		"do_objectID":   p.identity.object("style", p.resource.Token),
		"borderOptions": sketchBorderOptions(), "startMarkerType": 0, "endMarkerType": 0,
		"miterLimit": 10, "windingRule": 1, "innerShadows": []sketchObject{},
		"colorControls": sketchClass("colorControls", sketchObject{"isEnabled": false, "brightness": 0, "contrast": 1, "hue": 0, "saturation": 1}),
	})
	switch literal := value.Lit.(type) {
	case tokens.Composite:
		switch literal.Type {
		case "typography":
			p.textStyle(style, literal)
		case "border":
			p.borderStyle(style, literal, raw)
		default:
			return nil, fmt.Errorf("unsupported composite %s", literal.Type)
		}
	case []tokens.Shadow:
		p.shadowStyle(style, literal, raw)
	default:
		return nil, fmt.Errorf("expected a shared style literal, got %T", value.Lit)
	}
	return sketchClass("sharedStyle", sketchObject{"do_objectID": p.resource.ID, "name": p.resource.Name, "value": style}), nil
}

func sketchPoints(dim tokens.Dim) float64 {
	if dim.Unit == "rem" {
		return dim.V * remPx
	}
	return dim.V
}

func sketchAlias(value *tokens.Value) string {
	if value == nil {
		return ""
	}
	return value.Alias
}

func (p *sketchProjection) textStyle(style sketchObject, value tokens.Composite) {
	family := value.Part("fontFamily").Lit.([]string)
	size := sketchPoints(value.Part("fontSize").Lit.(tokens.Dim))
	weight := value.Part("fontWeight").Lit.(float64)
	lineHeight := value.Part("lineHeight").Lit.(float64) * size
	kerning := sketchPoints(value.Part("letterSpacing").Lit.(tokens.Dim))
	// Sketch stores one font face, not a CSS fallback stack. Preserve the
	// first authored family and the standard OpenType wght variation axis.
	// The actual font's availability and variation support are editor facts.
	font := sketchClass("fontDescriptor", sketchObject{"attributes": sketchObject{"name": family[0], "size": size, "variation": sketchObject{"2003265652": weight}}})
	if len(family) > 1 {
		p.notes = append(p.notes, "Sketch stores one font face; only the first font family is written")
	}
	p.notes = append(p.notes, "Font weight uses the OpenType wght variation; verify the selected face supports that axis")
	style["textStyle"] = sketchClass("textStyle", sketchObject{"verticalAlignment": 0, "encodedAttributes": sketchObject{
		"MSAttributedStringFontAttribute": font,
		"kerning":                         kerning,
		"paragraphStyle":                  sketchClass("paragraphStyle", sketchObject{"alignment": 0, "minimumLineHeight": lineHeight, "maximumLineHeight": lineHeight}),
	}})
}

func (p *sketchProjection) shadowStyle(style sketchObject, shadows []tokens.Shadow, raw *tokens.Value) {
	outer, inner := []sketchObject{}, []sketchObject{}
	for i, layer := range shadows {
		class := "shadow"
		if layer.Inset {
			class = "innerShadow"
		}
		record := sketchClass(class, sketchObject{"isEnabled": true, "blurRadius": sketchPoints(layer.Blur),
			"color": p.color(layer.Color, sketchAlias(raw.ShadowPart(i, "color"))), "contextSettings": sketchGraphicsContext(),
			"offsetX": sketchPoints(layer.OffsetX), "offsetY": sketchPoints(layer.OffsetY), "spread": sketchPoints(layer.Spread)})
		if layer.Inset {
			inner = append(inner, record)
		} else {
			outer = append(outer, record)
		}
	}
	style["shadows"], style["innerShadows"] = outer, inner
}

func sketchGradient() sketchObject {
	return sketchClass("gradient", sketchObject{"gradientType": 0, "elipseLength": 0, "from": "{0, 0}", "to": "{1, 1}",
		"stops": []sketchObject{
			sketchClass("gradientStop", sketchObject{"position": 0, "color": sketchClass("color", sketchObject{"red": 0, "green": 0, "blue": 0, "alpha": 1})}),
			sketchClass("gradientStop", sketchObject{"position": 1, "color": sketchClass("color", sketchObject{"red": 1, "green": 1, "blue": 1, "alpha": 1})}),
		}})
}

func (p *sketchProjection) borderStyle(style sketchObject, value tokens.Composite, raw *tokens.Value) {
	width := sketchPoints(value.Part("width").Lit.(tokens.Dim))
	stroke := value.Part("style").Lit.(tokens.StrokeStyle)
	if width <= 0 {
		style["borders"] = []sketchObject{}
		p.notes = append(p.notes, "Non-positive width has no visible Sketch border")
		return
	}
	options := sketchBorderOptions()
	switch stroke {
	case "solid":
	case "dashed":
		options["isEnabled"], options["dashPattern"] = true, []float64{width * 3, width * 2}
		p.notes = append(p.notes, "Dashed border uses a three-width dash and two-width gap")
	case "dotted":
		options["isEnabled"], options["dashPattern"], options["lineCapStyle"] = true, []float64{0, width * 2}, 1
		p.notes = append(p.notes, "Dotted border uses round caps and a two-width gap")
	default:
		style["borders"] = []sketchObject{}
		p.notes = append(p.notes, fmt.Sprintf("Sketch has no portable %s border representation; the style has no border", stroke))
		return
	}
	style["borderOptions"] = options
	reference := ""
	if raw != nil {
		if composite, ok := raw.Lit.(tokens.Composite); ok {
			reference = sketchAlias(composite.Part("color"))
		}
	}
	style["borders"] = []sketchObject{sketchClass("border", sketchObject{
		"isEnabled": true, "color": p.color(value.Part("color").Lit.(color.OKLCH), reference), "fillType": 0,
		"position": 0, "thickness": width, "contextSettings": sketchGraphicsContext(), "gradient": sketchGradient(),
	})}
}

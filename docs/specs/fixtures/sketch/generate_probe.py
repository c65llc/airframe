#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-only
# Copyright 2026 C65 LLC
"""Generate original schema-146 compatibility probes (test fixtures only)."""

import argparse
import json
from pathlib import Path
import uuid
import zipfile


NAMESPACE = uuid.uuid5(uuid.NAMESPACE_URL, "https://uijig.com/sketch")
PROJECT = uuid.uuid5(NAMESPACE, "uijig-sketch-format-probe")


def stable_id(kind, name):
    identity = json.dumps([kind, name], separators=(",", ":"))
    return str(uuid.uuid5(PROJECT, identity)).upper()


def object_record(class_name, **properties):
    return {"_class": class_name, **properties}


def color(red, green, blue, alpha=1, **properties):
    return object_record(
        "color", red=red, green=green, blue=blue, alpha=alpha, **properties
    )


def context():
    return object_record("graphicsContextSettings", blendMode=0, opacity=1)


def swatch(rgb):
    return object_record(
        "swatch", do_objectID=stable_id("swatch", "accent"),
        name="semantic/accent", value=color(*rgb),
    )


def layer_style(name):
    return object_record(
        "style", do_objectID=stable_id("style", name),
        borderOptions=object_record(
            "borderOptions", isEnabled=False, dashPattern=[], lineCapStyle=0,
            lineJoinStyle=0,
        ),
        startMarkerType=0, endMarkerType=0, miterLimit=10, windingRule=1,
        innerShadows=[], colorControls=object_record(
            "colorControls", isEnabled=False, brightness=0, contrast=1,
            hue=0, saturation=1,
        ),
    )


def gradient():
    return object_record(
        "gradient", gradientType=0, elipseLength=0,
        **{"from": "{0, 0}", "to": "{1, 1}"},
        stops=[
            object_record("gradientStop", position=0, color=color(0, 0, 0)),
            object_record("gradientStop", position=1, color=color(1, 1, 1)),
        ],
    )


def fill(rgb):
    return object_record(
        "fill", isEnabled=True, color=color(*rgb, swatchID=stable_id("swatch", "accent")),
        fillType=0, noiseIndex=0, noiseIntensity=0, patternFillType=1,
        patternTileScale=1, contextSettings=context(), gradient=gradient(),
    )


def export_options():
    return object_record(
        "exportOptions", exportFormats=[], includedLayerIds=[], layerOptions=0,
        shouldTrim=False,
    )


def rect(x, y, width, height):
    return object_record(
        "rect", x=x, y=y, width=width, height=height, constrainProportions=False
    )


def layer(class_name, kind, name, geometry, **properties):
    return object_record(
        class_name, do_objectID=stable_id(kind, name), booleanOperation=-1,
        exportOptions=export_options(), frame=rect(*geometry),
        isFixedToViewport=False, isFlippedHorizontal=False, isFlippedVertical=False,
        isLocked=False, isTemplate=False, isVisible=True, layerListExpandedType=0,
        name=name, nameIsFixed=True, resizingConstraint=63, resizingType=0,
        rotation=0, shouldBreakMaskChain=False, **properties,
    )


def rulers():
    return object_record("rulerData", base=0, guides=[])


def point(x, y):
    value = f"{{{x}, {y}}}"
    return object_record(
        "curvePoint", cornerRadius=0, cornerStyle=0, curveFrom=value, curveTo=value,
        hasCurveFrom=False, hasCurveTo=False, curveMode=1, point=value,
    )


def shared_styles(rgb):
    surface = layer_style("radius-shadow")
    surface["fills"] = [fill(rgb)]
    surface["shadows"] = [object_record(
        "shadow", isEnabled=True, blurRadius=4, color=color(0, 0, 0, .2),
        contextSettings=context(), offsetX=0, offsetY=2, spread=0,
    )]
    surface_style = object_record(
        "sharedStyle", do_objectID=stable_id("layer-style", "surface"),
        name="semantic/surface", value=surface,
    )
    text_style = layer_style("label-style")
    text_style["textStyle"] = object_record(
        "textStyle", verticalAlignment=0, encodedAttributes={
            "MSAttributedStringFontAttribute": object_record(
                "fontDescriptor", attributes={"name": "Helvetica", "size": 14}
            ),
            "MSAttributedStringColorAttribute": color(
                *rgb, swatchID=stable_id("swatch", "accent")
            ),
            "paragraphStyle": object_record(
                "paragraphStyle", alignment=0, minimumLineHeight=20, maximumLineHeight=20
            ),
        },
    )
    label_style = object_record(
        "sharedStyle", do_objectID=stable_id("text-style", "label"),
        name="semantic/label", value=text_style,
    )
    return surface_style, label_style


def sample_frame(rgb, shared_style_id):
    local_style = layer_style("rectangle-style")
    local_style["fills"] = [fill(rgb)]
    rectangle = layer(
        "rectangle", "layer", "Swatch sample", (12, 12, 100, 60), edited=False,
        fixedRadius=0, hasConvertedToNewRoundCorners=True, isClosed=True,
        needsConvertionToNewRoundCorners=False, pointRadiusBehaviour=1,
        points=[point(0, 0), point(1, 0), point(1, 1), point(0, 1)],
        sharedStyleID=shared_style_id, style=local_style,
    )
    return layer(
        "artboard", "frame", "Probe Frame", (0, 0, 124, 84),
        backgroundColor=color(1, 1, 1), hasBackgroundColor=True, hasClickThrough=True,
        horizontalRulerData=rulers(), verticalRulerData=rulers(),
        includeBackgroundColorInExport=True, isFlowHome=False, resizesContent=False,
        layers=[rectangle],
    )


def generate(output, mode, rgb, include_sample=False):
    surface_style, label_style = shared_styles(rgb)
    layers = [sample_frame(rgb, surface_style["do_objectID"])] if include_sample else []
    page_name = "Probe"
    page_id = stable_id("page", page_name)
    page = layer(
        "page", "page", page_name, (0, 0, 0, 0), hasClickThrough=True,
        horizontalRulerData=rulers(), verticalRulerData=rulers(), layers=layers,
    )
    document = object_record(
        "document", do_objectID=stable_id("document", mode),
        assets=object_record(
            "assetCollection", do_objectID=stable_id("container", "assets"),
            colorAssets=[], gradientAssets=[], images=[], colors=[], gradients=[],
            exportPresets=[],
        ),
        colorSpace=1, currentPageIndex=0, foreignLayerStyles=[], foreignSymbols=[],
        foreignTextStyles=[], foreignSwatches=[],
        layerStyles=object_record("sharedStyleContainer", objects=[surface_style]),
        layerTextStyles=object_record("sharedTextStyleContainer", objects=[label_style]),
        sharedSwatches=object_record("swatchContainer", objects=[swatch(rgb)]),
        perDocumentLibraries=[], pages=[object_record(
            "MSJSONFileReference", _ref_class="MSImmutablePage", _ref=f"pages/{page_id}"
        )],
    )
    # The synthetic creation metadata marks the portable legacy format. Sketch's
    # native migration adds the actual application version and build.
    created = {
        "commit": "Airframe format probe", "appVersion": "96", "build": 0,
        "app": "com.bohemiancoding.sketch3", "compatibilityVersion": 99,
        "version": 146, "variant": "NONAPPSTORE",
    }
    meta = {
        **created, "created": created, "pagesAndArtboards": {page_id: {
            "name": page_name,
            "artboards": {item["do_objectID"]: {"name": item["name"]} for item in layers},
        }}, "autosaved": 0, "saveHistory": [],
    }
    entries = {
        "document.json": document, "meta.json": meta,
        "user.json": {"document": {"pageListHeight": 100, "pageListCollapsed": 0}},
        f"pages/{page_id}.json": page,
    }
    with zipfile.ZipFile(output / f"{mode}.sketch", "w") as archive:
        for name, value in sorted(entries.items()):
            info = zipfile.ZipInfo(name, date_time=(1980, 1, 1, 0, 0, 0))
            info.compress_type = zipfile.ZIP_DEFLATED
            info.external_attr = 0o100644 << 16
            encoded = json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=False)
            archive.writestr(info, encoded + "\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("output", type=Path, help="temporary output directory")
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)
    generate(args.output, "library-light", (.17, .35, .83))
    generate(args.output, "library-dark", (.55, .70, 1))
    generate(args.output, "document", (.17, .35, .83), include_sample=True)


if __name__ == "__main__":
    main()

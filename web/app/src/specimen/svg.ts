// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Making the core's specimen SVG safe to put in the page, as Starboard
// sanitises its renders (port provenance: its flows/svg.ts). The sheet is
// drawn from the project's own names and values, which are untrusted, so
// DOMPurify keeps the drawing and drops script, foreignObject, styles,
// handlers and anything that loads a URL. The core's sheets use only
// presentation attributes, never a style attribute or element, so the
// page's style-src 'self' holds without moving styles to the CSSOM.

import DOMPurify from "dompurify";

const SVG_NS = "http://www.w3.org/2000/svg";

/** loadsUrl reports whether an attribute value could load something: any url() whose target is not #fragment, or a scheme. */
function loadsUrl(value: string): boolean {
  const v = value.toLowerCase().replace(/\s+/g, "");
  if (/image-set\(|@import|expression\(|javascript:|data:/.test(v)) return true;
  for (const m of v.matchAll(/url\(/g)) {
    const rest = v.slice((m.index ?? 0) + 4).replace(/^["']/, "");
    if (!rest.startsWith("#")) return true;
  }
  return false;
}

/**
 * sanitizeSheet parses a specimen sheet's SVG into doc, safe to attach, or
 * null when it is not an SVG. It is an image named label (the sheet's
 * title otherwise), so assistive technology reads one name for the drawing.
 */
export function sanitizeSheet(svg: string, doc: Document, label?: string): SVGSVGElement | null {
  const view = doc.defaultView;
  if (!view || svg.trim() === "") return null;
  const purify = DOMPurify(view);
  const fragment = purify.sanitize(svg, {
    USE_PROFILES: { svg: true },
    FORBID_TAGS: ["style", "script", "foreignObject", "foreignobject", "image", "a", "iframe", "use"],
    FORBID_ATTR: ["style"],
    RETURN_DOM_FRAGMENT: true,
  });
  const root = fragment.firstElementChild;
  if (!root || root.namespaceURI !== SVG_NS || root.localName !== "svg") return null;
  const element = doc.importNode(root, true) as SVGSVGElement;
  for (const el of [element, ...element.querySelectorAll("*")]) {
    for (const attr of [...el.attributes]) {
      const name = attr.name.toLowerCase();
      if (name.startsWith("on") || name === "href" || name === "xlink:href" || loadsUrl(attr.value)) el.removeAttributeNode(attr);
    }
  }
  element.setAttribute("role", "img");
  const title = element.querySelector("title")?.textContent ?? "";
  element.setAttribute("aria-label", label ?? title);
  return element;
}

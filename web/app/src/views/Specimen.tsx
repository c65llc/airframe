// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The specimen sheets (#/specimen): the core's SVG for the chosen sheet
// (colours, type or spacing) and, for a project that fans out, the chosen
// variant, as `airframe specimen` draws them. The SVG carries the
// project's names, so it is sanitised before it is attached.

import { useEffect, useRef, useState } from "preact/hooks";
import type { Sheet } from "@c65llc/airframe-core";

import { getCore } from "../core.ts";
import { sanitizeSheet } from "../specimen/svg.ts";
import { app } from "../store.ts";
import "./specimen.css";

const SHEETS: { id: Sheet; label: string }[] = [
  { id: "colors", label: "Colours" },
  { id: "type", label: "Type" },
  { id: "spacing", label: "Spacing" },
];

function message(err: unknown): string {
  return err instanceof Error ? err.message : String(err);
}

export function Specimen() {
  const files = app.files.value;
  const [sheet, setSheet] = useState<Sheet>("colors");
  const [variants, setVariants] = useState<string[] | null>(null);
  const [variant, setVariant] = useState("");
  const [svg, setSvg] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const box = useRef<HTMLDivElement>(null);

  // The sheet sets the core draws: one per fan-out value, or one unnamed.
  useEffect(() => {
    let live = true;
    getCore()
      .values(files)
      .then(
        (r) => {
          if (!live) return;
          setVariants(r.sheets);
          setVariant((v) => (r.sheets.includes(v) ? v : (r.sheets[0] ?? "")));
        },
        (err: unknown) => live && setError(message(err)),
      );
    return () => {
      live = false;
    };
  }, [files]);

  useEffect(() => {
    if (variants === null) return;
    let live = true;
    setSvg(null);
    getCore()
      .specimen(files, sheet, variant === "" ? undefined : variant)
      .then(
        (s) => {
          if (!live) return;
          setSvg(s);
          setError(null);
        },
        (err: unknown) => {
          if (!live) return;
          setSvg(null);
          setError(message(err));
        },
      );
    return () => {
      live = false;
    };
  }, [files, sheet, variant, variants]);

  const label = `${SHEETS.find((s) => s.id === sheet)?.label ?? sheet} sheet${variant ? `, ${variant}` : ""}`;
  useEffect(() => {
    const el = box.current;
    if (!el) return;
    const drawn = svg === null ? null : sanitizeSheet(svg, document, label);
    el.replaceChildren(...(drawn ? [drawn] : []));
  }, [svg, label]);

  const fans = variants !== null && !(variants.length === 1 && variants[0] === "");
  return (
    <main id="main" class="view specimen" aria-labelledby="specimen-title">
      <h1 id="specimen-title">Specimen</h1>
      <form class="specimen__pickers" aria-label="Sheet" onSubmit={(e) => e.preventDefault()}>
        <label class="field">
          <span>Sheet</span>
          <select value={sheet} onChange={(e) => setSheet(e.currentTarget.value as Sheet)}>
            {SHEETS.map((s) => (
              <option key={s.id} value={s.id}>
                {s.label}
              </option>
            ))}
          </select>
        </label>
        {fans ? (
          <label class="field">
            <span>Variant</span>
            <select value={variant} onChange={(e) => setVariant(e.currentTarget.value)}>
              {variants.map((v) => (
                <option key={v} value={v}>
                  {v}
                </option>
              ))}
            </select>
          </label>
        ) : null}
      </form>
      {error ? (
        <p class="alert" role="alert">
          {error}
        </p>
      ) : svg === null ? (
        <p class="view__note">Drawing…</p>
      ) : null}
      <div class="specimen__sheet" ref={box} />
    </main>
  );
}

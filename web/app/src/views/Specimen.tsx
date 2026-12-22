// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The specimen sheets (#/specimen): the core's SVG for the chosen sheet
// (colours, type or spacing) and, for a project that fans out, the chosen
// variant, as `airframe specimen` draws them. The SVG carries the
// project's names, so it is sanitised before it is attached.

import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import type { Sheet } from "@c65llc/airframe-core";

import { SectionNav } from "../components/SectionNav.tsx";
import { getCore } from "../core.ts";
import { matchesDesktopShortcut } from "../desktop-shortcut.ts";
import { exportSpecimen } from "../specimen/export.ts";
import type { SpecimenFormat } from "../specimen/export.ts";
import { paneOpen, sidebarOpen } from "../shell.ts";
import { sanitizeSheet } from "../specimen/svg.ts";
import { app, desktop } from "../store.ts";
import "./specimen.css";

const SHEETS: { id: Sheet; label: string }[] = [
  { id: "colors", label: "Colours" },
  { id: "type", label: "Type" },
  { id: "spacing", label: "Spacing" },
];

const BACKDROPS = [
  { id: "dark", label: "Dark" },
  { id: "mid", label: "Mid Gray" },
  { id: "light", label: "Light" },
] as const;

function message(err: unknown): string {
  return err instanceof Error ? err.message : String(err);
}

export function Specimen() {
  const files = app.files.value;
  const studio = desktop || app.host.value?.kind === "desktop";
  const [backdrop, setBackdrop] = useState<string>(BACKDROPS[0].id);
  const [zoom, setZoom] = useState("fit");
  const [exportError, setExportError] = useState("");
  useLayoutEffect(() => {
    if (!studio) return;
    const hadSidebar = sidebarOpen.peek();
    const hadPane = paneOpen.peek();
    sidebarOpen.value = false;
    paneOpen.value = false;
    return () => {
      if (!sidebarOpen.peek()) sidebarOpen.value = hadSidebar;
      if (!paneOpen.peek()) paneOpen.value = hadPane;
    };
  }, [studio]);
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

  async function download(format: SpecimenFormat) {
    const sheetElement = box.current?.querySelector("svg");
    if (!sheetElement) return;
    setExportError("");
    try {
      const blob = await exportSpecimen(sheetElement, format);
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = `airframe-${sheet}.${format}`;
      link.click();
      setTimeout(() => URL.revokeObjectURL(url), 60_000);
    } catch (error: unknown) {
      setExportError(`Could not export ${format.toUpperCase()}. ${message(error)}.`);
    }
  }

  const fans = variants !== null && !(variants.length === 1 && variants[0] === "");
  return (
    <main id="main" class={studio ? "view specimen specimen--studio" : "view specimen"} aria-labelledby="specimen-title">
      <h1 id="specimen-title">Specimen</h1>
      <SectionNav label="Sheets" items={SHEETS.map((s) => ({ key: s.id, label: s.label, current: s.id === sheet, onSelect: () => setSheet(s.id) }))} />
      <form class="specimen__pickers" aria-label="Sheet" aria-keyshortcuts={studio ? "B" : undefined} onSubmit={(e) => e.preventDefault()}
        onKeyDown={studio ? (event) => {
          if (!matchesDesktopShortcut(event, "b")) return;
          event.preventDefault();
          setBackdrop((current) => BACKDROPS[BACKDROPS.findIndex((option) => option.id === current) + 1]?.id ?? BACKDROPS[0].id);
        } : undefined}>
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
        {studio && <>
          <label class="field"><span>Zoom</span>
            <select value={zoom} onChange={(event) => setZoom(event.currentTarget.value)}>
              <option value="fit">Fit</option><option value="actual">100%</option>
            </select>
          </label>
          <label class="field"><span>Backdrop</span>
            <select value={backdrop} onChange={(event) => setBackdrop(event.currentTarget.value)}>
              {BACKDROPS.map(({ id, label }) => <option key={id} value={id}>{label}</option>)}
            </select>
          </label>
          <div class="specimen__exports" role="group" aria-label="Export specimen">
            {(["png", "svg", "pdf"] as const).map((format) => <button key={format} type="button" class="button"
              disabled={!svg} onClick={() => void download(format)}>Export {format.toUpperCase()}</button>)}
          </div>
        </>}
      </form>
      {error ? (
        <p class="alert" role="alert">
          {error}
        </p>
      ) : svg === null ? (
        <p class="view__note">Drawing…</p>
      ) : null}
      {exportError && <p class="alert" role="alert">{exportError}</p>}
      <div class="specimen__sheet" data-backdrop={studio ? backdrop : undefined} data-zoom={studio ? zoom : undefined} ref={box} />
    </main>
  );
}

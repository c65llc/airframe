// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A view-only host's changes not saved to disk, in the toolbar: a button
// with their count that opens a popover listing them, with Download changes.

import { useEffect, useRef, useState } from "preact/hooks";

import type { ReadonlyHost } from "../host/readonly.ts";
import { app, downloadChanges } from "../store.ts";

/**
 * restoreFocus puts focus back on the Not saved to disk button, or, once a
 * download has taken it away, on the current view in the toolbar's view
 * switcher.
 */
function restoreFocus(toggle: HTMLButtonElement | null): void {
  setTimeout(() => {
    if (toggle?.isConnected) {
      toggle.focus();
      return;
    }
    const nav = document.querySelector<HTMLElement>('nav[aria-label="Project"]');
    (nav?.querySelector<HTMLElement>('[aria-current="page"]') ?? nav?.querySelector<HTMLElement>("a"))?.focus();
  }, 0);
}

/**
 * Pending is a view-only host's changes not saved to disk: a button with
 * their count that opens a panel listing the files changed, and Download
 * changes. One changed file downloads by its base
 * name, so the panel shows the path to save it at. Once downloaded, the
 * button stays as "Downloaded — download again" until the next edit, so a
 * download the browser blocked or lost can be had again.
 */
export function Pending({ host }: { host: ReadonlyHost }) {
  const [open, setOpen] = useState(false);
  const toggle = useRef<HTMLButtonElement>(null);
  const box = useRef<HTMLDivElement>(null);
  const panelRef = useRef<HTMLElement>(null);
  // The host's pending changes are not a signal: read the state the toolbar
  // re-renders on (dirty moves with every edit and download; lint with every
  // save) so the panel follows them.
  void app.dirty.value;
  void app.lint.value;
  const again = host.isDownloaded();
  const changed = host.downloadSummary();
  const count = changed.length;

  // Opening moves focus into the panel; a click outside it closes it.
  useEffect(() => {
    if (!open) return;
    panelRef.current?.focus();
    const outside = (e: PointerEvent) => {
      if (!box.current?.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("pointerdown", outside);
    return () => document.removeEventListener("pointerdown", outside);
  }, [open]);

  if (count === 0) return null;
  const only = host.downloadPath();
  const close = () => {
    setOpen(false);
    restoreFocus(toggle.current);
  };
  return (
    <div class="pending" ref={box}>
      <button
        ref={toggle}
        type="button"
        class="tb-btn pending__toggle"
        aria-expanded={open}
        aria-controls={open ? "pending-panel" : undefined}
        onClick={() => setOpen(!open)}
      >
        {again ? "Downloaded — download again" : `Not saved to disk (${count})`}
      </button>
      {open ? (
        <section
          ref={panelRef}
          id="pending-panel"
          class="pending__panel"
          aria-labelledby="pending-title"
          tabIndex={-1}
          onKeyDown={(e) => {
            if (e.key === "Escape") close();
          }}
        >
          <h2 id="pending-title" class="pending__title">
            {again ? "Changes downloaded" : "Changes not saved to disk"}
          </h2>
          <p class="pending__lede">
            {again
              ? `If the download did not arrive, download it again; it stays here until your next edit.`
              : `This browser opened ${host.name} view only. Download your changes and copy them into the project.`}
          </p>
          {changed.length > 0 ? (
            <>
              <h3 class="pending__heading" id="pending-changed">
                Changed
              </h3>
              <ul class="pending__list" aria-labelledby="pending-changed">
                {changed.map((p) => (
                  <li key={p}>
                    <code>{p}</code>
                  </li>
                ))}
              </ul>
            </>
          ) : null}
          <div class="pending__actions">
            <button
              type="button"
              class="button button--small button--primary"
              onClick={() => {
                setOpen(false);
                downloadChanges();
                restoreFocus(toggle.current);
              }}
            >
              {again ? "Download again" : "Download changes"}
            </button>
            <p class="pending__where">
              {only !== null ? (
                <>
                  Save as <code>{only}</code> in your project
                </>
              ) : (
                <>
                  Downloads <code>{host.downloadName()}</code>: unzip it into the project folder
                </>
              )}
            </p>
          </div>
        </section>
      ) : null}
    </div>
  );
}

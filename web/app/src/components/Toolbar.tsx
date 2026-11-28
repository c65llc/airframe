// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A view's toolbar, ported from Starboard's: its tabs (Visual and Source,
// say) and the status line saying what the last change came to. Left and
// Right move between the tabs, as the APG tabs pattern has it.

import type { TargetedKeyboardEvent } from "preact";

export interface TabSpec {
  id: string;
  label: string;
}

interface Props {
  tabs: TabSpec[];
  current: string;
  panel: string;
  onTab(id: string): void;
  status: string | null;
}

export const tabId = (id: string) => `view-tab-${id}`;

export function Toolbar({ tabs, current, panel, onTab, status }: Props) {
  const onKeyDown = (e: TargetedKeyboardEvent<HTMLButtonElement>, at: number) => {
    const by = e.key === "ArrowRight" ? 1 : e.key === "ArrowLeft" ? -1 : 0;
    const to = e.key === "Home" ? 0 : e.key === "End" ? tabs.length - 1 : (at + by + tabs.length) % tabs.length;
    if (by === 0 && e.key !== "Home" && e.key !== "End") return;
    e.preventDefault();
    const next = tabs[to];
    if (!next) return;
    onTab(next.id);
    document.getElementById(tabId(next.id))?.focus();
  };
  return (
    <div class="toolbar">
      <div class="toolbar__tabs" role="tablist" aria-label="View">
        {tabs.map((t, at) => (
          <button
            key={t.id}
            id={tabId(t.id)}
            type="button"
            role="tab"
            class="tab"
            aria-selected={t.id === current ? "true" : "false"}
            aria-controls={panel}
            tabIndex={t.id === current ? 0 : -1}
            onClick={() => onTab(t.id)}
            onKeyDown={(e) => onKeyDown(e, at)}
          >
            {t.label}
          </button>
        ))}
      </div>
      <p class="toolbar__status" role="status">
        {status ?? ""}
      </p>
    </div>
  );
}

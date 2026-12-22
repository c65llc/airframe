// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// SectionNav keeps a detail or edit page's neighbours in the window's
// sidebar (a token's group, the components, the contrast rules, the mode
// axes), the current one marked, so opening one record does not empty the
// sidebar and moving to the next one is a click, not a trip back.

import { InSidebar } from "./Slots.tsx";

export interface SectionNavItem {
  key: string;
  label: string;
  /** A second line: a value, a status, a file. */
  sub?: string;
  current: boolean;
  /** Something typed for it is not saved yet. */
  unsaved?: boolean;
  /** Where the row goes; or onSelect, for a page that picks in place. */
  href?: string;
  onSelect?: () => void;
}

/** SectionNav is the sidebar list: a heading that leads back to the whole collection, then its rows. */
export function SectionNav({ label, back, items, empty }: { label: string; back?: { text: string; href: string } | undefined; items: readonly SectionNavItem[]; empty?: string }) {
  return (
    <InSidebar>
      <nav class="tokens-nav section-nav" aria-label={label}>
        {back ? <a class="src-row" href={back.href}>
          <span class="src-row__text">{back.text}</span>
        </a> : null}
        <p class="src-head">{label}</p>
        {items.length === 0 && empty ? <p class="view__note">{empty}</p> : null}
        {items.map((item) => {
          const text = (
            <span class="src-row__text">
              <span>{item.label}</span>
              {item.sub ? <span class="section-nav__sub">{item.sub}</span> : null}
              {item.unsaved ? <span class="section-nav__sub">Not saved</span> : null}
            </span>
          );
          const cls = item.sub || item.unsaved ? "src-row src-row--two" : "src-row";
          return item.href !== undefined ? (
            <a key={item.key} class={cls} href={item.href} aria-current={item.current ? "page" : undefined}>{text}</a>
          ) : (
            <button key={item.key} type="button" class={cls} aria-current={item.current ? "true" : undefined} onClick={item.onSelect}>{text}</button>
          );
        })}
      </nav>
    </InSidebar>
  );
}

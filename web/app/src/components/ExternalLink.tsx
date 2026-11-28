// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A link to a page on the web. In a browser it is a link. In the desktop
// app's window it would navigate the app itself away from its own page,
// which the window's navigation guard refuses (web/desktop main.rs), and
// the app opens no browser for it: so there it is the label and the URL as
// plain text, to copy.

import type { ComponentChildren } from "preact";

import { inDesktop } from "../host/desktop-messages.ts";

export function ExternalLink({ href, class: cls, newTab = false, children }: { href: string; class?: string; newTab?: boolean; children: ComponentChildren }) {
  if (inDesktop()) {
    return (
      <span class={cls ? `${cls} external-url` : "external-url"}>
        {children}: <code>{href}</code>
      </span>
    );
  }
  return newTab ? (
    <a class={cls} href={href} target="_blank" rel="noopener noreferrer">
      {children}
    </a>
  ) : (
    <a class={cls} href={href}>
      {children}
    </a>
  );
}

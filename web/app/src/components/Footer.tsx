// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The page's footer: where the docs and the source are, and the privacy line.

import { ExternalLink } from "./ExternalLink.tsx";

export function Footer() {
  return (
    <footer class="app-footer">
      <ExternalLink href="https://airframe.c65llc.com/guides/app/">Docs</ExternalLink>
      <ExternalLink href="https://github.com/c65llc/airframe">Source (AGPL-3.0)</ExternalLink>
      <span>No account, no server, no telemetry.</span>
    </footer>
  );
}

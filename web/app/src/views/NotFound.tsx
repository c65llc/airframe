// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// An address inside a project that no view answers (ported from
// Starboard's), and the placeholder for the views still to come.

import { hrefFor } from "../router.ts";
import type { Route } from "../router.ts";

export function NotFound() {
  return (
    <main id="main" class="view">
      <h1>Not found</h1>
      <p class="view__note">
        There is no page at this address. <a href={hrefFor({ name: "lint" })}>Go to the lint findings</a>.
      </p>
    </main>
  );
}

/** Each later view's title. */
const titles: Partial<Record<Route["name"], string>> = {
  tokens: "Tokens",
  tokenEdit: "Edit token",
  componentEdit: "Edit component",
  contrast: "Contrast",
  components: "Components",
  usages: "Usages",
  diff: "Diff",
  specimen: "Specimen",
};

/** ComingSoon stands in for a view that is not built yet. */
export function ComingSoon({ route }: { route: Route }) {
  return (
    <main id="main" class="view">
      <h1>{titles[route.name] ?? "Coming soon"}</h1>
      <p class="view__note">
        This view is coming soon. Until then, <a href={hrefFor({ name: "lint" })}>the lint findings</a> show what the
        core finds, and the CLI shows the rest.
      </p>
    </main>
  );
}

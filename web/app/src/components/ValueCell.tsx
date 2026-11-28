// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// One resolved value in the tier browser, as the core gives it: a colour
// as a swatch with its hex and OKLCH written beside it (never colour
// alone), anything else as its CSS value, and a missing value as why.

import type { DiffValue } from "@c65llc/airframe-core";

import { describeValue } from "../tokens/browse.ts";

export function ValueCell({ value }: { value: DiffValue | undefined }) {
  const shown = describeValue(value);
  switch (shown.kind) {
    case "color":
      return (
        <span class="value value--color">
          {/* The swatch is set through the CSSOM (Preact's style object), which style-src 'self' allows. */}
          <span class="swatch" aria-hidden="true" style={{ backgroundColor: shown.hex }} />
          <span class="value__text">
            <code class="value__hex">{shown.hex}</code>
            <code class="value__oklch">{shown.text}</code>
          </span>
        </span>
      );
    case "value":
      return <code class="value">{shown.text}</code>;
    case "error":
      return <span class="value value--error">No value: {shown.text}</span>;
  }
}

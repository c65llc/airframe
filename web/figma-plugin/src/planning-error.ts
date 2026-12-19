// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

/** A located planning refusal with an actionable recovery message. */
export class FigmaPlanningError extends Error {
  readonly code: "invalid-source" | "invalid-capacity" | "ambiguous-mode" | "stale-identity" | "name-conflict" | "default-mode" | "mode-limit" | "ambiguous-variable" | "variable-type";
  /** @param code Stable refusal category. @param message What failed and how to recover. */
  constructor(code: FigmaPlanningError["code"], message: string) {
    super(message);
    this.name = "FigmaPlanningError";
    this.code = code;
  }
}

export function fail(code: FigmaPlanningError["code"], problem: string, recovery = "Correct the named source, identities or capacity") : never {
  throw new FigmaPlanningError(code, `${problem}; ${recovery}, then preview again.`);
}

export function validateName(value: string, location: string): void {
  if (!value.trim()) fail("invalid-source", `${location} must not be empty`);
  // The plugin sandbox need not provide TextEncoder. Count Unicode scalars
  // without accepting lone surrogates that would change when serialized.
  let byteCount = 0;
  for (const character of value) {
    if (character.length === 2) byteCount += 4;
    else {
      const code = character.charCodeAt(0);
      if (code >= 0xd800 && code <= 0xdfff) fail("invalid-source", `${location} contains malformed Unicode`);
      byteCount += code < 0x80 ? 1 : code < 0x800 ? 2 : 3;
    }
    if (byteCount > 4096) fail("invalid-source", `${location} exceeds 4096 UTF-8 bytes`);
  }
}

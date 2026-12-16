# Fallback scan budget

- **Status:** Partial
- **Related:** #305

Two deterministic regressions first failed: recovery returned 4196 bytes despite a
4096-byte budget, and a Unicode fallback diagnostic retained 4138 bytes without a
scan-limit explanation. The quote and recovery helpers now receive the same bounded
source window as the outer loop. Clipping preserves UTF-8, reports the scan limit
and next step, and avoids comparing a truncated prefix with a complete token value.
Repeated unclosed references each retain an independently bounded fallback.

`go test ./internal/consumer -count=1` passed after the fix (0.726 s), including the
original `TestFallbackBound` assertion without changes. This proves the new bounded
behavior and existing semantics; it does not prove that budget escape caused the
earlier timing variance. The unchanged-source diagnostic profile passed separately
and attributed substantial work to regex matching and allocation/runtime overhead.
Full repository/wasm gates and exact-head CI remain required before merging.

Compatibility: malformed or oversized fallback diagnostics may now show a bounded
prefix with a corrective message. Closed fallbacks inside the budget retain their
complete source value. No native UI or Corten app behavior was verified here.

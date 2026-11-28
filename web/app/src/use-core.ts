// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// useCoreCall runs one core call for a view and keeps its latest answer:
// the value, or the core's error message, never an older call's answer
// after a newer one has started. While a new call runs, the last value
// stays, so a view (an edit form, say) is not torn down and rebuilt each
// time the project changes under it.

import { useEffect, useState } from "preact/hooks";

export interface CoreAnswer<T> {
  value: T | null;
  error: string | null;
}

export function useCoreCall<T>(call: () => Promise<T>, deps: unknown[]): CoreAnswer<T> {
  const [answer, setAnswer] = useState<CoreAnswer<T>>({ value: null, error: null });
  useEffect(() => {
    let live = true;
    setAnswer((a) => ({ value: a.value, error: null }));
    call().then(
      (value) => {
        if (live) setAnswer({ value, error: null });
      },
      (err: unknown) => {
        if (live) setAnswer({ value: null, error: err instanceof Error ? err.message : String(err) });
      },
    );
    return () => {
      live = false;
    };
    // The caller names what the call reads.
  }, deps);
  return answer;
}

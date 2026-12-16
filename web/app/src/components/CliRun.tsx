// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The output of an `airframe extends` run in the desktop app (cli-run.ts),
// in a modal dialog: while Rust asks and the command runs, it says so;
// then it shows how the run ended and what it printed. It closes when the
// project changes.

import { useEffect, useRef } from "preact/hooks";

import { cliRun, closeCliRun, outcome } from "../cli-run.ts";
import { app } from "../store.ts";

export function CliRun() {
  const dialog = useRef<HTMLDialogElement>(null);
  const shown = cliRun.value;

  useEffect(() => {
    const d = dialog.current;
    if (shown && d && !d.open) d.showModal();
    if (!shown && d?.open) d.close();
  }, [shown]);

  // A run belongs to the project it ran in: another project closes it.
  const openHost = app.host.value;
  useEffect(() => closeCliRun, [openHost]);

  const ran = shown?.ran ?? null;
  const output = ran ? [ran.stdout, ran.stderr].filter((t) => t !== "").join("\n") : "";
  return (
    <dialog ref={dialog} class="cli-run" aria-labelledby="cli-run-title" onClose={closeCliRun}>
      <h2 id="cli-run-title">{shown?.label ?? "Run"}</h2>
      {ran === null ? (
        <p role="status">Confirm in Airframe's dialog; the command runs in the open project and its output shows here.</p>
      ) : (
        <>
          <p role="status">{outcome(ran)}</p>
          {output === "" ? (
            <p class="cli-run__note">It printed nothing.</p>
          ) : (
            <pre class="cli-run__output" tabIndex={0} aria-label="Output">
              {output}
            </pre>
          )}
          {ran.truncated ? <p class="cli-run__note">The output was cut at 1 MB; run the command in a terminal for all of it.</p> : null}
        </>
      )}
      <div class="cli-run__actions">
        <button type="button" class="button button--primary" onClick={closeCliRun}>
          Close
        </button>
      </div>
    </dialog>
  );
}

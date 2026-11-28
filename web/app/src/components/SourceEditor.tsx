// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A source file in CodeMirror (src/source/codemirror.ts, loaded on first
// use), ported from Starboard's Source tab, for a token file (JSON) or a
// component file (YAML). It is read-only while the visual editors can edit
// the file; where they cannot (it does not parse), this is where it is
// mended: Save writes the text as typed, and lint follows from it. Typing
// not yet saved there is kept when the file
// is read again from disk (a reload), even if the file now parses: the
// editor says so, Save still writes it, and Discard my text takes the
// file's. The user's own save, coming back as the file's text, is not a
// change on disk, and what they typed after it stays.

import { useEffect, useRef, useState } from "preact/hooks";

import type { SourceView } from "../source/codemirror.ts";

interface Props {
  path: string;
  text: string;
  editable: boolean;
  onSave(text: string): void;
  /** A line (1-based) to scroll to and put the cursor on, such as a finding's. */
  line?: number | null | undefined;
}

export function SourceEditor({ path, text, editable, onSave, line = null }: Props) {
  const host = useRef<HTMLDivElement>(null);
  const view = useRef<SourceView | null>(null);
  const [failed, setFailed] = useState<string | null>(null);
  // The text last handed to the editor; the editor holding anything else
  // means unsaved typing.
  const given = useRef(text);
  // The file changed underneath unsaved typing, which was kept.
  const [stale, setStale] = useState(false);
  // The texts the user saved, not yet back as the file's: their own writes.
  const saved = useRef<string[]>([]);
  const name = path.split("/").pop() ?? path;
  // The props as they stand, for the editor that mounts after an await.
  const latest = useRef({ text, editable, line });
  latest.current = { text, editable, line };

  useEffect(() => {
    let live = true;
    import("../source/codemirror.ts")
      .then((cm) => {
        if (!live || !host.current) return;
        view.current = cm.mount(host.current, latest.current.text, latest.current.editable, `${name} source`, cm.languageOf(path));
        given.current = latest.current.text;
        if (latest.current.line !== null) view.current.reveal(latest.current.line);
      })
      .catch((err: unknown) => live && setFailed(err instanceof Error ? err.message : String(err)));
    return () => {
      live = false;
      view.current?.destroy();
      view.current = null;
    };
    // Mounted once, under the name it first had; later texts arrive through update below.
  }, []);

  /** take shows the file's text, dropping any typing. */
  const take = () => {
    view.current?.update(latest.current.text, latest.current.editable);
    given.current = latest.current.text;
    setStale(false);
  };

  useEffect(() => {
    const v = view.current;
    if (!v) return;
    const typed = v.text();
    const own = saved.current.indexOf(text);
    if (own >= 0) {
      // The user's save landed: the file holds what they saved. Typing
      // since then is still theirs, unsaved, not a clash.
      saved.current = saved.current.slice(own + 1);
      given.current = text;
      if (typed === text) take();
      else setStale(false);
      return;
    }
    if (typed !== given.current && typed !== text) {
      setStale(true); // unsaved typing: keep it, editable, and say the file moved under it
      return;
    }
    take();
  }, [text, editable]);

  const save = () => {
    const v = view.current;
    if (!v) return;
    const t = v.text();
    saved.current = [...saved.current, t];
    onSave(t);
  };

  useEffect(() => {
    if (line !== null) view.current?.reveal(line);
  }, [line]);

  return (
    <div class="source">
      <p class="source__path">
        <code>{path}</code> · {editable ? "editable: fix it here, then save" : "read-only here; change it with the form above"}
      </p>
      {failed ? <p class="alert">The source editor could not load: {failed}</p> : null}
      {stale ? (
        <p class="alert source__stale" role="status">
          {name} changed on disk while you were typing. Your text is kept: Save {name} writes it over the change.{" "}
          <button type="button" class="button button--small" onClick={take}>
            Discard my text
          </button>
        </p>
      ) : null}
      <div class="source__editor" ref={host} />
      {editable || stale ? (
        <div class="source__actions">
          <button type="button" class="button button--primary button--small" onClick={save}>
            Save {name}
          </button>
        </div>
      ) : null}
    </div>
  );
}

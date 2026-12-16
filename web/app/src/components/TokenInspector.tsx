// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The tier browser's inspector (its side-panel pattern after Starboard's
// Inspector): one token as the core's show reports it, each mode key with
// its alias chain (and, for a derived colour, its relative colour syntax)
// and resolved value, the names each emitter writes for
// it, and the ways on: its usages and its edit page (none for a base
// token, which is read-only). Every string here is the project's and is
// rendered as text.

import { useEffect, useRef, useState } from "preact/hooks";
import type {
  ContrastCell,
  Files,
  ShownToken,
  ValuesToken,
} from "@c65llc/airframe-core";

import { RenameToken } from "./RenameToken.tsx";
import { TokenHistory } from "./TokenHistory.tsx";
import { TokenColourDraft } from "../edit/TokenColourDraft.tsx";
import { getCore } from "../core.ts";
import { matchesDesktopShortcut } from "../desktop-shortcut.ts";
import { hrefFor, navigate, routeAvailable } from "../router.ts";
import { app } from "../store.ts";
import { renameTarget } from "../token-rename.ts";

interface Props {
  token: ValuesToken;
  close(): void;
  studio?: boolean;
  contrast?: ContrastCell | undefined;
  draft?(files: Files | null): void;
}

function variantLabel(key: string): string {
  return key === "" ? "base" : key;
}

export function TokenInspector({
  token,
  close,
  studio,
  contrast,
  draft,
}: Props) {
  const [shown, setShown] = useState<ShownToken | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [tab, setTab] = useState<"properties" | "history">("properties");
  const [copyNotice, setCopyNotice] = useState("");
  const heading = useRef<HTMLHeadingElement>(null);
  const files = app.files.value;
  const showUsages = app.host.value?.showUsages?.bind(app.host.value);
  // The VS Code panel's core has no rename; the extension's editor is where it renames.
  const canRename = app.host.value !== null && app.host.value.kind !== "vscode";

  // Focus moves within the page, never into it: the effect runs after the
  // inspector paints, and by then the person may be elsewhere. In the VS
  // Code panel, focus taken into the webview makes it the active editor,
  // so a page that loaded (or followed the editor back to this token)
  // while they typed would take the editor from under them.
  useEffect(() => {
    if (document.hasFocus()) heading.current?.focus();
  }, [token.name]);

  useEffect(() => {
    let live = true;
    setShown(null);
    setError(null);
    getCore()
      .show(files, token.name)
      .then(
        (s) => {
          if (live) setShown(s as ShownToken);
        },
        (err: unknown) => {
          if (live) setError(err instanceof Error ? err.message : String(err));
        },
      );
    return () => {
      live = false;
    };
  }, [files, token.name]);

  function copyName(name: string) {
    const clipboard = navigator.clipboard;
    if (!clipboard) {
      setCopyNotice(
        `Clipboard unavailable. Select and copy ${name} from the name column.`,
      );
      return;
    }
    void clipboard
      .writeText(name)
      .then(() => setCopyNotice(`Copied ${name}.`))
      .catch(() =>
        setCopyNotice(
          `Could not copy ${name}. Select it from the name column.`,
        ),
      );
  }

  const titleId = "inspector-title";
  return (
    <>
      <aside
        class={
          studio ? "token-inspector token-inspector--studio" : "token-inspector"
        }
        aria-labelledby={titleId}
        onKeyDown={(e) => {
          if (e.key === "Escape") close();
          if (!studio) return;
          if (routeAvailable("usages") && matchesDesktopShortcut(e, "u")) {
            e.preventDefault();
            navigate({ name: "usages", token: token.name });
          } else if (
            tab === "properties" &&
            matchesDesktopShortcut(e, "f", true)
          ) {
            const repair = e.currentTarget.querySelector<HTMLButtonElement>(
              'button[aria-keyshortcuts="Shift+F"]',
            );
            if (repair && !repair.disabled) {
              e.preventDefault();
              repair.click();
            }
          }
        }}
      >
        <div class="token-inspector__head">
          <h2
            id={titleId}
            class="token-inspector__title"
            tabIndex={-1}
            ref={heading}
          >
            <code>{token.name}</code>
          </h2>
          <button type="button" class="button button--small" onClick={close}>
            Close<span class="visually-hidden"> the inspector</span>
          </button>
        </div>
        {studio && (
          <nav class="token-inspector__tabs" aria-label="Token inspector views">
            <button
              type="button"
              class="button button--small"
              aria-pressed={tab === "properties"}
              onClick={() => setTab("properties")}
            >
              Properties
            </button>
            {routeAvailable("usages") && (
              <a
                class="button button--small"
                aria-keyshortcuts="U"
                href={hrefFor({ name: "usages", token: token.name })}
              >
                Usages
              </a>
            )}
            <button
              type="button"
              class="button button--small"
              aria-pressed={tab === "history"}
              onClick={() => setTab("history")}
            >
              History
            </button>
          </nav>
        )}
        {studio && tab === "history" && (
          <TokenHistory key={token.name} token={token.name} />
        )}
        <div
          class="token-inspector__properties"
          hidden={studio && tab === "history"}
        >
          {token.description ? (
            <p class="token-inspector__description">{token.description}</p>
          ) : null}
          <dl class="token-inspector__facts">
            <dt>Type</dt>
            <dd>{token.type || "—"}</dd>
            <dt>Tier</dt>
            <dd>{token.tier || "untiered"}</dd>
            {token.component ? (
              <>
                <dt>Component</dt>
                <dd>
                  {routeAvailable("components") ? (
                    <a
                      href={hrefFor({
                        name: "components",
                        component: token.component,
                      })}
                    >
                      {token.component}
                    </a>
                  ) : (
                    token.component
                  )}
                </dd>
              </>
            ) : null}
            {token.retired ? (
              <>
                <dt>Retired</dt>
                <dd>yes</dd>
              </>
            ) : null}
            {token.layer ? (
              <>
                <dt>Base</dt>
                <dd>{token.layer} (read-only)</dd>
              </>
            ) : null}
          </dl>
          {token.layer ? (
            <p class="token-inspector__note">
              This token is the base {token.layer}&rsquo;s, which this project
              extends. Change it in the base&rsquo;s repository, then move the
              pin with <code>airframe extends update</code>.
            </p>
          ) : null}
          <div class="token-inspector__actions">
            {token.layer ? null : (
              <a
                class="button button--small button--primary"
                href={hrefFor({ name: "tokenEdit", token: token.name })}
              >
                Edit<span class="visually-hidden"> {token.name}</span>
              </a>
            )}
            {token.layer || !canRename ? null : (
              <button
                type="button"
                class="button button--small"
                onClick={() => (renameTarget.value = token.name)}
              >
                Rename…<span class="visually-hidden"> {token.name}</span>
              </button>
            )}
            {!studio &&
              (routeAvailable("usages") ? (
                <a
                  class="button button--small"
                  href={hrefFor({ name: "usages", token: token.name })}
                >
                  Usages<span class="visually-hidden"> of {token.name}</span>
                </a>
              ) : showUsages ? (
                // Where the usages page is not, the host's editor shows them.
                <button
                  type="button"
                  class="button button--small"
                  onClick={() => showUsages(token.name)}
                >
                  Usages<span class="visually-hidden"> of {token.name}</span>
                </button>
              ) : null)}
          </div>

          {studio &&
            draft &&
            shown &&
            !token.layer &&
            token.type === "color" && (
              <TokenColourDraft
                key={token.name}
                token={token}
                shown={shown}
                contrast={contrast}
                onDraftFiles={draft}
              />
            )}
          <h3 class="token-inspector__subtitle">Mode keys</h3>
          {error ? (
            <p class="token-inspector__note" role="alert">
              {error}
            </p>
          ) : !shown ? (
            <p class="token-inspector__note">Reading…</p>
          ) : (
            <table class="token-inspector__table">
              <caption class="visually-hidden">
                The value of {token.name} under each mode key
              </caption>
              <thead>
                <tr>
                  <th scope="col">Key</th>
                  <th scope="col">Alias chain</th>
                  <th scope="col">Resolved</th>
                </tr>
              </thead>
              <tbody>
                {shown.values.map((v) => (
                  <tr key={v.key}>
                    <th scope="row">
                      <code>{v.key}</code>
                    </th>
                    <td>
                      <code>{v.chain.join(" → ")}</code>
                      {v.value.startsWith("oklch(from ") ? (
                        <>
                          <br />
                          <span class="token-inspector__note">derived: </span>
                          <code>{v.value}</code>
                        </>
                      ) : null}
                    </td>
                    <td>
                      {v.problem ? (
                        <span class="value--error">{v.problem}</span>
                      ) : (
                        <code>{v.resolved ?? v.value}</code>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}

          <h3 class="token-inspector__subtitle">Emitted names</h3>
          {token.names.length === 0 ? (
            <p class="token-inspector__note">
              No platform emits a name for it.
            </p>
          ) : (
            <table class="token-inspector__table">
              <caption class="visually-hidden">
                The names each platform's emitter writes for {token.name}
              </caption>
              <thead>
                <tr>
                  <th scope="col">Platform</th>
                  <th scope="col">Variant</th>
                  <th scope="col">Name</th>
                </tr>
              </thead>
              <tbody>
                {token.names.map((n) => (
                  <tr key={`${n.platform}:${n.format}:${n.key}:${n.name}`}>
                    <td>
                      {n.platform}{" "}
                      <span class="token-inspector__format">{n.format}</span>
                    </td>
                    <td>
                      <code>{variantLabel(n.key)}</code>
                    </td>
                    <td>
                      {studio ? (
                        <button
                          type="button"
                          class="link-button"
                          aria-label={`Copy ${n.name}`}
                          aria-keyshortcuts="Meta+C Control+C"
                          onClick={() => copyName(n.name)}
                          onKeyDown={(event) => {
                            if (
                              event.key.toLowerCase() !== "c" ||
                              event.metaKey === event.ctrlKey ||
                              event.altKey ||
                              event.shiftKey ||
                              event.defaultPrevented ||
                              event.repeat ||
                              event.isComposing ||
                              window.getSelection()?.isCollapsed === false
                            )
                              return;
                            event.preventDefault();
                            copyName(n.name);
                          }}
                        >
                          <code>{n.name}</code>
                        </button>
                      ) : (
                        <code>{n.name}</code>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
          {studio && copyNotice && <p role="status">{copyNotice}</p>}
        </div>
      </aside>
      {/* Outside the aside, whose Escape closes the inspector. */}
      {canRename ? <RenameToken /> : null}
    </>
  );
}

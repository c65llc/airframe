---
title: "Releasing Airframe"
---

# Releasing Airframe

A release is a `vX.Y.Z` tag on `main`. Pushing the tag runs
[`.github/workflows/release.yml`](https://github.com/c65llc/airframe/blob/main/.github/workflows/release.yml), which
verifies, builds, checksums and publishes everything; nobody uploads anything
by hand.

## The pieces

| Piece | What it does |
|-------|--------------|
| [`release-drafter.yml`](https://github.com/c65llc/airframe/blob/main/.github/workflows/release-drafter.yml) + [config](https://github.com/c65llc/airframe/blob/main/.github/release-drafter.yml) | On every push to `main`, keeps one **draft** release named after the next version (`vX.Y.Z`) with notes from the merged PRs, grouped by their Conventional Commit type. On PRs its `autolabel` job labels them from their Conventional Commit title (else their branch prefix, such as `feat/`), and its `release-label` job fails until the PR carries a label that picks the version bump: `enhancement` for minor; `bug`, `documentation`, `chore`, `ci`, `test`, `perf` or `dependencies` for patch; `breaking` (by hand) for major. |
| [`.goreleaser.yaml`](https://github.com/c65llc/airframe/blob/main/.goreleaser.yaml) | GoReleaser v2.20.3: builds `cmd/airframe` for darwin, linux and windows on amd64 and arm64 (`CGO_ENABLED=0`, version injected into `internal/version.Version`), archives them as `airframe_<version>_<os>_<arch>.tar.gz` (`.zip` on windows) and writes `checksums.txt` (SHA-256); it also attaches the VS Code extension, `airframe-vscode-<version>.vsix` and `airframe-vscode.sha256`, and the desktop app's unsigned bundles, `Airframe_<version>_aarch64.dmg`, `Airframe_<version>_x64-setup.exe`, `Airframe_<version>_amd64.AppImage` and `airframe-desktop.sha256` (`release.extra_files`, globs that fail the release when they match nothing). Its own changelog is off. |
| [`release.yml`](https://github.com/c65llc/airframe/blob/main/.github/workflows/release.yml) | On a `vX.Y.Z` tag push. Job `verify` (read-only token, no persisted credentials) checks the tag is on `main` and runs vet, gofmt and the tests. Job `vscode-package` (read-only token too) builds the VS Code extension with `make vscode-package VERSION=<version>`, checks it with `scripts/check-vsix.sh` and hands the `.vsix` and its SHA-256 on as an artifact, so the third-party JavaScript a build runs never runs beside the write token. Job `desktop-bundle` (read-only token, one runner each for macOS, Windows and Linux) builds the desktop app's bundle for that OS with `make desktop-bundle BUNDLES=dmg|nsis|appimage VERSION=<version>` (which first builds the `airframe` CLI the app carries at that version with `make desktop-cli`, and checks the page and the app it carries with `scripts/check-desktop-bundles.sh`), stages it under its release name (the macOS leg also tars the `.app` as `Airframe_<version>_aarch64.app.tar.gz`, the updater's macOS bundle), checks it and that it carries the CLI at that version (`scripts/check-desktop-cli.sh`) and hands it and its SHA-256 on as an artifact. Job `desktop-notarize` (read-only token, a macOS runner, after `desktop-bundle`; the only job that sees the macOS signing secrets, and it builds nothing) checks the macOS bundles against their leg's SHA-256, signs the `.app` and the `.dmg` with the Developer ID, notarises and staples both (`scripts/sign-macos-bundle.sh`), checks them again and uploads them with a new SHA-256 (Desktop updates, below). Job `desktop-sign` (read-only token, after `desktop-notarize`; the only job that sees the `TAURI_SIGNING_PRIVATE_KEY` and `TAURI_SIGNING_PRIVATE_KEY_PASSWORD` secrets, and it builds nothing) checks the bundles against their legs' SHA-256, installs only the Tauri CLI from the lockfile with install scripts off, signs the `.app.tar.gz`, the setup `.exe` and the AppImage with `tauri signer sign --app-version <version>`, checks each signature with minisign against `plugins.updater.pubkey` in `tauri.conf.json` and that it names the version, writes the update manifest `latest.json` (`scripts/desktop-latest-json.sh`) and uploads the `.sig` files and `latest.json` with their SHA-256. Job `release` (holds `contents: write`, runs no tests and no JavaScript) downloads those artifacts, checks the `.vsix` is the one named for the tag and that its SHA-256 matches, checks the bundles are exactly the expected four with the updater's three `.sig` files, each matching its job's SHA-256, writes `airframe-desktop.sha256`, and runs GoReleaser, which adopts the draft of the same name, keeps its notes, attaches the six archives, `checksums.txt`, the `.vsix`, the bundles and their SHA-256 files, and publishes it; then it moves the floating tags. Job `site` then calls `publish.yml`, which publishes the website. |
| [`site.yml`](https://github.com/c65llc/airframe/blob/main/.github/workflows/site.yml) | Builds the website (`website/`) and checks it against the binary and the repository: `ci.yml`'s `site` job, when a change touches what the site is built from. `make site` runs the same locally. |
| [`publish.yml`](https://github.com/c65llc/airframe/blob/main/.github/workflows/publish.yml) | Builds the website for a release and moves the `live` branch, which Cloudflare Workers Builds deploys to the `airframe` Worker. See [Publishing the website](#publishing-the-website). |
| [`action.yml`](https://github.com/c65llc/airframe/blob/main/action.yml) | The GitHub Action. It downloads a release's archive and `checksums.txt`, verifies the SHA-256 and only then runs the binary. |
| [`action-test.yml`](https://github.com/c65llc/airframe/blob/main/.github/workflows/action-test.yml) | On every PR, on Linux, macOS and Windows. See [What the action test covers](#what-the-action-test-covers). |
| [`action-release-test.yml`](https://github.com/c65llc/airframe/blob/main/.github/workflows/action-release-test.yml) | Runs the action (`uses: ./`) end to end against a real published release on Linux, macOS and Windows: download, checksum, `lint`, `build --check`, `fmt --check` and the `path` output. On PRs that touch the action, and by hand after every release. |

## Floating tags

`v<major>` and `v<major>.<minor>` follow the latest stable release: `v0` and
`v0.1` point at `v0.1.0` until `v0.1.1` moves both. Floating tags never move
backward: `v<major>` moves only when the new tag is the highest stable
`v<major>.*.*`, and `v<major>.<minor>` only when it is the highest stable
`v<major>.<minor>.*`, so a `v0.1.5` patch released after `v0.2.0` moves `v0.1`
but leaves `v0` on `v0.2.0`. Throughout 0.x the major tag is `v0`; at 1.0.0 it
becomes `v1`. Users write `uses: c65llc/airframe@v0` with `version: v0.29.0`.
A pre-release tag (`v0.2.0-rc.1`, anything with a `-`) is published as a
GitHub pre-release and moves no floating tag.

## Cutting a release

A maintainer with push access to `c65llc/airframe` does this; tags and
releases are cut only with the repository owner's explicit approval.

1. **Check the draft.** Open the repository's Releases page. The draft at the
   top is named after the version release-drafter resolved from the PR labels
   (`feature` bumps the minor, `breaking`/`major` the major, anything else the
   patch). To pick a different version, edit the draft's **name** (the tag
   field is irrelevant; GoReleaser matches the draft by name) to the exact
   `vX.Y.Z` you will tag, and edit the notes if needed. **Do not publish the
   draft**: publishing it in the UI would create the tag without the `main`
   check and before the assets exist.
2. **Check `main` is green.** `ci` passed on the commit you are releasing.
3. **Tag and push** from an up-to-date `main`:

   ```bash
   git switch main && git pull --ff-only
   git tag -a v0.1.0 -m "v0.1.0"
   git push origin v0.1.0
   ```

4. **Watch `Release`.** When it finishes, the release `v0.1.0` is published
   with the draft's notes, six archives, `checksums.txt`,
   `airframe-vscode-0.1.0.vsix` and `airframe-vscode.sha256`, the
   desktop bundles (`Airframe_0.1.0_aarch64.dmg`,
   `Airframe_0.1.0_x64-setup.exe`, `Airframe_0.1.0_amd64.AppImage`, and the
   updater's `Airframe_0.1.0_aarch64.app.tar.gz`), the updater's `.sig`
   files and `latest.json`, with `airframe-desktop.sha256`, and `v0` and `v0.1` point at the tagged commit:

   ```bash
   gh release view v0.1.0 --json assets --jq '.assets[].name'
   git fetch --tags --force && git rev-parse v0.1.0^{commit} v0^{commit} v0.1^{commit}
   ```

5. **Run `Action release test`** (Actions → Action release test → Run
   workflow, version `vX.Y.Z`): it must pass on all three operating systems.
   It is the only check that downloads the published assets through the
   action itself.

6. **Verify one archive by hand** against `checksums.txt`:

   ```bash
   gh release download v0.1.0 --pattern 'checksums.txt' --pattern 'airframe_0.1.0_linux_amd64.tar.gz'
   grep ' airframe_0.1.0_linux_amd64.tar.gz$' checksums.txt
   shasum -a 256 airframe_0.1.0_linux_amd64.tar.gz   # the same digest
   ```

If the draft's name did not match the tag, GoReleaser creates a new release
with an empty body and the draft is left behind: paste the draft's notes into
the published release and delete the draft.

## A failed release

- **Verification or GoReleaser failed before publishing:** fix on `main`,
  delete the tag (`git push --delete origin v0.1.0 && git tag -d v0.1.0`), and
  tag the fixed commit. Nothing was published.
- **Published, but broken:** never move or reuse a published version tag; the
  action's users pin exact versions and their checksums. Release the fix as
  the next patch version.

## What the action test covers

`action-test.yml` runs on every PR without needing a release: it runs the
action's own script text (extracted from `action.yml`, not a copy) for the
parts that need no release:

- the install step refuses an inexact version (`v0.1`, `0.1.0`, a
  pre-release, empty) and an unsupported OS or architecture, before any
  download;
- the OS/architecture mapping computes the published archive name
  (`airframe_0.1.0_linux_amd64.tar.gz`, `.zip` on windows), checked with a
  `curl` shim that records the URL;
- the run step, with a GoReleaser snapshot binary on `PATH`, lints
  `testdata/minimal` with `lint --format github` and exits 0, and refuses a
  multi-line `args`;
- `build --check` exits 0 on a clean copy of `testdata/minimal` and exits 1
  after a token in a temp copy is changed.

**The full download path** (fetch, checksum verification, extraction) is
covered by `action-release-test.yml`, which runs the action against a real
published release.

## The action downloads without a token

The composite Action's download is unauthenticated (`curl` against
`github.com/.../releases/download`), which works because `c65llc/airframe` and
its releases are public. If the repository were ever made private again, a
workflow in another repository using `uses: c65llc/airframe@v0` would get a 404
on the archive until the action passes a token.

## Publishing the website

<https://airframe.uijig.com/> is served by the Cloudflare **Worker**
`airframe` (static assets behind a small script), as Starboard's and
Gantry's sites are. The Worker is connected to this repository with
**Workers Builds**, whose production branch is **`live`**: on every new
`live` commit Cloudflare installs wrangler from `live`'s lockfile and runs
`npx --no wrangler deploy` there, and builds nothing. It cannot build the
site: the build needs the Go binary and the PWA. GitHub Actions builds it
and pushes it to `live`, and holds no Cloudflare token.

Edit the homepage copy in [its Sagegrouse content entry](https://github.com/c65llc/airframe/blob/main/website/content/site/landing/index.md).
Edit guides and rule pages in their existing source directories under `docs/`.
Blog posts live in `website/blog/<slug>/index.md` (title, description, date,
`authors: c65`); a push to `main` that touches one publishes `main` under the
newest stable release's version, so a post goes live when it merges. The
release history (`/releases/` and its feed) is read from the GitHub releases
API when the site is built (`website/scripts/releases.mjs`), so each
release's publish lists it.
During `pnpm dev` and `pnpm build`, the website syncs the repository docs and
Sagegrouse validates the homepage and the generated docs content before Astro runs.
The docs render with `@sagegrouse/docs` (Sagegrouse's port of Starlight), and
every page is also written as markdown for agents beside its HTML.

The website's [design tokens](https://github.com/c65llc/airframe/blob/main/website/airframe.yaml) extend the uijig sites'
shared design system (`site-design` in the ui-jig repository, pinned at one
commit) with Airframe's ember accent; the shared footer, related-tools block,
downloads and docs theme come from `@uijig/site-kit` in the same repository.
The [Gantry ruling](https://github.com/c65llc/airframe/blob/main/docs/design/rulings/site-entry.md) and [Starboard flow](https://github.com/c65llc/airframe/blob/main/docs/flows/flows/get-started.md)
record the homepage's entry points. Run `make design-check` with Gantry and
Starboard on your PATH. After editing a source, regenerate its outputs with
`bin/airframe --root website build`, `gantry generate`, or `starboard generate` from the repository root.

`live` holds **one orphan commit** whose tree is a complete Wrangler
project:

| Path in `live` | From |
|----------------|------|
| `wrangler.jsonc`, `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml` | [`website/deploy/`](https://github.com/c65llc/airframe/tree/main/website/deploy) at the published commit |
| `.nvmrc` | [`website/.nvmrc`](https://github.com/c65llc/airframe/blob/main/website/.nvmrc) (the Node version Cloudflare installs) |
| `public/` | the built site (`website/dist`), `_headers` and `404.html` included |
| `worker/` | the agent-markdown script (`website/dist-worker`) |
| `README.md` | says the branch is generated |

[`website/scripts/live-tree.sh`](https://github.com/c65llc/airframe/blob/main/website/scripts/live-tree.sh) assembles
it, and refuses a site without `index.html`, `404.html`, `_headers` (with its
CSP rendered), the PWA or the rule index, a missing Worker or deploy file,
a `package.json` with npm scripts, a Pages-only `_worker.js` or
`_routes.json`, and any `.git*` path, symlink or `website/` path.

The script answers a request whose `Accept` header prefers `text/markdown`
with the page's markdown copy (written by Sagegrouse's `agentMarkdown`) at
the page's own URL, with `Vary: Accept`; every other request gets the static
asset. It replaces Cloudflare's zone-level "Markdown for Agents". Every
response comes through the asset server, so `_headers` applies (to markdown
by its `.md` URL). Static folders with no markdown copy (`/_astro/`,
`/app/`, `/pagefind/` and so on) skip the script (`run_worker_first` in
[`wrangler.jsonc`](https://github.com/c65llc/airframe/blob/main/website/deploy/wrangler.jsonc)); the build fails if
one of them holds a copy.
[`website/scripts/agent-worker.mjs`](https://github.com/c65llc/airframe/blob/main/website/scripts/agent-worker.mjs)
(postbuild) writes it: `@uijig/site-kit`'s entry and the `@sagegrouse/astro`
worker modules it imports, copied as plain ES modules, because `live` has no
`node_modules` beyond wrangler. Check it after a deploy with
`curl -sI -H 'Accept: text/markdown' https://airframe.uijig.com/start/`.
Each commit records its version in an `Airframe-Version:` trailer. Nobody
pushes to `live` by hand: write access to `live` is deploy access to the
site.

**A green Publish site (or Release) run means `live` moved, not that the site
deployed.** The deploy's status is the **Workers Builds: airframe** check
on the `live` commit, and its log is in Cloudflare: Workers & Pages →
`airframe` → Deployments → View build history.

[`publish.yml`](https://github.com/c65llc/airframe/blob/main/.github/workflows/publish.yml) has four jobs:

1. `resolve` (read-only) decides whether to publish, which commit to build
   and which version the site shows. It skips, with a notice, a
   pre-release, a release that is not the newest stable one (a `v0.11.5`
   patch after `v0.12.0` does not take the site back), a dispatch from a
   branch other than `main`, and anything before the first stable release.
2. `build` is [`site.yml`](https://github.com/c65llc/airframe/blob/main/.github/workflows/site.yml), the same build
   and checks as CI (site-check, links, the CSP and live-tree tests,
   Playwright and axe). Only when every check passed does it assemble the
   live tree and upload it as an artifact.
3. `dry-run` (read-only) checks that tree as `publish` would and lists it,
   file by file, without pushing. It runs on a pull request that changes
   `publish.yml`, `site.yml`, `live-tree.sh`, `agent-worker.mjs` or
   `website/deploy/`, and on a dispatch with
   **dry_run** ticked.
4. `publish`, the only job with `contents: write`, checks out nothing and
   runs no project code. It checks the tree again, then replaces `live`
   with one orphan commit holding exactly that tree, pushed with the
   built-in `GITHUB_TOKEN` and `--force-with-lease` against the head it
   read. It pushes nothing if the tree is unchanged, refuses to publish a
   version that is no longer the newest stable tag or to replace a `live`
   that records a newer one, and runs one at a time (`publish-live`).

What moves `live`, and nothing else does:

| Event | Builds | Version the site shows |
|-------|--------|------------------------|
| A stable release (`release.yml`'s `site` job calls `publish.yml`; `release: published` covers a release published any other way) | the tagged commit | the release tag |
| **Publish site** dispatched from `main`, `tag` empty | `main` | the newest stable release tag |
| **Publish site** dispatched from `main`, `tag` set | that release's commit | that tag |

`release.yml` calls `publish.yml` directly because GoReleaser publishes the
release with the `GITHUB_TOKEN`, and an event the `GITHUB_TOKEN` raises
starts no workflow.

### Publishing by hand

Actions → **Publish site** → **Run workflow**, on `main`. Leave `tag` empty
to publish `main`, or give the newest stable tag to republish that release's
site, for example after a failed run. A tag from before the Worker layout (v0.25.1 and older)
cannot be republished this way: its tree is the old Pages one, and the
build refuses it; publish `main` instead. Tick **dry_run** to build and list the
tree without pushing it. Locally, `make site` builds and checks the site and
lists the tree `live` would hold.

To take the site back to an earlier build, roll back in Cloudflare (Workers &
Pages → `airframe` → Deployments → an earlier version → Rollback), then fix forward with a release. `live` keeps no history to revert
to, and a dispatch of an older tag is refused by design.

### Cloudflare setup (once, by a human)

The site moved from a Cloudflare Pages project to the `airframe` Worker,
the layout Starboard and Gantry use. In the dashboard:

1. **Workers & Pages → `airframe` → Settings → Builds**: the Worker is
   connected to **`c65llc/airframe`** with production branch **`live`**.
   **Build command** empty; **Deploy command** `npx --no wrangler deploy`
   (`--no`: fail rather than download a wrangler the lockfile did not
   install); **Root directory** `/`; **non-production branch builds** off;
   build variables at most `WRANGLER_SEND_METRICS` = `false` (no
   `NODE_VERSION`, `PNPM_VERSION` or `SKIP_DEPENDENCY_INSTALL`: `.nvmrc`
   and `packageManager` in `live` set them).
2. The Worker's name must equal `name` in `wrangler.jsonc` (`airframe`).
3. `wrangler.jsonc` attaches the site's custom domains (`airframe.uijig.com`
   and the legacy host that redirects to it) to the Worker. If the old Pages
   project `airframe` still holds either domain, remove it there first (Pages → `airframe` →
   Custom domains), or the deploy fails; then the Pages project can be
   deleted.

A `live` from before this change (the site at its root, no
`wrangler.jsonc`) cannot be deployed by Workers Builds: its build fails
without deploying anything. The first **Publish site** run after the change
merges pushes the new layout. Read that build's log and check that Node is
the version in `website/.nvmrc`, pnpm is the one `packageManager` names,
the install resolved nothing (frozen lockfile), the deploy ran the wrangler
the lockfile pins, and the site passes the checks below.

### After a release: check the site

```bash
site=https://airframe.uijig.com
for p in / /start/ /app/ /schema/v1/config.json /rules/ /rules/contrast-below/ /rules/emit-unsupported/ /blog/ /releases/ /releases/rss.xml; do
  printf '%s %s\n' "$(curl -s -o /dev/null -w '%{http_code}' "$site$p")" "$p"
done
curl -s -o /dev/null -w '%{http_code}\n' "$site/no-such-page/"   # 404
curl -sI "$site/" | grep -i '^content-security-policy'
curl -sI "$site/app/" | grep -i '^content-security-policy'
curl -sI "$site/app/core/airframe.wasm" | grep -i '^content-type'
```

- Every page answers `200`, a missing one `404`, the landing page shows
  the new version, and `/releases/` lists it first, linking to GitHub.
- `/` has a `Content-Security-Policy` with hashes in `script-src` and no
  `'unsafe-inline'` there; `/app/` has the site's policy and the `/app/*`
  one (joined into one header, or two), the latter with `worker-src 'self'`.
- `/app/core/airframe.wasm` is served as `application/wasm`.
- `/schema/v1/*.json` are byte for byte what `airframe schema <name>`
  prints.

## Local dry run

```bash
go run github.com/goreleaser/goreleaser/v2@v2.20.3 check
go run github.com/goreleaser/goreleaser/v2@v2.20.3 release --snapshot --clean   # writes dist/ (gitignored); publishes nothing
dist/airframe_*/airframe version
```


## VS Code Marketplace

A stable or preview release reserves its numeric `X.Y.Z` VSIX version. A
`vX.Y.Z-pre` tag produces the preview channel with that version and retains
its full tag in the asset filename. A subsequent stable release needs a
different numeric version.

Once Marketplace Trusted Publishing is configured and the repository variable
`VSCODE_MARKETPLACE_ENABLED` is `true`, a successful release queues the same
workflow on protected `main` to verify and publish the attached VSIX. The
`vscode-marketplace` environment permits only `main` and uses a short-lived
OIDC credential. To retry a published release, select the Release workflow,
run it from `main`, and enter the full existing release tag. The publishing
job verifies the release channel and exact checksum before using the VSIX
without rebuilding it.

## Desktop updates

The desktop app updates itself (`web/desktop/src-tauri/src/update.rs`, which
runs the updater shared from [tarmac](https://github.com/c65llc/tarmac)): at
launch and from **Check for Updates…** (the app menu on macOS, Help elsewhere) it reads
`https://github.com/c65llc/airframe/releases/latest/download/latest.json`,
which is the newest stable release's (a pre-release is never "latest"), and
asks before it downloads anything and again, once the download is verified,
before it closes to install it. It installs only a bundle whose signature
checks against `plugins.updater.pubkey` in `tauri.conf.json` and names the
version `latest.json` announces (`requireSignedVersion`). Development builds
(`0.0.0…`) and Linux builds other than the AppImage do not check;
`AIRFRAME_NO_UPDATE_CHECK=1` turns the launch check off.

- **The key.** The private key and its password are the repository secrets
  `TAURI_SIGNING_PRIVATE_KEY` and `TAURI_SIGNING_PRIVATE_KEY_PASSWORD`; the
  maintainer keeps the only other copy offline. A release without them
  fails in `desktop-sign`, before anything is published.
- **Never lose it.** Installed apps trust only the public key they were
  built with. A release signed with a new key is refused by every app
  installed before it, whose users then have to download the new release
  by hand. To rotate the key, ship one release that carries the new public
  key, signed with the old one, and switch the secrets after it.
- **macOS code signing.** `desktop-notarize` (after `desktop-bundle`,
  before `desktop-sign`) signs the `.app` and the `.dmg` with the Developer
  ID Application certificate, with the hardened runtime and a secure
  timestamp, notarises both with Apple and staples the tickets
  (`scripts/sign-macos-bundle.sh`); the updater's signature then covers the
  file exactly as published. It reads four organization secrets, which must
  list this repository under **Repository access**:
  `MACOS_DEVELOPER_ID_CERT_BASE64` (the certificate and key as a base64
  `.p12`), `MACOS_DEVELOPER_ID_CERT_PASSWORD`, `MACOS_NOTARY_APPLE_ID`
  and `MACOS_NOTARY_APP_PASSWORD` (an app-specific password for that Apple
  ID); the team ID comes from the certificate. A release without them, or whose notarisation Apple
  rejects (the job prints Apple's log), fails there, before anything is
  published. The Windows bundle is not code signed yet; when it is, that
  also happens before `desktop-sign`.
- **What works unsigned.** The updater downloads with its own HTTP client,
  so the file carries no Mark of the Web (Windows), and runs the setup or
  swaps the AppImage without a SmartScreen prompt. The first download from
  the website still gets that prompt on Windows until the setup is code
  signed.

## Future

- **Signing and provenance.** Releases are verified by SHA-256 only. Signing
  `checksums.txt` (cosign keyless) and publishing GitHub artifact attestations
  / SLSA provenance, with the action verifying them, is a follow-up.

## Tags are never reused

The `c65llc` organization enforces immutable releases on every repository. Once
a version is published, its tag can never be created again, not even after the
repository is deleted and recreated under the same name. A release that has to
be redone ships as the next patch version. That is why the first release of
this repository is `v0.1.2`: `v0.1.0` and `v0.1.1` were published before the
repository was rebuilt, and their tags are permanently reserved.

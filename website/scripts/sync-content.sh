#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-only
# Copyright 2026 C65 LLC
#
# sync-content.sh — copy what the site publishes from the repository into
# website/ before every build (prebuild) and dev server (predev). Nothing it
# writes is committed (.gitignore); the repository's own files are the only
# source:
#
#   docs/guides, docs/rules, the spec, docs/releasing.md, README.md, LICENSE
#                       -> src/content/docs/ (scripts/prepare-docs.mjs: titles,
#                          links, rule meta, the rule index, start and license
#                          pages; it needs bin/airframe, or AIRFRAME_BIN)
#   website/blog/<slug>/   -> src/content/docs/blog/<slug>/ (the blog, which
#                          starlight-blog publishes at /blog/ with its feed at
#                          /blog/rss.xml), each post given an editUrl naming
#                          its index.md
#   internal/schema/<name>.schema.json
#                       -> public/schema/v1/<name>.json, byte for byte
#   web/app/dist        -> public/app/, without dist/.vite (Vite's build
#                          metadata) or source maps, when the PWA has been built
#   site/assets/{favicon,airframe-*}.{svg,png}
#                       -> public/assets/, and the logo to src/assets/ for
#                          Starlight's header
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
WEBSITE_DIR="$(dirname "$SCRIPT_DIR")"
REPO_ROOT="$(dirname "$WEBSITE_DIR")"
PUBLIC_DIR="$WEBSITE_DIR/public"

echo "[sync-content] syncing docs, schemas, the PWA, the brand and the license"

# The one version the site shows (scripts/version.mjs): AIRFRAME_VERSION,
# else the newest release tag, else "dev". It writes src/generated/version.json
# for the landing page.
VERSION="$(node "$SCRIPT_DIR/version.mjs" --write)"
echo "[sync-content] version: $VERSION"

# The docs pages.
mkdir -p "$WEBSITE_DIR/src/content/docs"
node "$SCRIPT_DIR/prepare-docs.mjs" --version "$VERSION"

# The blog's posts, each "Edit page" opening its source.
for dir in "$WEBSITE_DIR"/blog/*/; do
	[ -f "$dir/index.md" ] || continue
	slug="$(basename "$dir")"
	dest="$WEBSITE_DIR/src/content/docs/blog/$slug"
	mkdir -p "$dest"
	cp -R "$dir". "$dest/"
	EDIT_URL="https://github.com/c65llc/airframe/edit/main/website/blog/$slug/index.md" \
		perl -0pi -e 's/\A---\n/---\neditUrl: $ENV{EDIT_URL}\n/ unless /\A---\n(?:(?!---\n).*\n)*?editUrl:/' "$dest/index.md"
done

# Brand assets: site/assets is their source (site/README.md lists them).
rm -rf "$PUBLIC_DIR/assets"
mkdir -p "$PUBLIC_DIR/assets" "$WEBSITE_DIR/src/assets"
for f in favicon.svg airframe-logo.svg airframe-logo-light.svg airframe-mark.svg airframe-ribs.svg airframe-icon.svg airframe-icon-180.png; do
	cp "$REPO_ROOT/site/assets/$f" "$PUBLIC_DIR/assets/$f"
done
cp "$REPO_ROOT/site/assets/favicon.svg" "$PUBLIC_DIR/favicon.svg"
# The 1200 x 630 social card, from the shared site kit (ui-jig site-design).
cp "$WEBSITE_DIR/node_modules/@uijig/site-kit/src/social/airframe.png" "$PUBLIC_DIR/social-card.png"
cp "$REPO_ROOT/site/assets/airframe-logo.svg" "$WEBSITE_DIR/src/assets/airframe-logo.svg"
cp "$REPO_ROOT/site/assets/airframe-logo-light.svg" "$WEBSITE_DIR/src/assets/airframe-logo-light.svg"

# JSON Schemas, byte for byte: every schema the binary embeds.
rm -rf "$PUBLIC_DIR/schema"
mkdir -p "$PUBLIC_DIR/schema/v1"
for f in "$REPO_ROOT"/internal/schema/*.schema.json; do
	name="$(basename "$f" .schema.json)"
	cp "$f" "$PUBLIC_DIR/schema/v1/$name.json"
done

# The PWA, served from /app/.
rm -rf "$PUBLIC_DIR/app"
if [ -d "$REPO_ROOT/web/app/dist" ]; then
	cp -R "$REPO_ROOT/web/app/dist" "$PUBLIC_DIR/app"
	rm -rf "$PUBLIC_DIR/app/.vite"
	# Source maps are for debugging a local build, not for publishing.
	find "$PUBLIC_DIR/app" -name '*.map' -delete
else
	echo "[sync-content] web/app/dist is missing: /app/ will not be published (make wasm, then cd web && pnpm build)" >&2
fi

echo "[sync-content] done"

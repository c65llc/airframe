#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-only
# Copyright 2026 C65 LLC
#
# Functional tests for scripts/live-tree.sh, against a synthetic website/
# fixture (bash only, no Astro build; website/deploy/ is the real one): the
# tree is the Wrangler project Workers Builds deploys (wrangler.jsonc,
# package.json, pnpm-lock.yaml, pnpm-workspace.yaml and .nvmrc at the root,
# the site in public/, the Worker in worker/) plus a generated README.md,
# and nothing else; a site or Worker that could not be deployed as it is
# fails.
# Usage: bash website/scripts/test-live-tree.sh
set -eu

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
LIVE="$SCRIPT_DIR/live-tree.sh"
DEPLOY="$SCRIPT_DIR/../deploy"

PASS=0
FAIL=0
pass() { PASS=$((PASS + 1)); echo "  PASS: $1"; }
fail() { FAIL=$((FAIL + 1)); echo "  FAIL: $1"; }

TMP="$(mktemp -d "${TMPDIR:-/tmp}/live-tree-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

# A minimal website/ after `pnpm build`.
site() {
	local w="$1" d="$1/dist"
	mkdir -p "$d/app/core" "$d/rules/alias-cycle" "$d/schema/v1" "$d/_astro" "$w/dist-worker/sagegrouse" "$w/deploy"
	echo '<!doctype html><title>Airframe</title>' > "$d/index.html"
	echo '# Airframe' > "$d/index.md"
	echo '<!doctype html><title>Not found</title>' > "$d/404.html"
	printf '# a comment naming __CSP_SCRIPT_HASHES__\n/*\n  Content-Security-Policy: default-src '"'self'"'\n' > "$d/_headers"
	echo '<!doctype html>' > "$d/app/index.html"
	echo 'self.x = 1;' > "$d/app/sw.js"
	printf '\0asm' > "$d/app/core/airframe.wasm"
	echo '<!doctype html>' > "$d/rules/index.html"
	echo '<!doctype html>' > "$d/rules/alias-cycle/index.html"
	echo '{}' > "$d/schema/v1/config.json"
	echo 'body{}' > "$d/_astro/a.css"
	echo 'export default {};' > "$w/dist-worker/index.js"
	echo 'export {};' > "$w/dist-worker/sagegrouse/worker.js"
	for f in wrangler.jsonc package.json pnpm-lock.yaml pnpm-workspace.yaml; do cp "$DEPLOY/$f" "$w/deploy/$f"; done
	echo '24.22.3' > "$w/.nvmrc"
}

# expect_fail <description> <website> <needle in the error>
expect_fail() {
	if bash "$LIVE" "$2" "$TMP/out-$PASS-$FAIL" > "$TMP/log" 2>&1; then
		fail "$1 (exit 0)"
	elif grep -qF -- "$3" "$TMP/log"; then
		pass "$1"
	else
		fail "$1 (unexpected message: $(cat "$TMP/log"))"
	fi
}

echo "live-tree: a built website becomes a Wrangler project"
site "$TMP/web"
if LIVE_VERSION=v0.12.0 LIVE_SOURCE=0123456789ab bash "$LIVE" "$TMP/web" "$TMP/live" > "$TMP/log" 2>&1; then pass "exit 0"; else fail "exit $?: $(cat "$TMP/log")"; fi
for f in wrangler.jsonc package.json pnpm-lock.yaml pnpm-workspace.yaml .nvmrc README.md worker/index.js worker/sagegrouse/worker.js public/index.html public/index.md public/404.html public/_headers public/app/core/airframe.wasm public/rules/alias-cycle/index.html public/_astro/a.css; do
	if [ -f "$TMP/live/$f" ]; then pass "$f"; else fail "$f is missing"; fi
done
want="$( (cd "$TMP/web/dist" && find . -type f | sed 's#^\./#./public/#'; cd "$TMP/web/dist-worker" && find . -type f | sed 's#^\./#./worker/#'; printf '%s\n' ./wrangler.jsonc ./package.json ./pnpm-lock.yaml ./pnpm-workspace.yaml ./.nvmrc ./README.md) | LC_ALL=C sort)"
got="$(cd "$TMP/live" && find . -type f | LC_ALL=C sort)"
if [ "$want" = "$got" ]; then pass "exactly the site, the Worker, the deploy files and README.md"; else fail "the tree differs: $got"; fi
if [ ! -e "$TMP/live/website" ] && [ ! -e "$TMP/live/dist" ] && [ ! -e "$TMP/live/index.html" ]; then pass "no website/ or dist/ path, no site file at the root"; else fail "a source path leaked into the tree"; fi
if grep -qF 'This branch is generated.' "$TMP/live/README.md" && grep -qF 'Version: v0.12.0' "$TMP/live/README.md" && grep -qF 'Built from: 0123456789ab' "$TMP/live/README.md"; then
	pass "README.md says it is generated, and from what"
else
	fail "README.md: $(cat "$TMP/live/README.md")"
fi
if cmp -s "$TMP/web/dist/_headers" "$TMP/live/public/_headers" && cmp -s "$DEPLOY/wrangler.jsonc" "$TMP/live/wrangler.jsonc"; then pass "_headers and wrangler.jsonc are copied unchanged"; else fail "_headers or wrangler.jsonc changed"; fi

echo "live-tree: --dry-run lists the tree and leaves nothing behind"
if bash "$LIVE" --dry-run "$TMP/web" > "$TMP/log" 2>&1 && grep -qx 'public' "$TMP/log" && grep -qx 'worker' "$TMP/log" && grep -qx 'wrangler.jsonc' "$TMP/log" && grep -qx 'README.md' "$TMP/log"; then
	pass "the listing names public, worker, wrangler.jsonc and README.md at the top level"
else
	fail "dry run: $(cat "$TMP/log")"
fi

echo "live-tree: a tree Workers Builds could not deploy as it is fails"
bash "$LIVE" "$TMP/web" "$TMP/live" > "$TMP/log" 2>&1 && fail "a non-empty output directory (exit 0)" || { grep -qF 'is not empty' "$TMP/log" && pass "a non-empty output directory is refused" || fail "non-empty: $(cat "$TMP/log")"; }

for missing in 404.html _headers index.html app/core/airframe.wasm; do
	w="$TMP/no-$PASS"
	site "$w"
	rm "$w/dist/$missing"
	expect_fail "a site without $missing" "$w" "the site has no $missing"
done

for pages in _worker.js _routes.json; do
	w="$TMP/pages-$PASS"
	site "$w"
	if [ "$pages" = _worker.js ]; then mkdir -p "$w/dist/_worker.js"; else echo '{}' > "$w/dist/_routes.json"; fi
	expect_fail "a site holding the Pages-only $pages" "$w" "only a Pages project reads"
done

w="$TMP/noworker"; site "$w"; rm -r "$w/dist-worker"
expect_fail "no built Worker" "$w" "dist-worker is not a directory"
w="$TMP/noentry"; site "$w"; rm "$w/dist-worker/index.js"
expect_fail "a Worker without index.js" "$w" "the Worker has no index.js"
w="$TMP/workerjunk"; site "$w"; echo x > "$w/dist-worker/notes.txt"
expect_fail "a Worker file that is not .js" "$w" "not .js"

for missing in wrangler.jsonc package.json pnpm-lock.yaml pnpm-workspace.yaml; do
	w="$TMP/nodeploy-$PASS"; site "$w"; rm "$w/deploy/$missing"
	expect_fail "website/deploy without $missing" "$w" "website/deploy has no $missing"
done
w="$TMP/nonvmrc"; site "$w"; rm "$w/.nvmrc"
expect_fail "no .nvmrc" "$w" "no .nvmrc"
w="$TMP/scripts"; site "$w"
sed 's/"private": true,/"scripts": { "postinstall": "echo hi" }, "private": true,/' "$DEPLOY/package.json" > "$w/deploy/package.json"
expect_fail "a deploy package.json with scripts" "$w" "declares scripts"
w="$TMP/dir"; site "$w"
sed 's#"directory": "./public"#"directory": "./dist"#' "$DEPLOY/wrangler.jsonc" > "$w/deploy/wrangler.jsonc"
expect_fail "wrangler.jsonc serving another directory" "$w" "does not serve ./public"

w="$TMP/placeholder"; site "$w"
printf '/*\n  Content-Security-Policy: script-src __CSP_SCRIPT_HASHES__\n' > "$w/dist/_headers"
expect_fail "an unrendered CSP placeholder" "$w" "__CSP_ placeholder"

w="$TMP/git"; site "$w"; mkdir -p "$w/dist/rules/.GIT"
expect_fail "a .git* path, in any case" "$w" ".git* path"
w="$TMP/gitworker"; site "$w"; echo x > "$w/dist-worker/.gitattributes.js"
expect_fail "a .git* path in the Worker" "$w" ".git* path"

w="$TMP/link"; site "$w"; ln -s /etc/passwd "$w/dist/passwd"
expect_fail "a symlink" "$w" "symlink"

w="$TMP/source"; site "$w"; mkdir -p "$w/dist/website"
expect_fail "a website/ path" "$w" "website/ path"

echo
echo "test-live-tree: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]

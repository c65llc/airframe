#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-only
# Copyright 2026 C65 LLC
#
# Functional tests for scripts/live-tree.sh, against a synthetic dist/
# fixture (bash only, no Astro build): the tree holds the built site at its
# root with _headers and 404.html and a generated README.md, and nothing
# else; a site that Pages could not serve as it is fails.
# Usage: bash website/scripts/test-live-tree.sh
set -eu

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
LIVE="$SCRIPT_DIR/live-tree.sh"

PASS=0
FAIL=0
pass() { PASS=$((PASS + 1)); echo "  PASS: $1"; }
fail() { FAIL=$((FAIL + 1)); echo "  FAIL: $1"; }

TMP="$(mktemp -d "${TMPDIR:-/tmp}/live-tree-test.XXXXXX")"
trap 'rm -rf "$TMP"' EXIT

# A minimal built site, as `pnpm build` leaves it.
site() {
	local d="$1"
	mkdir -p "$d/app/core" "$d/rules/alias-cycle" "$d/schema/v1" "$d/_astro"
	echo '<!doctype html><title>Airframe</title>' > "$d/index.html"
	echo '<!doctype html><title>Not found</title>' > "$d/404.html"
	mkdir -p "$d/_worker.js/sagegrouse"
	echo 'export default {};' > "$d/_worker.js/index.js"
	echo 'export {};' > "$d/_worker.js/sagegrouse/worker.js"
	echo '{"version":1,"include":["/*"],"exclude":[]}' > "$d/_routes.json"
	printf '# a comment naming __CSP_SCRIPT_HASHES__\n/*\n  Content-Security-Policy: default-src '"'self'"'\n' > "$d/_headers"
	echo '<!doctype html>' > "$d/app/index.html"
	echo 'self.x = 1;' > "$d/app/sw.js"
	printf '\0asm' > "$d/app/core/airframe.wasm"
	echo '<!doctype html>' > "$d/rules/index.html"
	echo '<!doctype html>' > "$d/rules/alias-cycle/index.html"
	echo '{}' > "$d/schema/v1/config.json"
	echo 'body{}' > "$d/_astro/a.css"
}

# expect_fail <description> <dist> <needle in the error>
expect_fail() {
	if bash "$LIVE" "$2" "$TMP/out-$PASS-$FAIL" > "$TMP/log" 2>&1; then
		fail "$1 (exit 0)"
	elif grep -qF -- "$3" "$TMP/log"; then
		pass "$1"
	else
		fail "$1 (unexpected message: $(cat "$TMP/log"))"
	fi
}

echo "live-tree: a built site becomes the tree at the root"
site "$TMP/dist"
if LIVE_VERSION=v0.12.0 LIVE_SOURCE=0123456789ab bash "$LIVE" "$TMP/dist" "$TMP/live" > "$TMP/log" 2>&1; then pass "exit 0"; else fail "exit $?: $(cat "$TMP/log")"; fi
for f in index.html 404.html _headers README.md app/index.html app/core/airframe.wasm rules/alias-cycle/index.html schema/v1/config.json _astro/a.css; do
	if [ -f "$TMP/live/$f" ]; then pass "$f at its path from the root"; else fail "$f is missing"; fi
done
want="$(cd "$TMP/dist" && find . -type f | LC_ALL=C sort; echo ./README.md)"
got="$(cd "$TMP/live" && find . -type f | LC_ALL=C sort)"
if [ "$(echo "$want" | LC_ALL=C sort)" = "$got" ]; then pass "exactly the site plus README.md"; else fail "the tree differs: $got"; fi
if [ ! -e "$TMP/live/website" ] && [ ! -e "$TMP/live/dist" ] && [ ! -e "$TMP/live/public" ]; then pass "no website/, dist/ or public/ path"; else fail "a source path leaked into the tree"; fi
if grep -qF 'This branch is generated.' "$TMP/live/README.md" && grep -qF 'Version: v0.12.0' "$TMP/live/README.md" && grep -qF 'Built from: 0123456789ab' "$TMP/live/README.md"; then
	pass "README.md says it is generated, and from what"
else
	fail "README.md: $(cat "$TMP/live/README.md")"
fi
if cmp -s "$TMP/dist/_headers" "$TMP/live/_headers"; then pass "_headers is copied unchanged"; else fail "_headers changed"; fi

echo "live-tree: --dry-run lists the tree and leaves nothing behind"
if bash "$LIVE" --dry-run "$TMP/dist" > "$TMP/log" 2>&1 && grep -qx '404.html' "$TMP/log" && grep -qx '_headers' "$TMP/log" && grep -qx 'README.md' "$TMP/log"; then
	pass "the listing names 404.html, _headers and README.md at the top level"
else
	fail "dry run: $(cat "$TMP/log")"
fi

echo "live-tree: a site Pages could not serve as it is fails"
bash "$LIVE" "$TMP/dist" "$TMP/live" > "$TMP/log" 2>&1 && fail "a non-empty output directory (exit 0)" || { grep -qF 'is not empty' "$TMP/log" && pass "a non-empty output directory is refused" || fail "non-empty: $(cat "$TMP/log")"; }

for missing in 404.html _headers index.html app/core/airframe.wasm; do
	site "$TMP/no-$PASS"
	d="$TMP/no-$PASS"
	rm "$d/$missing"
	expect_fail "a site without $missing" "$d" "the site has no $missing"
done

site "$TMP/placeholder"
printf '/*\n  Content-Security-Policy: script-src __CSP_SCRIPT_HASHES__\n' > "$TMP/placeholder/_headers"
expect_fail "an unrendered CSP placeholder" "$TMP/placeholder" "__CSP_ placeholder"

site "$TMP/git"
mkdir -p "$TMP/git/rules/.GIT"
expect_fail "a .git* path, in any case" "$TMP/git" ".git* path"

site "$TMP/link"
ln -s /etc/passwd "$TMP/link/passwd"
expect_fail "a symlink" "$TMP/link" "symlink"

site "$TMP/readme"
echo hi > "$TMP/readme/README.md"
expect_fail "a site with its own README.md" "$TMP/readme" "its own README.md"

site "$TMP/source"
mkdir -p "$TMP/source/website"
expect_fail "a website/ path" "$TMP/source" "website/ path"

echo
echo "test-live-tree: $PASS passed, $FAIL failed"
[ "$FAIL" -eq 0 ]

#!/usr/bin/env node
// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
//
// site-check.mjs — fail when the built site (website/dist) has drifted from
// the binary and the repository it documents:
//
//   1. /schema/v1/<name>.json is byte for byte every schema the binary
//      embeds (internal/schema/<name>.schema.json, and what
//      `airframe schema <name>` prints), and no other file is there; a
//      schema with an $id must name its own URL (none has one today, and
//      the check says so);
//   2. every rule `airframe rules --json` lists has its docs URL
//      (diag.DocsURL) at https://airframe.uijig.com/rules/<id>/, and a page
//      there titled <id> showing its default severity; the /rules/<id>/
//      pages are exactly docs/rules/*.md, so the import findings and the
//      retired IDs keep theirs; a retired page is marked retired and is no
//      longer listed; /rules/ links every page;
//   3. the PWA is at /app/ (index.html, its service worker and the core),
//      without Vite's build metadata (web/app/dist/.vite) or a source map;
//   4. the release the site shows (the landing page's label and install
//      command, the app's About box and the start page's pinned Action
//      version) is the one scripts/version.mjs gives;
//   5. _headers is rendered (no placeholder left), /app/* allows what the
//      PWA needs ('wasm-unsafe-eval', worker-src 'self'), *.wasm is served
//      as application/wasm, and 404.html is there for Pages to serve;
//   6. no page names Starboard unless the repository page it is built from
//      does (the spec names its sibling products), apart from the link to
//      starboard.uijig.com that the footers carry (src/components/Siblings.astro
//      and the landing page's footer navigation), and the release history
//      (/releases/), whose notes are the GitHub releases' own text.
//
// /llms.txt, last, is held to the binary by @uijig/site-kit/checks/llms.mjs: its
// install command, every command and flag, every MCP tool and its links.
//
// Usage, from the repository root after `make build` and the site build:
//   node website/scripts/site-check.mjs [--dist <dir>] [--bin <airframe>]

import { execFileSync } from 'node:child_process';
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs';
import { dirname, join, relative, resolve, sep } from 'node:path';
import { fileURLToPath } from 'node:url';

import { splitFrontMatter } from './prepare-docs.mjs';
import { checkLlms } from '@uijig/site-kit/checks/llms.mjs';
import { siteVersion } from './version.mjs';

const SITE = 'https://airframe.uijig.com';
const websiteDir = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const repoRoot = resolve(websiteDir, '..');

function parseArgs(argv) {
  let dist = join(websiteDir, 'dist');
  let bin = process.env.AIRFRAME_BIN ?? join(repoRoot, 'bin', 'airframe');
  for (let i = 0; i < argv.length; i += 1) {
    if (argv[i] === '--dist' && argv[i + 1]) dist = resolve(argv[++i]);
    else if (argv[i] === '--bin' && argv[i + 1]) bin = resolve(argv[++i]);
    else throw new Error(`unknown argument: ${argv[i]}`);
  }
  return { dist, bin };
}

const failures = [];
const notes = [];
const fail = (msg) => failures.push(msg);
const isDir = (p) => existsSync(p) && statSync(p).isDirectory();
const isFile = (p) => existsSync(p) && statSync(p).isFile();

function walkFiles(dir, out = []) {
  for (const e of readdirSync(dir, { withFileTypes: true })) {
    const full = join(dir, e.name);
    if (e.isDirectory()) walkFiles(full, out);
    else out.push(full);
  }
  return out;
}

const decodeText = (html) => html.replace(/<[^>]*>/g, '').replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&quot;/g, '"').replace(/&#39;/g, "'").replace(/&amp;/g, '&');

function checkSchemas(dist, bin) {
  const names = readdirSync(join(repoRoot, 'internal', 'schema'))
    .filter((f) => f.endsWith('.schema.json'))
    .map((f) => f.slice(0, -'.schema.json'.length))
    .sort();
  if (names.length === 0) fail('internal/schema holds no *.schema.json');
  const servedDir = join(dist, 'schema', 'v1');
  const served = isDir(servedDir) ? readdirSync(servedDir).sort() : [];
  for (const f of served) if (!names.includes(f.replace(/\.json$/, ''))) fail(`schema/v1/${f} is not a schema the binary embeds`);
  const withoutId = [];
  for (const name of names) {
    const file = join(servedDir, `${name}.json`);
    if (!isFile(file)) {
      fail(`missing /schema/v1/${name}.json`);
      continue;
    }
    const got = readFileSync(file);
    if (!readFileSync(join(repoRoot, 'internal', 'schema', `${name}.schema.json`)).equals(got)) fail(`schema/v1/${name}.json differs from internal/schema/${name}.schema.json`);
    if (!execFileSync(bin, ['schema', name]).equals(got)) fail(`schema/v1/${name}.json differs from \`airframe schema ${name}\``);
    const id = JSON.parse(got.toString('utf8')).$id;
    if (id === undefined) withoutId.push(name);
    else if (id !== `${SITE}/schema/v1/${name}.json`) fail(`schema/v1/${name}.json has $id ${id}, not its own URL ${SITE}/schema/v1/${name}.json`);
  }
  if (withoutId.length > 0) notes.push(`no $id in ${withoutId.length} of ${names.length} schemas (${withoutId.join(', ')}): nothing points elsewhere`);
}

/** The <h1> text and the rule-meta attributes of a built rule page. */
function rulePage(file) {
  const html = readFileSync(file, 'utf8');
  const h1 = /<h1[^>]*>([\s\S]*?)<\/h1>/.exec(html);
  const meta = /<p class="rule-meta"([^>]*)>/.exec(html);
  const attr = (name) => (meta ? new RegExp(`${name}="([^"]*)"`).exec(meta[1])?.[1] : undefined);
  return { html, title: h1 ? decodeText(h1[1]).trim() : undefined, severity: attr('data-rule-severity'), since: attr('data-rule-since'), retired: attr('data-rule-retired') };
}

function checkRules(dist, bin) {
  const out = JSON.parse(execFileSync(bin, ['rules', '--json'], { encoding: 'utf8' }));
  if (out.rules.length === 0) fail('`airframe rules --json` listed no rules');
  const listed = new Map(out.rules.map((r) => [r.id, r]));
  const sources = new Map(
    readdirSync(join(repoRoot, 'docs', 'rules'))
      .filter((f) => f.endsWith('.md'))
      .map((f) => [f.slice(0, -3), splitFrontMatter(readFileSync(join(repoRoot, 'docs', 'rules', f), 'utf8')).data]),
  );
  const rulesDir = join(dist, 'rules');
  const pages = new Set(isDir(rulesDir) ? readdirSync(rulesDir).filter((d) => isFile(join(rulesDir, d, 'index.html'))) : []);

  for (const r of out.rules) {
    const url = `${SITE}/rules/${r.id}/`;
    if (r.docs !== url) fail(`rule ${r.id}: its docs URL is ${r.docs}, not ${url}`);
    // The docs URL, as a path into dist: the page every finding links to.
    const path = new URL(r.docs, SITE).pathname;
    if (!isFile(join(dist, path, 'index.html'))) {
      fail(`rule ${r.id}: ${r.docs} resolves to no built page (${path}index.html)`);
      continue;
    }
    const p = rulePage(join(dist, path, 'index.html'));
    if (p.severity !== r.default) fail(`rule ${r.id}: the page shows severity ${p.severity}, \`airframe rules\` says ${r.default}`);
    if (p.retired) fail(`rule ${r.id}: \`airframe rules\` lists it, but its page is marked retired`);
  }
  for (const id of sources.keys()) if (!pages.has(id)) fail(`docs/rules/${id}.md has no page at /rules/${id}/`);
  for (const id of pages) if (!sources.has(id)) fail(`/rules/${id}/ is built from no docs/rules/${id}.md`);
  for (const [id, data] of sources) {
    if (!pages.has(id)) continue;
    const p = rulePage(join(rulesDir, id, 'index.html'));
    if (p.title !== id) fail(`/rules/${id}/ is titled "${p.title}", not ${id}`);
    if (p.severity !== data.severity) fail(`/rules/${id}/ shows severity ${p.severity}, its front matter says ${data.severity}`);
    if (p.since !== data.since) fail(`/rules/${id}/ shows since ${p.since}, its front matter says ${data.since}`);
    if (data.retired) {
      if (listed.has(id)) fail(`${id} is retired (${data.retired}) but \`airframe rules\` still lists it`);
      if (p.retired !== data.retired || !decodeText(p.html).includes(`retired in ${data.retired}`)) fail(`/rules/${id}/ is not marked retired in ${data.retired}`);
    } else if (p.retired) {
      fail(`/rules/${id}/ is marked retired, but its front matter is not`);
    }
  }
  const index = join(rulesDir, 'index.html');
  if (!isFile(index)) fail('the rule index /rules/ is missing');
  else {
    const html = readFileSync(index, 'utf8');
    for (const id of sources.keys()) if (!html.includes(`href="/rules/${id}/"`)) fail(`the rule index /rules/ does not link ${id}`);
  }
}

function checkApp(dist) {
  const app = join(dist, 'app');
  if (!isFile(join(app, 'index.html'))) fail('the PWA is missing: no /app/index.html');
  if (!isFile(join(app, 'sw.js'))) fail('the PWA has no service worker at /app/sw.js');
  if (!isFile(join(app, 'core', 'airframe.wasm'))) fail('the PWA has no core at /app/core/airframe.wasm');
  if (existsSync(join(app, '.vite'))) fail('/app/.vite is published: sync-content must leave out web/app/dist/.vite');
  if (isDir(app)) for (const f of walkFiles(app)) if (f.endsWith('.map')) fail(`source map published: ${f.slice(dist.length)}`);
}

function checkVersion(dist) {
  const { version } = siteVersion();
  const released = version !== 'dev';
  const home = readFileSync(join(dist, 'index.html'), 'utf8');
  const label = /<span[^>]*data-site-version="([^"]*)"[^>]*>([^<]*)<\/span>/.exec(home);
  if (!label) fail('the landing page has no release label (data-site-version)');
  else {
    if (label[1] !== version) fail(`the landing page was built for ${label[1]}, but the version is ${version}`);
    const want = released ? `Early release · ${version}` : 'Development build';
    if (decodeText(label[2]).trim() !== want) fail(`the landing page's release label reads "${label[2]}", not "${want}"`);
  }
  const install = /<code[^>]*data-install[^>]*>([\s\S]*?)<\/code>/.exec(home);
  const goRef = released ? version : 'latest';
  if (!install || !decodeText(install[1]).endsWith(`/cmd/airframe@${goRef}`)) fail(`the landing page's install command does not end in @${goRef}`);
  // The app's About box shows the same version (web/app/vite.config.ts,
  // web/app/src/components/AppShell.tsx's AboutDialog).
  const assets = join(dist, 'app', 'assets');
  const bundle = isDir(assets) ? walkFiles(assets).filter((f) => f.endsWith('.js')).map((f) => readFileSync(f, 'utf8')).find((js) => js.includes('about__version')) : undefined;
  if (!bundle) fail("the app's About box (\"about__version\") is in no /app/assets/*.js");
  // Any quote: the minifier writes string literals as template literals.
  else if (!new RegExp(`["'\`]${version.replace(/\./g, '\\.')}["'\`]`).test(bundle)) fail(`the app's About box was not built for ${version}`);
  if (released) {
    const text = decodeText(readFileSync(join(dist, 'start', 'index.html'), 'utf8'));
    const pins = [...text.matchAll(/version: (v\d+\.\d+\.\d+)/g)].map((m) => m[1]);
    if (pins.length === 0) fail('/start/ pins no Action version');
    for (const p of pins) if (p !== version) fail(`/start/ pins version: ${p}, not ${version}`);
  }
}

function checkHeaders(dist) {
  if (!isFile(join(dist, '404.html'))) fail('dist/404.html is missing: Pages serves it for a path that does not exist');
  const path = join(dist, '_headers');
  if (!isFile(path)) {
    fail('dist/_headers is missing');
    return;
  }
  const rules = new Map();
  let current;
  for (const line of readFileSync(path, 'utf8').split('\n')) {
    if (line.startsWith('#') || line.trim() === '') continue;
    if (!/^\s/.test(line)) {
      current = line.trim();
      rules.set(current, []);
    } else if (current) {
      rules.get(current).push(line.trim());
    }
  }
  for (const [pattern, lines] of rules) for (const l of lines) if (l.includes('__CSP_')) fail(`_headers ${pattern}: placeholder left unrendered`);
  const csp = (pattern) => (rules.get(pattern) ?? []).find((l) => l.startsWith('Content-Security-Policy:'));
  const site = csp('/*');
  const app = csp('/app/*');
  if (!site) fail('_headers has no Content-Security-Policy for /*');
  if (!app) fail('_headers has no Content-Security-Policy for /app/*');
  if (app && !/script-src [^;]*'wasm-unsafe-eval'/.test(app)) fail("/app/* CSP lacks 'wasm-unsafe-eval' in script-src");
  if (app && !/worker-src 'self'/.test(app)) fail("/app/* CSP lacks worker-src 'self'");
  if (site && /worker-src/.test(site)) fail('the /* CSP must not carry worker-src: only /app/* runs workers');
  // Cloudflare Web Analytics: the site's pages allow its beacon; the app
  // allows nothing third-party and asks Cloudflare not to add the beacon.
  if (site && !/script-src [^;]*https:\/\/static\.cloudflareinsights\.com/.test(site)) fail("/* CSP does not allow Cloudflare's beacon (https://static.cloudflareinsights.com) in script-src");
  if (site && !/connect-src [^;]*https:\/\/cloudflareinsights\.com/.test(site)) fail("/* CSP does not allow Cloudflare's reports (https://cloudflareinsights.com) in connect-src");
  // The app allows no third-party origin but, in connect-src only, the AI
  // providers its Agent panel calls with the user's own key; it detaches
  // the site's policy, which would block them.
  const agentOrigins = new Set(['https://api.anthropic.com', 'https://api.openai.com', 'https://openrouter.ai', 'http://localhost:*', 'http://127.0.0.1:*']);
  if (!(rules.get('/app/*') ?? []).includes('! Content-Security-Policy')) fail("/app/* does not detach the site's CSP (! Content-Security-Policy), which blocks the Agent panel's providers");
  const appConnect = app ? (/connect-src [^;]*/.exec(app)?.[0] ?? '') : '';
  for (const origin of agentOrigins) if (app && !appConnect.includes(origin)) fail(`/app/* CSP lacks ${origin} in connect-src, which the Agent panel calls`);
  // Live demos: uijig.com frames the app and the app reads its example
  // projects from there (web/app/src/demo.ts); nothing else may frame it.
  const demoOrigin = 'https://uijig.com';
  const appFrame = app ? (/frame-ancestors [^;]*/.exec(app)?.[0] ?? '') : '';
  if (app && !appConnect.includes(demoOrigin)) fail(`/app/* CSP lacks ${demoOrigin} in connect-src, where ?demo= reads its example`);
  if (app && appFrame !== `frame-ancestors 'self' ${demoOrigin}`) fail(`/app/* CSP must have frame-ancestors 'self' ${demoOrigin}, so only the walkthroughs embed it; has: ${appFrame}`);
  if (!(rules.get('/app/*') ?? []).includes('! X-Frame-Options')) fail('/app/* does not detach X-Frame-Options, which stops uijig.com embedding the app');
  for (const l of [site, app].filter(Boolean)) {
    const extra = l.match(/https?:\/\/[^\s;]+/g) ?? [];
    for (const origin of extra) {
      if (l === app ? !((agentOrigins.has(origin) && appConnect.includes(origin)) || origin === demoOrigin) : !/^https:\/\/(static\.)?cloudflareinsights\.com$/.test(origin)) {
        fail(`CSP allows ${origin}: ${l === app ? "the app allows only the Agent panel's providers, in connect-src" : 'the site allows only Cloudflare Web Analytics'}`);
      }
    }
  }
  if (!(rules.get('/app/*') ?? []).some((l) => /^Cache-Control:.*\bno-transform\b/.test(l))) fail('/app/* lacks Cache-Control: no-transform, which keeps Cloudflare from adding its beacon to the app');
  for (const l of [site, app].filter(Boolean)) {
    const scriptSrc = /script-src[^;]*/.exec(l)?.[0] ?? '';
    const styleSrc = /style-src [^;]*/.exec(l)?.[0] ?? '';
    if (/'unsafe-inline'|'unsafe-eval'/.test(scriptSrc + styleSrc)) fail(`CSP relaxed with unsafe-inline/unsafe-eval: ${l}`);
  }
  if (!(rules.get('/*.wasm') ?? []).includes('Content-Type: application/wasm')) fail('_headers does not serve *.wasm as application/wasm');
}

function checkNames(dist) {
  // A page may name Starboard only when its source does. The home page's
  // related-tools block (RelatedTools from @uijig/site-kit, shared by the
  // uijig sites) names all three tools by design.
  // The footers' link to Starboard's site is the one exception.
  const siblingLink = /<a\b[^>]*\bhref="https:\/\/starboard\.uijig\.com\/"[^>]*>\s*Starboard\s*<\/a>/g;
  const content = join(websiteDir, 'src', 'content', 'docs');
  for (const file of walkFiles(dist)) {
    const top = relative(dist, file).split(sep)[0];
    if (!file.endsWith('.html') || top === 'app' || top === 'releases') continue;
    if (!/starboard/i.test(readFileSync(file, 'utf8').replace(siblingLink, ''))) continue;
    const slug = relative(dist, file).split(sep).join('/').replace(/(^|\/)index\.html$/, '');
    const home = join(websiteDir, 'src', 'pages', 'index.astro');
    if (slug === '' && /<RelatedTools\b/.test(readFileSync(home, 'utf8'))) continue;
    const source = join(content, `${slug}.md`);
    const indexSource = join(content, slug, 'index.md');
    const md = isFile(source) ? source : isFile(indexSource) ? indexSource : undefined;
    if (!md || !/starboard/i.test(readFileSync(md, 'utf8'))) fail(`/${slug}${slug ? '/' : ''} names Starboard, and no repository page it is built from does`);
  }
}

function main() {
  const { dist, bin } = parseArgs(process.argv.slice(2));
  if (!isDir(dist)) throw new Error(`${dist} does not exist: build the site first (cd website && pnpm build)`);
  if (!isFile(bin)) throw new Error(`${bin} does not exist: run make build first`);
  checkSchemas(dist, bin);
  checkRules(dist, bin);
  checkApp(dist);
  checkVersion(dist);
  checkHeaders(dist);
  // The MCP server needs a project to serve: the website's own (website/airframe.yaml).
  checkLlms({ dist, bin, tool: 'airframe', title: 'Airframe', rootFlag: '--root', repoRoot: join(repoRoot, 'website'), version: siteVersion().version, fail });
  checkNames(dist);
  for (const n of notes) console.log(`site-check: note: ${n}`);
  if (failures.length > 0) {
    console.error(`site-check: ${failures.length} problem(s):\n  ${failures.join('\n  ')}`);
    process.exit(1);
  }
  console.log(`site-check: schemas, rule pages and their docs URLs, /app/, the version (${siteVersion().version}), _headers and 404.html all match.`);
}

try {
  main();
} catch (error) {
  console.error(`site-check: ${error.message}`);
  process.exit(1);
}

#!/usr/bin/env node
// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
//
// prepare-docs.mjs — turn the repository's Markdown into Starlight pages
// under src/content/docs/ (sync-content.sh runs it before every build).
// Nothing it writes is committed; the repository's files are the only source.
//
// Sagegrouse checks <slug>/index.md files. Starlight uses the directory
// as the route, so repository docs keep their existing URLs.
//
//   docs/guides/<name>.md   -> guides/<name>/index.md (/guides/<name>/)
//   docs/tutorials/<name>.md -> tutorials/<name>/index.md, and its index.mdx
//                              -> tutorials/index.mdx (/tutorials/, cards)
//   docs/agents/<name>.md   -> agents/<name>/index.md (/agents/<name>/)
//   docs/rules/<id>.md      -> rules/<id>/index.md    (/rules/<id>/, diag.DocsURL)
//   docs/specs/2026-11-27-airframe-design.md -> spec/index.md (/spec/)
//   docs/releasing.md       -> releasing/index.md   (/releasing/)
//   README.md (Install to GitHub Action) -> start/index.md (/start/)
//   LICENSE, after src/license.md -> license/index.md (/license/)
//   internal/schema/*.schema.json -> schemas/index.md (/schemas/, the index)
//   `airframe rules --json` and the rule pages -> rules/index.md (/rules/)
//
// Each page's "# Title" line becomes its front matter title, and its
// "Edit page" link opens its source. The docs link to each other the way
// GitHub reads them (`../rules/alias-cycle.md`, `components.md#…`); here
// such a link becomes the page's URL on the site, and a relative link to
// any other file in the repository becomes a link to it on GitHub. A link
// to a path that does not exist fails the build. A rule page gains a line
// with its severity and the release it came in (and, retired, the release
// that retired it, and a Retired badge in the sidebar). Every pinned
// `version: vX.Y.Z` names the release the site was built for, unless that
// is "dev".
//
// Usage: node scripts/prepare-docs.mjs [--bin <airframe>] [--version <vX.Y.Z|dev>]

import { execFileSync } from 'node:child_process';
import { existsSync, mkdirSync, readdirSync, readFileSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join, posix, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

import { parse as parseYaml } from 'yaml';

export const GITHUB = 'https://github.com/c65llc/airframe';
export const SITE = 'https://airframe.uijig.com';
export const SPEC = 'docs/specs/2026-11-27-airframe-design.md';

/** The front matter of a page (a YAML object, or {}) and the text after it. */
export function splitFrontMatter(text) {
  const m = /^---\n([\s\S]*?)\n---\n/.exec(text);
  if (!m) return { data: {}, body: text };
  return { data: parseYaml(m[1]) ?? {}, body: text.slice(m[0].length) };
}

/** The page's "# Title" (its first non-blank line) and the text after it. */
export function takeTitle(body, source) {
  const lines = body.split('\n');
  let i = 0;
  while (i < lines.length && lines[i].trim() === '') i += 1;
  const m = /^# (.+)$/.exec(lines[i] ?? '');
  if (!m) throw new Error(`${source} must open with a "# Title" line`);
  i += 1;
  while (i < lines.length && lines[i].trim() === '') i += 1;
  return { title: m[1].trim(), body: lines.slice(i).join('\n') };
}

/**
 * The page's title and the text after it: front matter `title` when it has
 * one (a tutorial), else its "# Title" line.
 */
export function pageTitle(data, body, source) {
  if (typeof data.title === 'string' && data.title.trim() !== '') return { title: data.title.trim(), body: body.replace(/^\n+/, '') };
  return takeTitle(body, source);
}

/** A YAML double-quoted string. */
export const yamlString = (s) => JSON.stringify(String(s));

/** Markdown inline text as plain text, for a description. */
export const plain = (s) => s.replace(/`([^`]*)`/g, '$1').replace(/\*\*([^*]*)\*\*/g, '$1').replace(/\[([^\]]*)\]\([^)]*\)/g, '$1');

/**
 * Rewrite every relative link target in a Markdown page, outside fenced
 * code blocks and inline code: `map(target)` returns the new target, or
 * throws. Absolute URLs, mailto: and same-page #fragments are left alone.
 */
export function rewriteLinks(markdown, map) {
  const out = [];
  let fence = null;
  for (const line of markdown.split('\n')) {
    const f = /^\s*(`{3,}|~{3,})/.exec(line);
    if (fence) {
      if (f && f[1][0] === fence[0] && f[1].length >= fence.length && line.trim() === f[1]) fence = null;
      out.push(line);
      continue;
    }
    if (f) {
      fence = f[1];
      out.push(line);
      continue;
    }
    // Inline code spans are set aside so nothing inside one is rewritten.
    const spans = [];
    const masked = line.replace(/(`+)([\s\S]*?[^`])\1(?!`)/g, (s) => {
      spans.push(s);
      return `\u0000${spans.length - 1}\u0000`;
    });
    const rewritten = masked.replace(/\]\(([^)\s]+)((?:\s+"[^"]*")?)\)/g, (whole, target, title) => {
      if (/^[a-z][a-z0-9+.-]*:/i.test(target) || target.startsWith('#')) return whole;
      return `](${map(target)}${title})`;
    });
    out.push(rewritten.replace(/\u0000(\d+)\u0000/g, (_, n) => spans[Number(n)]));
  }
  return out.join('\n');
}

/**
 * A link mapper for a page whose source is `source` (a path relative to the
 * repository root): a target that is a published page becomes its URL, any
 * other existing file or directory a GitHub link, and anything else fails.
 */
export function linkMapper(source, pages, repoRoot) {
  return (target) => {
    const hash = target.indexOf('#');
    const path = hash < 0 ? target : target.slice(0, hash);
    const fragment = hash < 0 ? '' : target.slice(hash);
    if (path.startsWith('/')) throw new Error(`${source}: link ${target} is root-relative; link to the file relatively, as GitHub reads it`);
    const rel = posix.normalize(posix.join(posix.dirname(source), decodeURIComponent(path))).replace(/\/$/, '');
    if (rel.startsWith('..')) throw new Error(`${source}: link ${target} leaves the repository`);
    if (pages.has(rel)) return `/${pages.get(rel)}/${fragment}`;
    const full = join(repoRoot, rel);
    if (!existsSync(full)) throw new Error(`${source}: link ${target} names ${rel}, which does not exist`);
    const kind = statSync(full).isDirectory() ? 'tree' : 'blob';
    return `${GITHUB}/${kind}/main/${rel}${fragment}`;
  };
}

/**
 * Pin every `version: vX.Y.Z` to the site's version (when it is a release).
 * The README writes the literal placeholder `vX.Y.Z`, so it never names a
 * stale release; the site fills in the one it was built for.
 */
export const pinVersion = (text, version) =>
  version === 'dev' ? text : text.replace(/(\bversion: )(?:v\d+\.\d+\.\d+|vX\.Y\.Z)\b/g, `$1${version}`);

/** The front matter block for a page. */
export function frontMatter(fields) {
  const lines = ['---'];
  for (const [k, v] of Object.entries(fields)) {
    if (v === undefined) continue;
    if (typeof v === 'object' && v !== null) lines.push(`${k}: ${JSON.stringify(v)}`);
    else if (typeof v === 'boolean' || typeof v === 'number') lines.push(`${k}: ${v}`);
    else lines.push(`${k}: ${yamlString(v)}`);
  }
  lines.push('---', '');
  return lines.join('\n');
}

/** The line under a rule page's title: its severity, since and, if retired, when. */
export function ruleMeta(id, data) {
  for (const key of ['severity', 'since']) if (!data[key]) throw new Error(`docs/rules/${id}.md: front matter has no ${key}`);
  const attrs = [`data-rule-severity="${data.severity}"`, `data-rule-since="${data.since}"`];
  const parts = [`Default severity: <strong>${data.severity}</strong>`, `since ${data.since}`];
  if (data.retired) {
    attrs.push(`data-rule-retired="${data.retired}"`);
    parts.push(`<strong>retired in ${data.retired}</strong>`);
  }
  return `<p class="rule-meta" ${attrs.join(' ')}>${parts.join(' · ')}</p>\n\n`;
}

/** The first line of a rule page's body: its one-line summary (docs_test.go). */
export const ruleSummary = (body) => body.split('\n').find((l) => l.trim() !== '') ?? '';

const KIND_HEADINGS = {
  load: ['Loading the project', 'Reported while Airframe reads the project, before any check runs. Nothing else is checked until they are fixed.'],
  check: ['Checks', 'Lint checks of the loaded project: tiers, modes, invariants, consumers and components.'],
  build: ['Building', 'Reported by `airframe build` and by lint when an output cannot be written.'],
};

/**
 * The rule index: the lint rules `airframe rules --json` lists, grouped by
 * kind, then the import findings and the retired IDs, each with its
 * severity, the release it came in and its summary.
 */
export function rulesIndex(listed, rulePages) {
  const row = (id) => {
    const p = rulePages.get(id);
    return `| [${id}](/rules/${id}/) | ${p.data.severity} | ${p.data.since} | ${p.summary.replace(/\|/g, '\\|')} |`;
  };
  const table = (ids) => ['| Rule | Default severity | Since | What it reports |', '|---|---|---|---|', ...ids.map(row)].join('\n');
  const listedIds = new Set(listed.map((r) => r.id));
  const kinds = [...new Set(listed.map((r) => r.kind))].sort((a, b) => Object.keys(KIND_HEADINGS).indexOf(a) - Object.keys(KIND_HEADINGS).indexOf(b));
  const sections = [];
  for (const kind of kinds) {
    const [heading, lede] = KIND_HEADINGS[kind] ?? [kind, ''];
    const ids = listed.filter((r) => r.kind === kind).map((r) => r.id).sort();
    sections.push(`## ${heading}\n\n${lede}\n\n${table(ids)}`);
  }
  const imports = [...rulePages.keys()].filter((id) => !listedIds.has(id) && !rulePages.get(id).data.retired).sort();
  if (imports.length > 0) sections.push(`## Import findings\n\nReported by \`airframe import css\`, not by lint, so \`airframe rules\` does not list them.\n\n${table(imports)}`);
  const retired = [...rulePages.keys()].filter((id) => rulePages.get(id).data.retired).sort();
  if (retired.length > 0) {
    sections.push(
      `## Retired\n\nNo release reports these any more. Each keeps its page, because rule IDs are addresses.\n\n` +
        ['| Rule | Default severity | Since | Retired in | What it reported |', '|---|---|---|---|---|', ...retired.map((id) => {
          const p = rulePages.get(id);
          return `| [${id}](/rules/${id}/) | ${p.data.severity} | ${p.data.since} | ${p.data.retired} | ${p.summary.replace(/\|/g, '\\|')} |`;
        })].join('\n'),
    );
  }
  return (
    frontMatter({
      title: 'Rules',
      description: 'Every finding Airframe reports, by group, each with its default severity, the release it came in and a page of its own.',
      editUrl: false,
      sidebar: { label: 'All rules', order: 0 },
    }) +
    'Every finding Airframe reports links to its page here, at `https://airframe.uijig.com/rules/<id>/`. ' +
    '`airframe rules` lists the lint rules, and `airframe explain <rule>` prints a page offline.\n\n' +
    sections.join('\n\n') +
    '\n'
  );
}

/** The schemas page: each embedded JSON Schema, where it is published and what it describes. */
export function schemasPage(schemas) {
  const rows = schemas.map(({ name, title }) => `| [\`${name}\`](/schema/v1/${name}.json) | ${title} | \`airframe schema ${name}\` |`);
  return (
    frontMatter({
      title: 'JSON Schemas',
      description: "The JSON Schemas Airframe validates its documents and reports against, published byte for byte as the binary embeds them.",
      editUrl: false,
    }) +
    'Airframe embeds a JSON Schema for each document it reads and each JSON report it writes. ' +
    'Each is published here at `/schema/v1/<name>.json`, byte for byte the file the binary embeds, ' +
    'and `airframe schema <name>` prints the same bytes offline.\n\n' +
    ['| Schema | Describes | Offline |', '|---|---|---|', ...rows].join('\n') +
    '\n'
  );
}

/**
 * The README's sections from `## Install` up to (not including) `## License`,
 * and its lede: the first paragraph line after the title that is neither a
 * badge (the site's CSP loads no remote image) nor the UI Jig hub line (the
 * site's footer and header already link the suite).
 */
export function readmeStart(readme) {
  const from = readme.indexOf('\n## Install\n');
  const to = readme.indexOf('\n## License\n');
  if (from < 0 || to < 0 || to < from) throw new Error('README.md must have ## Install before ## License');
  const skip = (l) => l.trim() === '' || l.startsWith('#') || l.startsWith('[![') || l.startsWith('Part of [UI Jig]');
  const lede = readme.split('\n').find((l, i, all) => i > 0 && !skip(l) && all.slice(0, i).some((x) => x.startsWith('# ')));
  return { lede, body: readme.slice(from + 1, to + 1) };
}

/**
 * A page's place in its sidebar group: its front matter's sidebar.order, or
 * last (Infinity) when it has none.
 */
export function sidebarOrder(text) {
  const order = splitFrontMatter(text.replace(/\r/g, '')).data.sidebar?.order;
  return typeof order === 'number' ? order : Infinity;
}

function walkMd(dir) {
  return readdirSync(dir)
    .filter((f) => f.endsWith('.md'))
    .sort()
    .map((f) => join(dir, f));
}

function main() {
  const websiteDir = resolve(dirname(fileURLToPath(import.meta.url)), '..');
  const repoRoot = resolve(websiteDir, '..');
  const contentDir = join(websiteDir, 'src', 'content', 'docs');
  let bin = process.env.AIRFRAME_BIN ?? join(repoRoot, 'bin', 'airframe');
  let version = 'dev';
  const argv = process.argv.slice(2);
  for (let i = 0; i < argv.length; i += 1) {
    if (argv[i] === '--bin' && argv[i + 1]) bin = resolve(argv[++i]);
    else if (argv[i] === '--version' && argv[i + 1]) version = argv[++i];
    else throw new Error(`unknown argument: ${argv[i]}`);
  }
  if (!existsSync(bin)) throw new Error(`${bin} does not exist: run make build first (the rule index groups the rules \`airframe rules --json\` lists)`);
  const listed = JSON.parse(execFileSync(bin, ['rules', '--json'], { encoding: 'utf8' })).rules;

  // Every published page, by source path.
  const pages = new Map();
  const guides = walkMd(join(repoRoot, 'docs', 'guides')).map((f) => f.slice(repoRoot.length + 1));
  const rules = walkMd(join(repoRoot, 'docs', 'rules')).map((f) => f.slice(repoRoot.length + 1));
  for (const g of guides) pages.set(g, `guides/${posix.basename(g, '.md')}`);
  for (const r of rules) pages.set(r, `rules/${posix.basename(r, '.md')}`);
  // A section's pages, in their sidebar order.
  const ordered = (dir) =>
    existsSync(dir)
      ? walkMd(dir)
          .map((f) => ({ f, order: sidebarOrder(readFileSync(f, 'utf8')) }))
          .sort((a, b) => a.order - b.order)
          .map(({ f }) => f.slice(repoRoot.length + 1))
      : [];
  // Tutorials; the index lists them as cards.
  const tutorials = ordered(join(repoRoot, 'docs', 'tutorials'));
  // Using Airframe with coding agents.
  const agents = ordered(join(repoRoot, 'docs', 'agents'));
  for (const a of agents) pages.set(a, `agents/${posix.basename(a, '.md')}`);
  const TUTORIALS_INDEX = 'docs/tutorials/index.mdx';
  for (const t of tutorials) pages.set(t, `tutorials/${posix.basename(t, '.md')}`);
  if (existsSync(join(repoRoot, TUTORIALS_INDEX))) pages.set(TUTORIALS_INDEX, 'tutorials');
  pages.set(SPEC, 'spec');
  pages.set('docs/releasing.md', 'releasing');
  pages.set('README.md', 'start');
  pages.set('LICENSE', 'license');

  rmSync(contentDir, { recursive: true, force: true });
  const write = (slug, text, extension = 'md') => {
    const directory = join(contentDir, slug);
    mkdirSync(directory, { recursive: true });
    writeFileSync(join(directory, `index.${extension}`), text);
  };
  const edit = (source) => `${GITHUB}/edit/main/${source}`;

  const indexes = pages.has(TUTORIALS_INDEX) ? [TUTORIALS_INDEX] : [];
  for (const source of [...guides, ...tutorials, ...agents, ...indexes, SPEC, 'docs/releasing.md']) {
    const { data, body } = splitFrontMatter(readFileSync(join(repoRoot, source), 'utf8').replace(/\r/g, ''));
    const { title, body: rest } = pageTitle(data, body, source);
    const text = pinVersion(rewriteLinks(rest, linkMapper(source, pages, repoRoot)), version);
    write(pages.get(source), frontMatter({ ...data, title, editUrl: edit(source) }) + text, source.endsWith('.mdx') ? 'mdx' : 'md');
  }

  const rulePages = new Map();
  for (const source of rules) {
    const id = posix.basename(source, '.md');
    const { data, body } = splitFrontMatter(readFileSync(join(repoRoot, source), 'utf8').replace(/\r/g, ''));
    const { title, body: rest } = takeTitle(body, source);
    if (title !== id) throw new Error(`${source}: its title is "${title}", not its ID ${id}`);
    const summary = ruleSummary(rest);
    rulePages.set(id, { data, summary });
    const text = pinVersion(rewriteLinks(rest, linkMapper(source, pages, repoRoot)), version);
    write(
      `rules/${id}`,
      frontMatter({
        title: id,
        description: plain(summary),
        editUrl: edit(source),
        severity: data.severity,
        since: data.since,
        retired: data.retired,
        sidebar: data.retired ? { badge: { text: 'Retired', variant: 'caution' } } : undefined,
      }) +
        ruleMeta(id, data) +
        text,
    );
  }
  for (const r of listed) if (!rulePages.has(r.id)) throw new Error(`\`airframe rules\` lists ${r.id}, which has no docs/rules/${r.id}.md`);
  write('rules', rulesIndex(listed, rulePages));

  const readme = readFileSync(join(repoRoot, 'README.md'), 'utf8').replace(/\r/g, '');
  const start = readmeStart(readme);
  write(
    'start',
    frontMatter({
      title: 'Start',
      description: 'Install Airframe, start a project, check it and build it, and run it in CI with the GitHub Action.',
      editUrl: edit('README.md'),
    }) + pinVersion(rewriteLinks(`${start.lede}\n\n${start.body}`, linkMapper('README.md', pages, repoRoot)), version),
  );

  const schemaDir = join(repoRoot, 'internal', 'schema');
  const schemas = readdirSync(schemaDir)
    .filter((f) => f.endsWith('.schema.json'))
    .sort()
    .map((f) => ({ name: f.slice(0, -'.schema.json'.length), title: JSON.parse(readFileSync(join(schemaDir, f), 'utf8')).title ?? '' }));
  write('schemas', schemasPage(schemas));

  // The license page: the explainer, then the license text.
  const explainer = readFileSync(join(websiteDir, 'src', 'license.md'), 'utf8');
  write(
    'license',
    explainer +
      '\n## The license text\n\n' +
      `This is the [LICENSE](${GITHUB}/blob/main/LICENSE) file in the repository, unchanged.\n\n` +
      // `wrap`: the licence lines are wider than a phone, and a code block
      // that scrolls sideways is a scrollable region axe requires to be
      // keyboard-focusable. Wrapped, it never scrolls. preserveIndent=false:
      // the licence's indentation only centres its headings, and kept as a
      // hanging indent it is wider than a phone.
      '```text wrap preserveIndent=false\n' +
      readFileSync(join(repoRoot, 'LICENSE'), 'utf8').replace(/\r/g, '') +
      '```\n',
  );

  // Keep Guides and Rules flat in the sidebar even though Sagegrouse
  // requires each page to live in its own directory.
  const sidebar = {
    agents: agents.map((source) => pages.get(source)),
    guides: guides.map((source) => pages.get(source)),
    tutorials: [...(indexes.length ? [{ label: 'Overview', link: '/tutorials/' }] : []), ...tutorials.map((source) => pages.get(source))],
    rules: ['rules', ...rules.map((source) => pages.get(source))],
  };
  const generatedDir = join(websiteDir, 'src', 'generated');
  mkdirSync(generatedDir, { recursive: true });
  writeFileSync(join(generatedDir, 'docs-sidebar.json'), JSON.stringify(sidebar));

  console.log(`[prepare-docs] ${guides.length} guides, ${tutorials.length} tutorials, ${agents.length} agent pages, ${rules.length} rule pages (${listed.length} listed by \`airframe rules\`), the spec, releasing, start, license and ${schemas.length} schemas`);
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    main();
  } catch (error) {
    console.error(`[prepare-docs] ${error.message}`);
    process.exit(1);
  }
}

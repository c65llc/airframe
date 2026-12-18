// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
//
// Unit tests for prepare-docs.mjs: titles, link rewriting, version pins,
// the rule pages' meta line and the rule index. `node --test`.

import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { after, test } from 'node:test';

import {
  frontMatter,
  linkMapper,
  pageTitle,
  pinVersion,
  readmeStart,
  ruleMeta,
  rulesIndex,
  rewriteLinks,
  sidebarOrder,
  splitFrontMatter,
  takeTitle,
} from './prepare-docs.mjs';

const repo = mkdtempSync(join(tmpdir(), 'prepare-docs-'));
after(() => rmSync(repo, { recursive: true, force: true }));
mkdirSync(join(repo, 'docs', 'guides'), { recursive: true });
mkdirSync(join(repo, 'docs', 'rules'), { recursive: true });
mkdirSync(join(repo, '.github', 'workflows'), { recursive: true });
writeFileSync(join(repo, 'docs', 'guides', 'apple.md'), '# Apple\n');
writeFileSync(join(repo, 'docs', 'rules', 'alias-cycle.md'), '# alias-cycle\n');
writeFileSync(join(repo, '.github', 'workflows', 'release.yml'), 'name: Release\n');
writeFileSync(join(repo, 'README.md'), '# Airframe\n');

const pages = new Map([
  ['docs/guides/apple.md', 'guides/apple'],
  ['docs/rules/alias-cycle.md', 'rules/alias-cycle'],
  ['README.md', 'start'],
]);

test('front matter is split from the body and the "# Title" line taken', () => {
  const { data, body } = splitFrontMatter('---\nseverity: warn\nsince: v0.1.0\n---\n\n# emit-x\n\nA summary.\n');
  assert.deepEqual(data, { severity: 'warn', since: 'v0.1.0' });
  assert.deepEqual(takeTitle(body, 'x.md'), { title: 'emit-x', body: 'A summary.\n' });
  assert.deepEqual(splitFrontMatter('# T\n'), { data: {}, body: '# T\n' });
  assert.throws(() => takeTitle('No title\n', 'x.md'), /must open with a "# Title" line/);
});

test('a tutorial titled in its front matter keeps its body whole; any other page takes its "# Title" line', () => {
  const tutorial = splitFrontMatter('---\ntitle: Browse tokens\nart:\n  image: /tutorials/tokens/table.webp\n---\n\nThe Tokens view.\n');
  assert.deepEqual(pageTitle(tutorial.data, tutorial.body, 'docs/tutorials/tokens.md'), { title: 'Browse tokens', body: 'The Tokens view.\n' });
  const guide = splitFrontMatter('---\nart:\n  image: /showcase/editor.webp\n---\n\n# The desktop app\n\nA window.\n');
  assert.deepEqual(pageTitle(guide.data, guide.body, 'docs/guides/desktop.md'), { title: 'The desktop app', body: 'A window.\n' });
  assert.throws(() => pageTitle({ title: ' ' }, 'No title\n', 'x.md'), /must open with a "# Title" line/);
});

test('a page sorts by its front matter sidebar.order, and one without it goes last', () => {
  assert.equal(sidebarOrder('---\ntitle: Skills\nsidebar:\n  order: 3\n---\n\nText.\n'), 3);
  assert.equal(sidebarOrder('---\r\ntitle: Skills\r\nsidebar:\r\n  order: 2\r\n---\r\n'), 2);
  assert.equal(sidebarOrder('---\ntitle: Skills\n---\n'), Infinity);
  assert.equal(sidebarOrder('# Skills\n'), Infinity);
});

test('links between published pages become their URLs, fragments kept', () => {
  const map = linkMapper('docs/guides/consumers.md', pages, repo);
  assert.equal(map('apple.md'), '/guides/apple/');
  assert.equal(map('apple.md#colorsets'), '/guides/apple/#colorsets');
  assert.equal(map('../rules/alias-cycle.md'), '/rules/alias-cycle/');
  assert.equal(map('../../README.md#install'), '/start/#install');
});

test('a link to another file in the repository goes to GitHub; a missing one fails', () => {
  const map = linkMapper('docs/releasing.md', pages, repo);
  assert.equal(map('../.github/workflows/release.yml'), 'https://github.com/c65llc/airframe/blob/main/.github/workflows/release.yml');
  assert.equal(map('../.github/workflows/'), 'https://github.com/c65llc/airframe/tree/main/.github/workflows');
  assert.throws(() => map('../no-such-file.md'), /names no-such-file\.md, which does not exist/);
  assert.throws(() => map('../../outside.md'), /leaves the repository/);
  assert.throws(() => map('/docs/guides/apple.md'), /root-relative/);
});

test('rewriteLinks leaves code, absolute URLs and fragments alone', () => {
  const map = linkMapper('docs/guides/consumers.md', pages, repo);
  const md = [
    'See [Apple](apple.md) and [`alias-cycle`](../rules/alias-cycle.md "the rule").',
    'Not `[code](apple.md)`, nor [the web](https://example.com/x.md), nor [here](#below).',
    '```md',
    '[inside a fence](apple.md)',
    '```',
    '![a picture](apple.md)',
  ].join('\n');
  assert.equal(
    rewriteLinks(md, map),
    [
      'See [Apple](/guides/apple/) and [`alias-cycle`](/rules/alias-cycle/ "the rule").',
      'Not `[code](apple.md)`, nor [the web](https://example.com/x.md), nor [here](#below).',
      '```md',
      '[inside a fence](apple.md)',
      '```',
      '![a picture](/guides/apple/)',
    ].join('\n'),
  );
});

test('version pins follow the site version, except in a development build', () => {
  const text = '    version: v0.11.0\n# version: v0.1.0 too\n';
  assert.equal(pinVersion(text, 'v0.12.0'), '    version: v0.12.0\n# version: v0.12.0 too\n');
  assert.equal(pinVersion(text, 'dev'), text);
});

test("the README's vX.Y.Z placeholder becomes the site version, except in a development build", () => {
  const text = '    version: vX.Y.Z   # the exact release to download\n';
  assert.equal(pinVersion(text, 'v0.25.0'), '    version: v0.25.0   # the exact release to download\n');
  assert.equal(pinVersion(text, 'dev'), text);
});

test('a rule page states its severity and since, and a retired one when it was retired', () => {
  assert.equal(
    ruleMeta('alias-cycle', { severity: 'error', since: 'v0.1.0' }),
    '<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.1.0">Default severity: <strong>error</strong> · since v0.1.0</p>\n\n',
  );
  assert.match(ruleMeta('emit-unsupported', { severity: 'warn', since: 'v0.1.0', retired: 'v0.5.0' }), /data-rule-retired="v0\.5\.0".*retired in v0\.5\.0/);
  assert.throws(() => ruleMeta('x', { since: 'v0.1.0' }), /no severity/);
});

test('the rule index groups the listed rules by kind, then import findings and retired IDs', () => {
  const listed = [
    { id: 'contrast-below', kind: 'check' },
    { id: 'alias-cycle', kind: 'load' },
    { id: 'emit-failed', kind: 'build' },
  ];
  const page = (severity, summary, retired) => ({ data: { severity, since: 'v0.1.0', retired }, summary });
  const rulePages = new Map([
    ['alias-cycle', page('error', 'Tokens alias each other in a loop.')],
    ['contrast-below', page('error', 'A pair | falls below.')],
    ['emit-failed', page('error', 'An emitter failed.')],
    ['import-nothing', page('error', 'Nothing to import.')],
    ['emit-unsupported', page('warn', 'Not built yet.', 'v0.5.0')],
  ]);
  const text = rulesIndex(listed, rulePages);
  const order = ['## Loading the project', '## Checks', '## Building', '## Import findings', '## Retired'].map((h) => text.indexOf(h));
  assert.ok(order.every((at) => at >= 0), text);
  assert.deepEqual([...order].sort((a, b) => a - b), order);
  assert.match(text, /\| \[alias-cycle\]\(\/rules\/alias-cycle\/\) \| error \| v0\.1\.0 \| Tokens alias each other in a loop\. \|/);
  assert.match(text, /A pair \\\| falls below\./, 'a | in a summary is escaped');
  assert.match(text, /\| \[emit-unsupported\]\(\/rules\/emit-unsupported\/\) \| warn \| v0\.1\.0 \| v0\.5\.0 \|/);
  assert.ok(text.indexOf('import-nothing') > text.indexOf('## Import findings'));
});

test('the start page is the README from Install up to License', () => {
  const readme = '# Airframe\n\nAirframe is a tool.\n\n## Status\n\nx\n\n## Install\n\ngo install\n\n## GitHub Action\n\nyaml\n\n## License\n\nAGPL\n';
  assert.deepEqual(readmeStart(readme), { lede: 'Airframe is a tool.', body: '## Install\n\ngo install\n\n## GitHub Action\n\nyaml\n\n' });
});

test("the start page's lede skips the README's badges and UI Jig hub line", () => {
  const readme = '# Airframe\n\n[![Docs](https://img.shields.io/badge/docs.svg)](https://airframe.uijig.com/)\n[![Latest release](https://img.shields.io/x.svg)](https://example.com/)\n\nPart of [UI Jig](https://uijig.com/), with others.\n\nAirframe is a tool.\n\n## Install\n\ngo install\n\n## License\n\nAGPL\n';
  assert.equal(readmeStart(readme).lede, 'Airframe is a tool.');
});

test('front matter quotes strings and writes objects inline', () => {
  assert.equal(frontMatter({ title: 'A "b"', editUrl: false, skipped: undefined, sidebar: { order: 0 } }), '---\ntitle: "A \\"b\\""\neditUrl: false\nsidebar: {"order":0}\n---\n');
});

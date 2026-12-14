// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
//
// Unit tests for pages-worker.mjs: the worker it writes runs on its own (no
// node_modules beside it) and negotiates markdown through env.ASSETS.

import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';
import { after, test } from 'node:test';

import { STATIC_ROUTES, writePagesWorker } from './pages-worker.mjs';

const roots = [];
after(() => roots.forEach((root) => rmSync(root, { recursive: true, force: true })));

function site() {
  const dist = mkdtempSync(join(tmpdir(), 'pages-worker-'));
  roots.push(dist);
  mkdirSync(join(dist, 'start'), { recursive: true });
  writeFileSync(join(dist, 'index.html'), '<h1>Airframe</h1>');
  writeFileSync(join(dist, 'start/index.html'), '<h1>Start</h1>');
  writeFileSync(join(dist, 'start/index.md'), '# Start\n');
  return dist;
}

/** An ASSETS binding over dist that adds a _headers-like CSP to every response, as Pages' asset server does. */
function assets(dist) {
  return {
    async fetch(request) {
      const { pathname } = new URL(request.url);
      const file = join(dist, pathname.endsWith('/') ? `${pathname}index.html` : pathname);
      try {
        return new Response(readFileSync(file), {
          headers: { 'content-type': file.endsWith('.md') ? 'text/markdown' : 'text/html', 'content-security-policy': "default-src 'self'" },
        });
      } catch {
        return new Response('not found', { status: 404 });
      }
    },
  };
}

test('the worker serves markdown to agents and HTML to browsers, keeping the asset headers', async () => {
  const dist = site();
  writePagesWorker(dist);
  const worker = (await import(pathToFileURL(join(dist, '_worker.js/index.js')).href)).default;
  const env = { ASSETS: assets(dist) };

  const agent = await worker.fetch(new Request('https://airframe.uijig.com/start/', { headers: { accept: 'text/markdown' } }), env);
  assert.equal(await agent.text(), '# Start\n');
  assert.equal(agent.headers.get('content-type'), 'text/markdown; charset=utf-8');
  assert.equal(agent.headers.get('vary'), 'Accept');
  assert.equal(agent.headers.get('content-security-policy'), "default-src 'self'");

  const browser = await worker.fetch(new Request('https://airframe.uijig.com/start/', { headers: { accept: 'text/html' } }), env);
  assert.equal(await browser.text(), '<h1>Start</h1>');
  assert.equal(browser.headers.get('vary'), 'Accept');
  assert.equal(browser.headers.get('content-security-policy'), "default-src 'self'");
});

test('_routes.json sends every page through the worker and leaves static folders out', () => {
  const dist = site();
  writePagesWorker(dist);
  const routes = JSON.parse(readFileSync(join(dist, '_routes.json'), 'utf8'));
  assert.deepEqual(routes, { version: 1, include: ['/*'], exclude: STATIC_ROUTES });
  assert.ok(routes.exclude.length + routes.include.length <= 100, 'Pages allows at most 100 rules');
});

test('it refuses a dist with no site, or one that already has a worker', () => {
  const empty = mkdtempSync(join(tmpdir(), 'pages-worker-'));
  roots.push(empty);
  assert.throws(() => writePagesWorker(empty), /no index\.html/);
  const dist = site();
  writePagesWorker(dist);
  assert.throws(() => writePagesWorker(dist), /already exists/);
});

test('it refuses to exclude a folder that holds markdown copies', () => {
  const dist = site();
  mkdirSync(join(dist, 'app'), { recursive: true });
  writeFileSync(join(dist, 'app/index.md'), '# App\n');
  assert.throws(() => writePagesWorker(dist), /\/app\/index\.md/);
});

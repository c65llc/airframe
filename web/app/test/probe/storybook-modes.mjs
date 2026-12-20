// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import assert from 'node:assert/strict';
import { chromium } from '@playwright/test';
import { createServer } from 'node:http';
import console from 'node:console';
import process from 'node:process';
import { URL } from 'node:url';
import { readFile } from 'node:fs/promises';
import { extname, resolve, sep } from 'node:path';
const directory = process.argv[2];
assert.ok(directory, 'Pass the Storybook static build directory');
const root = resolve(directory);
const types = { '.html': 'text/html', '.js': 'text/javascript', '.mjs': 'text/javascript', '.css': 'text/css', '.json': 'application/json', '.svg': 'image/svg+xml', '.woff2': 'font/woff2' };
const server = createServer(async (request, response) => {
  try {
    const pathname = new URL(request.url, 'http://127.0.0.1').pathname;
    const file = resolve(root, '.' + decodeURIComponent(pathname === '/' ? '/index.html' : pathname));
    if (!file.startsWith(root + sep)) { response.writeHead(403).end(); return; }
    const data = await readFile(file);
    response.writeHead(200, { 'Content-Type': types[extname(file)] ?? 'application/octet-stream' });
    response.end(data);
  } catch { if (!response.headersSent) response.writeHead(404); response.end(); }
});
await new Promise((done) => server.listen(0, '127.0.0.1', done));
const address = server.address();
const browser = await chromium.launch();
try {
  const page = await browser.newPage({ colorScheme: 'dark' });
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  await page.goto(`http://127.0.0.1:${address.port}/?path=/story/fixture-modes--default`);
  const frame = page.frameLocator('#storybook-preview-iframe');
  await frame.locator('#mode-sample').waitFor({ timeout: 30000 });
  const sample = () => frame.locator('#mode-sample').evaluate(element => {
    const owner = element.ownerDocument;
    const root = owner.documentElement;
    const view = owner.defaultView;
    return {
      background: view.getComputedStyle(element).backgroundColor,
      control: view.getComputedStyle(root).getPropertyValue('--control-h').trim(),
      theme: root.dataset.theme,
      density: root.dataset.density,
      unrelated: root.dataset.unrelated,
      className: root.className,
    };
  });
  const baseline = await sample();
  assert.equal(baseline.theme,'light');
  assert.equal(baseline.density,'standard');
  assert.equal(baseline.control,'28px');
  async function select(axis, current, next) {
    await page.getByRole('button', { name: `Airframe ${axis} ${current}`, exact: true }).click();
    const choice = page.getByRole('listbox', {name: `Airframe ${axis}`, exact: true}).getByText(next, {exact: true});
    await choice.click();
    await page.getByRole('button', { name: `Airframe ${axis} ${next}`, exact: true }).waitFor({timeout: 5000});
    const attribute = axis === 'appearance' ? 'data-theme' : 'data-density';
    await frame.locator(`html[${attribute}="${next}"]`).waitFor({timeout: 5000});
  }
  await select('appearance','light','dark');
  const dark = await sample();
  assert.equal(dark.theme,'dark');
  assert.notEqual(dark.background,baseline.background);
  await select('density','standard','touch');
  const touch = await sample();
  assert.equal(touch.control,'36px');
  assert.equal(touch.background,dark.background);
  await select('appearance','dark','light');
  await select('density','touch','standard');
  const restored = await sample();
  assert.deepEqual(restored,baseline);
  for (const state of [baseline,dark,touch,restored]) {
    assert.equal(state.unrelated,'keep');
    assert.equal(state.className,'unrelated');
  }
  assert.deepEqual(errors,[]);
  console.log(JSON.stringify({baseline,dark,touch,restored,errors},null,2));
} finally { await browser.close(); await new Promise(done => server.close(done)); }

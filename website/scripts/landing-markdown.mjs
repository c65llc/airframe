// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
//
// The landing page (/) as markdown for agents (astro.config.mjs,
// agentMarkdown's generate), from the same content the page renders,
// content/site/landing/index.md, so the two cannot drift: the claim, every
// feature, the app and the workflow, then where to go next.

import { readFileSync } from 'node:fs';
import { parse } from 'yaml';

/** The landing content's frontmatter. */
export function readLanding(file) {
  const source = readFileSync(file, 'utf8');
  const match = source.match(/^---\n([\s\S]*?)\n---/);
  if (!match) throw new Error(`${file}: no frontmatter`);
  return parse(match[1]);
}

const join = (...parts) => parts.filter(Boolean).join(' ');

/** Markdown for the landing page from its content. */
export function landingMarkdown(landing) {
  const { hero, features, app, workflow } = landing;
  const { heading, continuation, ...items } = features;
  const sections = Object.values(items).map((f) => `### ${f.title}\n\n${f.summary}`);
  const appItems = [app.views, app.agent, app.desktop].map((f) => `### ${f.title}\n\n${f.summary}`);
  return [
    '---',
    `title: ${JSON.stringify(landing.title)}`,
    `description: ${JSON.stringify(landing.description)}`,
    '---',
    '',
    `# ${join(hero.heading, hero.continuation, hero.emphasis)}`,
    '',
    landing.description,
    '',
    `## ${join(heading, continuation)}`,
    '',
    sections.join('\n\n'),
    '',
    `## ${join(app.heading, app.continuation)}`,
    '',
    app.summary,
    '',
    appItems.join('\n\n'),
    '',
    `## ${join(workflow.heading, workflow.continuation)}`,
    '',
    workflow.summary,
    '',
    '## Next',
    '',
    '- Start: /start/ (install, a first project, the GitHub Action)',
    '- Download the desktop app: /#download',
    '- Web app: /app/',
    '- Every command and MCP tool: /llms.txt',
    '- Part of UI Jig, with Starboard (https://starboard.uijig.com/) and Gantry (https://gantry.uijig.com/): https://uijig.com/',
    '',
  ].join('\n');
}

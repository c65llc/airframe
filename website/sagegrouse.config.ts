// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { defineConfig, z } from '@sagegrouse/core';

const text = z.string().min(1);
const feature = z.object({ title: text, summary: text });

export const landingLocation = 'content/site';
export const landingSchema = z.object({
  title: text,
  description: text,
  hero: z.object({ heading: text, continuation: text, emphasis: text, diagramAlt: text }),
  features: z.object({
    heading: text,
    continuation: text,
    source: feature,
    checks: feature,
    platforms: feature,
    agents: feature,
    migrate: feature,
    comps: feature,
    palette: feature,
    layers: feature,
    extends: feature,
  }),
  motion: z.object({ heading: text, continuation: text, transitions: feature, springs: feature, reduced: feature }),
  app: z.object({ heading: text, continuation: text, summary: text, shotAlt: text, views: feature, agent: feature, desktop: feature }),
  workflow: z.object({ heading: text, continuation: text, summary: text }),
  agents: z.object({ heading: text, lede: text, prompts: z.array(text).min(1) }),
});

const docsRoot = 'src/content/docs';
const docSchema = z.object({ title: text, description: text.optional() });
const release = z.string().regex(/^v\d+\.\d+\.\d+$/);
const ruleSchema = docSchema.extend({
  severity: z.enum(['error', 'warn']),
  since: release,
  retired: release.optional(),
});

// The docs are generated from repository sources before validation.
export default defineConfig({
  contentRoot: 'content',
  contentTypes: {
    site: { stages: [], location: landingLocation, schema: landingSchema },
    docs: { stages: [], location: docsRoot, schema: docSchema },
    guides: { stages: [], location: `${docsRoot}/guides`, schema: docSchema },
    rules: { stages: [], location: `${docsRoot}/rules`, schema: ruleSchema },
    blog: {
      stages: [],
      location: `${docsRoot}/blog`,
      schema: docSchema.extend({ date: z.union([text, z.date()]).pipe(z.coerce.date()) }),
    },
  },
  adapters: [],
});

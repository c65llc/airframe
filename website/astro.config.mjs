// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
//
// airframe.uijig.com: the landing page (src/pages/index.astro), the docs
// (Starlight, from the repository's docs/ and README by
// scripts/sync-content.sh), the rule pages, the JSON schemas, the blog
// (website/blog/, at /blog/ with its feed), the release history (/releases/
// and its feed) and, under /app/, the PWA.

import { defineConfig } from 'astro/config';
import { fileURLToPath } from 'node:url';

import starlight from '@astrojs/starlight';
import starlightBlog from 'starlight-blog';

import { blogSidebar } from './scripts/blog-sidebar.mjs';
import { keyboardCodeBlocks } from './scripts/keyboard-code.mjs';
import docsSidebar from './src/generated/docs-sidebar.json' with { type: 'json' };

const site = 'https://airframe.uijig.com';
const github = 'https://github.com/c65llc/airframe';

export default defineConfig({
  site,
  trailingSlash: 'always',
  build: {
    // Never inline CSS into <style> tags: every stylesheet ships as a file
    // served from 'self', so the CSP style-src needs no per-build hashes.
    inlineStylesheets: 'never',
  },
  // No asset becomes a data: URL (Vite inlines small ones by default): the
  // CSP's font-src 'self' would refuse a font inlined that way.
  vite: { build: { assetsInlineLimit: 0 } },
  integrations: [
    starlight({
      expressiveCode: { plugins: [keyboardCodeBlocks()] },
      plugins: [
        starlightBlog({
          title: 'Airframe blog',
          navigation: 'none',
          authors: {
            c65: { name: 'C65 LLC', url: 'https://github.com/c65llc' },
          },
        }),
      ],
      title: 'Airframe',
      description: 'Design tokens with structure: a Go CLI for defining, checking and building design tokens from a typed source.',
      logo: { dark: './src/assets/airframe-logo.svg', light: './src/assets/airframe-logo-light.svg', alt: 'Airframe', replacesTitle: true },
      favicon: '/favicon.svg',
      // The default footer and, under it, the C65 credit (src/components/C65Credit.astro).
      components: { Footer: './src/components/Footer.astro' },
      social: [
        { icon: 'github', label: 'GitHub', href: github },
        { icon: 'rss', label: 'RSS feed', href: `${site}/blog/rss.xml` },
      ],
      // Every page is synced from the repository, and sync-content.sh gives
      // each one an editUrl of its own (or none, for the generated pages).
      editLink: { baseUrl: `${github}/edit/main/website/` },
      lastUpdated: false,
      defaultLocale: 'root',
      locales: { root: { label: 'English', lang: 'en' } },
      customCss: [
        '@fontsource-variable/inter/wght.css',
        '@fontsource-variable/jetbrains-mono/wght.css',
        './src/styles/starlight.css',
      ],
      sidebar: [
        // The README's install, quick start and GitHub Action.
        { label: 'Start', items: ['start'] },
        { label: 'Guides', items: docsSidebar.guides },
        { label: 'Rules', collapsed: true, items: docsSidebar.rules },
        { label: 'Reference', items: [{ label: 'Design spec', slug: 'spec' }, 'schemas'] },
        // Every post under website/blog/, newest first.
        { label: 'Blog', items: blogSidebar(fileURLToPath(new URL('./blog/', import.meta.url))) },
        // The release history (src/pages/releases/) is read from GitHub at build time.
        {
          label: 'Project',
          items: [{ label: 'Release history', link: '/releases/' }, { label: 'Web app', link: '/app/' }, 'releasing', 'license'],
        },
      ],
      head: [
        { tag: 'link', attrs: { rel: 'alternate', type: 'application/rss+xml', title: 'Airframe releases', href: `${site}/releases/rss.xml` } },
      ],
    }),
  ],
});

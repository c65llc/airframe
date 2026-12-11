---
id: get-started
title: Get started with Airframe
status: shipped
actors: [visitor]
entry: site.home
---

**Goal:** Find the install instructions or open the web app from the homepage.

```mermaid
flowchart TD
  home["@site.home"] -->|"@site.home#get-started"| start["@site.start"]
  home -->|"@site.home#navigation"| app["@app.open"]
```

## Steps

1. On @site.home, choose @site.home#get-started or Docs in
   @site.home#navigation to open @site.start.
2. To open Airframe in the browser, choose Web app in @site.home#navigation
   to go to @app.open.

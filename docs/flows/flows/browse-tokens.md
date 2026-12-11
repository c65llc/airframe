---
id: browse-tokens
title: Open the example and inspect a token
status: shipped
entry: app.open
---

The example opens on the Tokens view: the sidebar narrows the tables to a
tier's group, and a token opens in the right pane's inspector.

```mermaid
flowchart TD
  start["@app.open"] -->|"@app.open#example"| tokens["@app.tokens"]
  tokens --> tokens
```

## Steps

1. On @app.open, choose @app.open#example.
2. In @app.tokens#groups, choose a tier's group to narrow @app.tokens#table to it.
3. Choose a token's name in @app.tokens#table to show it in @app.tokens#inspector.

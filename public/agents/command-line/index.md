---
title: "The command line for agents"
description: "Install airframe where your agent can run it, and the commands, JSON output and exit codes a coding agent uses to find tokens, add them and check its work."
---

# The command line for agents

Every Airframe skill works through the `airframe` command, so the first
thing an agent needs is the binary on its `PATH`. This page covers installing
it, then the commands an agent uses most, grouped by what it is doing:
finding a token, changing tokens, and checking its work.

## Install it where the agent can run it

Any of these puts `airframe` on your `PATH`:

- **The desktop app.** [Download it](https://airframe.uijig.com/#download)
  and choose **Install Command Line Tools…** in the **Airframe** menu on
  macOS or the **Help** menu on Windows and Linux. Each app update updates
  the command.
- **A release archive** from [GitHub releases](https://github.com/c65llc/airframe/releases),
  checked against its `checksums.txt`; [Start](/start/#install) shows
  how.
- **Go 1.27 or later:**

```text
go install github.com/c65llc/airframe/cmd/airframe@latest
```

Then check it from a new terminal, and from inside your agent:

```bash
airframe version
```

An agent that runs inside an editor sees the editor's `PATH`, so restart the
editor after installing. If the agent still cannot find `airframe`, give it
the full path in its instructions or in the MCP configuration's `command`.

Every command finds the project by walking up from the working directory to
the folder holding `airframe.yaml`. In a monorepo, pass `--root <path>` to
work on a project somewhere else.

## Exit codes

| Code | Means |
| --- | --- |
| `0` | Clean: the command did what it said, and lint found no errors. |
| `1` | Findings or drift: lint found errors, `build --check` or `fmt --check` found stale files, or `find` matched nothing. |
| `2` | Usage or I/O error. |

## Find the token before styling

The `airframe` skill tells the agent never to hard-code a value a token
holds. These commands find the token for a role:

| Command | Gives |
| --- | --- |
| `airframe find <words>` | Tokens ranked by how well their names, descriptions and components match. Exit 1 when nothing matches, which tells the agent the token does not exist yet. |
| `airframe show <token>` | A token's tier, type, description, and value in each mode with its alias chain. |
| `airframe usages <token>` | Every place app code reads the token, directly or through a wrapper. |
| `airframe explain <token>` | The token, and which tiers may read it. |
| `airframe contrast` | Every contrast invariant's ratio in every appearance. |

For example, in the project `airframe init` writes:

```console
$ airframe find danger
airframe find: no token matches "danger"
$ airframe find text
text-body  semantic  fontFamily  var(--font-sans)
text-strong  semantic  fontWeight  var(--font-bold)
accent-ink  semantic  color  var(--accent)
ink  semantic  color  var(--gray-900)
button-ink  component  color  var(--ink)
$ airframe show ink
ink
tier: semantic
component: -
type: color
description: -
values:
  default: var(--gray-900)
    chain: ink → gray-900 → oklch(20% 0.012 250)
  appearance:dark: var(--gray-50)
    chain: ink → gray-50 → oklch(98% 0.004 250)
```

## Change tokens

Tokens live in DTCG JSON under the content directory: primitives (raw
values), semantic tokens (roles such as `ink` or `danger`, which alias
primitives) and component tokens. A mode's values, such as dark, live in a
theme file. The agent edits these files, or uses the MCP server's
`airframe_token_set`, then:

| Command | Does |
| --- | --- |
| `airframe fmt` | Rewrites the config, token, invariant and component files in canonical form. |
| `airframe build` | Writes every platform's generated output (CSS, JSON, Swift, Kotlin and so on). Never edit those by hand. |
| `airframe rename <old> <new>` | Renames a token everywhere: token files, components, invariants and every consumer file, then rebuilds. Add `--dry-run` first. |
| `airframe retire <token>` | Marks a token retired and lists what lint will then report. |

## Check the work

After every edit, the skills run `airframe fmt`, `airframe build` and
`airframe lint --json`, in that order. A finding names its rule, file and
line, and links to the rule's page:

```console
$ airframe lint
design-system/tokens/semantic.tokens.json:146: error contrast-below: danger-on-surface: danger on surface is 2.73:1 at appearance:dark (min 4.5) (danger)
accent-flip  2 checks
…
contrast-below  4 checks
…
```

Every run ends with a tally of what each rule checked. With `--json` the
agent gets the findings alone:

```json
{
  "version": 1,
  "errors": [],
  "warnings": []
}
```

`airframe explain <rule-id>` prints a rule's page (why it exists and how to
fix it), and `airframe diff HEAD` shows how the tokens changed since the last
commit, which is a good summary for a pull request:

```console
$ airframe diff HEAD
HEAD → working tree: 3 added, 0 removed, 0 possibly renamed, 0 changed

added (3):
  danger   color  semantic   #b7191c oklch(50% 0.19 27)
  red-300  color  primitive  #f8a4a1 oklch(80% 0.1 22)
  red-700  color  primitive  #b7191c oklch(50% 0.19 27)
```

In CI, `airframe fmt --check`, `airframe build --check` and `airframe lint`
fail on anything an agent left unformatted, unbuilt or failing.

## Every command

`airframe --help` lists every command and flag, and
[llms.txt](https://airframe.uijig.com/llms.txt) carries the same list with
the MCP tools, for an agent that reads the web.

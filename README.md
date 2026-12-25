[![CI](https://github.com/backstabslash/goccc/actions/workflows/ci.yml/badge.svg)](https://github.com/backstabslash/goccc/actions/workflows/ci.yml)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen)](go.mod)
[![CodeFactor](https://img.shields.io/codefactor/grade/github/backstabslash/goccc)](https://www.codefactor.io/repository/github/backstabslash/goccc)
[![Latest Release](https://img.shields.io/github/v/release/backstabslash/goccc?color=blue)](https://github.com/backstabslash/goccc/releases/latest)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Mentioned in Awesome Claude Code](https://awesome.re/mentioned-badge.svg)](https://github.com/hesreallyhim/awesome-claude-code)

See what Claude Code costs you, live in your statusline and in reports by model, day, project and branch. A single binary with zero dependencies that reads the logs already on your machine.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="demo/demo-dark.gif">
  <img src="demo/demo-light.gif" alt="goccc in a Claude Code session: cost and context climb while Claude works, the statusline changes from plain to powerline to a bear theme, then goccc prints cost and tool reports">
</picture>

## Installation

```bash
brew install backstabslash/tap/goccc                # macOS / Linux
go install github.com/backstabslash/goccc@latest    # anywhere with Go
```

Or download a binary for macOS, Linux or Windows from the [releases page](https://github.com/backstabslash/goccc/releases/latest).

<details>
<summary>Build from source</summary>

```bash
git clone https://github.com/backstabslash/goccc.git && cd goccc
go build -o goccc .     # macOS / Linux
go build -o goccc.exe . # Windows
```

</details>

## Usage

```bash
goccc                         # Everything so far
goccc -days 7 -all            # Last 7 days, by day and project
goccc -monthly                # By month
goccc -project webapp         # One project, by branch
goccc -tools -days 30         # Tools, agents and skills
goccc -json | jq '.summary'   # JSON for scripts
```

<details>
<summary>All flags</summary>

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `-days` | `-d` | `0` | Only show the last N calendar days (0 = all time) |
| `-project` | `-p` | — | Filter by project name (substring, case-insensitive) |
| `-daily` | — | `false` | Show daily breakdown |
| `-monthly` | `-m` | `false` | Show monthly breakdown (mutually exclusive with `-daily`) |
| `-projects` | — | `false` | Show per-project breakdown |
| `-all` | — | `false` | Show all breakdowns (daily + projects) |
| `-top` | `-n` | `0` | Max entries in breakdowns (0 = all) |
| `-tools` | — | `false` | Show tool and skill usage analytics |
| `-json` | — | `false` | Output as JSON |
| `-no-color` | — | `false` | Disable colored output (also respects `NO_COLOR` env) |
| `-base-dir` | — | `~/.claude` | Base directory for Claude Code data (replaces `base_dirs` from the [config](#configuration)) |
| `-utc` | — | `false` | Bucket days by UTC instead of local time (matches Anthropic API reporting) |
| `-session-end` | — | `false` | Session exit hook mode (reads SessionEnd JSON from stdin) |
| `-statusline` | — | `false` | Statusline mode for Claude Code (reads session JSON from stdin) |
| `-pet-state` | — | — | Hook mode: record the [pet](docs/statusline.md#pet) state (`working`, `done`, `idle`) for the session on stdin |
| `-currency-symbol` | — | — | Override currency symbol (requires `-currency-rate`) |
| `-currency-rate` | — | `0` | Override exchange rate from USD (requires `-currency-symbol`) |
| `-guide` | — | — | Print the [statusline guide](docs/statusline.md) and exit |
| `-version` | `-V` | — | Print version and exit |

</details>

## Claude Code Statusline

Add this to `~/.claude/settings.json`:

```json
{
  "statusLine": {
    "type": "command",
    "command": "goccc -statusline"
  }
}
```

You get session cost, today's cost, context use, your 5-hour limit (on subscriptions) and the model. Values turn yellow, then red, as you approach a limit:

```text
💸 $1.23 session · 💰 $5.67 today · 💭 45% ctx · 🔋 94% (1.5/5h) · 🤖 Opus 5.6
```

### Make it yours

Powerline blocks, custom colors, 19 segments and a pet that works while Claude does. The easiest way is to ask Claude Code:

> Read https://github.com/backstabslash/goccc/blob/main/docs/statusline.md and make my statusline pretty.

Or copy a ready-made theme from the [statusline guide](docs/statusline.md), which covers every option.

## Session Exit Hook

Prints what a session cost when you leave it:

```text
💸 $1.87 session (14 reqs, 23m) · 💰 $12.34 today · 🤖 Opus 5.6, Haiku 5.5
```

<details>
<summary>Setup in <code>~/.claude/settings.json</code></summary>

```json
{
  "hooks": {
    "SessionEnd": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "goccc -session-end"
          }
        ]
      }
    ]
  }
}
```

If anything fails it exits silently, so it never blocks Claude Code from closing.

</details>

## Tool & Skill Analytics

`goccc -tools` counts how often each tool, agent and skill ran, how often tools failed, and which skills you never use. It takes the same `-days`, `-project`, `-top` and `-json` flags as the cost report.

<details>
<summary>Example output</summary>

```text
────────────────────────────────────────────────────────────────────────────────
  TOOL BREAKDOWN (3,960 total, 24 unique, 82 sessions)
────────────────────────────────────────────────────────────────────────────────
  Tool                                     Invocations     Errors     Projects
  ────────────────────────────────────────────────────────────────────────────
  Bash                                           1,373       5.1%           12
  Read                                           1,231       4.3%           13
  Edit                                             459       2.4%            9
  ...

────────────────────────────────────────────────────────────────────────────────
  AGENT BREAKDOWN (83 spawned, 5 unique, 33 sessions)
────────────────────────────────────────────────────────────────────────────────
  Agent Type                     Invocations    Avg Time     Total    Projects
  ────────────────────────────────────────────────────────────────────────────
  Explore                                 46      2m 39s     2h 2m           8
  general-purpose                         29       4m 8s        2h           6
  ...

────────────────────────────────────────────────────────────────────────────────
  SKILL BREAKDOWN (32 invocations, 13 unique, 24 sessions, 46 available)
────────────────────────────────────────────────────────────────────────────────
  Skill                                              Invocations      Projects
  ────────────────────────────────────────────────────────────────────────────
  superpowers:brainstorming                                   14             7
  review-diff                                                  1             1
  ...

  ⚠ 37 unused skills (0 invocations):
    update-config, create-prd, ...
```

</details>

## Configuration

Optional, in `~/.goccc.json`:

| Key | Description |
| --- | --- |
| `currency` | [ISO 4217](https://en.wikipedia.org/wiki/ISO_4217) currency code (e.g. `EUR`, `GBP`, `JPY`). Rate auto-fetched and cached 24h |
| `warn_threshold` | Yellow color-coding threshold (default: `$25`, auto-scales with currency; custom values used as-is) |
| `alert_threshold` | Red color-coding threshold (default: `$50`, auto-scales with currency; custom values used as-is) |
| `base_dirs` | Claude Code directories to add up (default: `["~/.claude"]`) |
| `statusline` | Segments, colors and pet, see the [statusline guide](docs/statusline.md) |

Set `"currency": "EUR"` to see local prices. If the exchange rate can't be fetched, goccc uses the last one it saved. For a one-off, pass `-currency-symbol "€" -currency-rate 0.92`. JSON output is always in USD.

If you use several accounts through `CLAUDE_CONFIG_DIR`, list every directory to get one total, including today's cost in the statusline:

```json
{
  "base_dirs": ["~/.claude", "~/.claude-2"]
}
```

For one account, pass `-base-dir ~/.claude-2`.

## Keep Your History

Claude Code deletes logs after 30 days by default, and goccc can only count what's still there. To keep a year, add this to `~/.claude/settings.json`:

```json
{
  "cleanupPeriodDays": 365
}
```

# Statusline guide

How to set up and style the goccc statusline. `goccc -guide` prints this file for the installed version, so a coding agent can read it too.

## Steps

1. Turn it on in `~/.claude/settings.json`:

   ```json
   { "statusLine": { "type": "command", "command": "goccc -statusline" } }
   ```

2. Style it under the `statusline` key of `~/.goccc.json`. Start from a [theme](#themes) or build your own from the [segments](#segments).
3. For the `pet` segment, add its [hooks](#pet) too.
4. Preview it without restarting anything:

   ```bash
   echo '{"session_id":"preview","model":{"id":"claude-opus-5-6"},"cost":{"total_cost_usd":12.4},"context_window":{"used_percentage":61,"context_window_size":1000000},"cwd":"'"$PWD"'"}' | goccc -statusline
   ```

If you are an agent doing this for someone:

- Merge into both files. They may hold hooks, currency and thresholds that must survive.
- Ask whether the terminal is dark or light, and whether it uses a [Nerd Font](https://www.nerdfonts.com/). Without one, arrows and icons show as boxes, so use the plain style.
- Write Nerd Font icons as JSON escapes such as `"\uf07b "`. The raw characters are invisible and easily lost when copied.
- Keep one line under about 80 columns, or split it with `"|"`.
- Unknown segment names and invalid colors are skipped silently, so check the preview. It shows color codes as raw escapes if your tool doesn't render them.

## Themes

All four need a Nerd Font and a truecolor terminal. Paste one into `~/.goccc.json`.

### Tide

For dark terminals.

```json
{
  "statusline": {
    "style": "powerline",
    "segments": ["cap", "session_cost", "ctx_window", "cwd_path", "model", "pet"],
    "segment_options": {
      "cap": { "bg": "#0d2a33" },
      "session_cost": { "emoji": "\uf0d6 ", "label": "" },
      "ctx_window": { "emoji": "\uf1c0 " },
      "cwd_path": { "emoji": "\uf07b " },
      "model": { "emoji": "\udb81\udea9 " },
      "pet": { "bg": "#5cc8c0", "fg": "#0d2a33" }
    },
    "powerline": {
      "palette": ["#13404b", "#184d59", "#1e5a67", "#246876", "#2b7685"],
      "fg": "#dff3f1", "alert_style": "text", "warn_color": "#ffd479", "alert_color": "#ff8f7a"
    }
  }
}
```

### Bear

For dark terminals.

```json
{
  "statusline": {
    "style": "powerline",
    "segments": ["cap", "session_cost", "ctx_window", "cwd_path", "model", "pet"],
    "segment_options": {
      "cap": { "bg": "#2a141f" },
      "session_cost": { "emoji": "\uf0d6 ", "label": "" },
      "ctx_window": { "emoji": "\uf1c0 " },
      "cwd_path": { "emoji": "\uf07b " },
      "model": { "emoji": "\udb81\udea9 " },
      "pet": { "bg": "#97522c", "fg": "#f0e6d2" }
    },
    "powerline": {
      "palette": ["#3a2130", "#462a39", "#533442", "#5c4148", "#694f53"],
      "fg": "#dccfba", "alert_style": "text", "warn_color": "#eaa549", "alert_color": "#ff6a5e"
    },
    "pet": {
      "idle": "ʕ•ᴥ•ʔ", "blink": "ʕ-ᴥ-ʔ", "happy": "ʕ^ᴥ^ʔ", "working": "ʕง•̀ᴥ•́ʔง",
      "spinner": ["⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"]
    }
  }
}
```

### Mint

For light terminals.

```json
{
  "statusline": {
    "style": "powerline",
    "segments": ["cap", "session_cost", "ctx_window", "cwd_path", "model", "pet"],
    "segment_options": {
      "cap": { "bg": "#a9cfc8" },
      "session_cost": { "emoji": "\uf0d6 ", "label": "" },
      "ctx_window": { "emoji": "\uf1c0 " },
      "cwd_path": { "emoji": "\uf07b " },
      "model": { "emoji": "\udb81\udea9 " },
      "pet": { "bg": "#1f7a78", "fg": "#f1faf8" }
    },
    "powerline": {
      "palette": ["#bcdcd6", "#c7e2dd", "#d2e8e4", "#dceeea", "#e4f2ef"],
      "fg": "#17403e", "alert_style": "text", "warn_color": "#9a5b00", "alert_color": "#b3203c"
    }
  }
}
```

### Honey

For light terminals.

```json
{
  "statusline": {
    "style": "powerline",
    "segments": ["cap", "session_cost", "ctx_window", "cwd_path", "model", "pet"],
    "segment_options": {
      "cap": { "bg": "#e0b892" },
      "session_cost": { "emoji": "\uf0d6 ", "label": "" },
      "ctx_window": { "emoji": "\uf1c0 " },
      "cwd_path": { "emoji": "\uf07b " },
      "model": { "emoji": "\udb81\udea9 " },
      "pet": { "bg": "#97522c", "fg": "#f8eedd" }
    },
    "powerline": {
      "palette": ["#e8c6a5", "#edd1b5", "#f1dbc4", "#f4e4d2", "#f7ecdf"],
      "fg": "#4a2c1c", "alert_style": "text", "warn_color": "#9a5b00", "alert_color": "#b0202a"
    },
    "pet": {
      "idle": "ʕ•ᴥ•ʔ", "blink": "ʕ-ᴥ-ʔ", "happy": "ʕ^ᴥ^ʔ", "working": "ʕง•̀ᴥ•́ʔง",
      "spinner": ["⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷"]
    }
  }
}
```

## Segments

`segments` is the ordered list to show. Segments with no data hide themselves, and `"|"` starts a new line.

| Segment | Default | Auto-hides when | Overrides |
| --- | --- | --- | --- |
| `session_cost` | `💸 $X.XX session` | cost is $0 | emoji, label |
| `today_cost` | `💰 $X.XX today` | cost is $0 | emoji, label |
| `ctx` | `💭 XX% ctx` | — | emoji, label |
| `ctx_window` | `💭 XX.X%/1.0M` | — | emoji |
| `model` | `🤖 Model Name` | — | emoji |
| `mcp` | `🔌 N MCPs (...)` | no MCPs detected | emoji, label |
| `branch` | `🌿 branch-name` | no branch | emoji |
| `5h` | `🔋 XX% (X/5h)` | absent (API billing) | emoji |
| `7d` | `🔋 XX% (X/7d)` | absent (API billing) | emoji |
| `tokens` | `📊 XK in / XK out` | both zero | emoji |
| `lines` | `📝 +N -N` | both zero | emoji |
| `duration` | `⏱️ Xm` | zero | emoji |
| `cwd` | `📁 dirname` | empty | emoji |
| `cwd_path` | `📁 ~/repos/app` (`.../b/c` when deep) | empty | emoji |
| `worktree` | `🌳 worktree-name` | not in a linked worktree (submodules don't count) | emoji |
| `version` | `🏷️ X.Y.Z` | empty | emoji |
| `effort` | `🧠 high` (effort level of the latest reply) | no reply yet, or older Claude Code | emoji |
| `pet` | `( •ᴗ•)` kaomoji ([below](#pet)) | — | — |
| `cap` | blank block starting a powerline row | not powerline | — |

`segment_options` changes one segment:

- `emoji` replaces the icon. For `5h` and `7d` it replaces the changing 🔋/🪫.
- `label` replaces the trailing text on the segments marked above, and `""` hides it.
- `bg` and `fg` color the segment's block in powerline style.

`separator` is the text between segments in the plain style (default `" · "`).

Cost turns yellow at `warn_threshold` and red at `alert_threshold`, both top-level keys in `~/.goccc.json`. Context turns yellow at 50% and red at 70%. Rate limits turn yellow at 50% remaining and red at 25%.

A plain two-line example:

```json
{
  "statusline": {
    "segments": ["session_cost", "today_cost", "ctx", "model", "|", "5h", "cwd", "branch"],
    "segment_options": {
      "session_cost": { "emoji": "🤑", "label": "sess" },
      "ctx": { "emoji": "🧠", "label": "context" }
    }
  }
}
```

```text
🤑 $1.23 sess · 💰 $5.67 today · 🧠 45% context · 🤖 Opus 5.6
🔋 94% (1.5/5h) · 📁 my-project · 🌿 feature/auth
```

## Powerline

`"style": "powerline"` draws segments as colored blocks joined by arrows. It falls back to plain when `NO_COLOR` is set. Settings go under `statusline.powerline`:

| Key | Default | Description |
| --- | --- | --- |
| `palette` | five Dracula slates | Block colors, cycled in order |
| `fg` | `"#f8f8f2"` | Text color |
| `alert_style` | `"block"` | Past a threshold: `"block"` recolors the whole block, `"text"` just the value, `"none"` nothing |
| `warn_color` | `"#f1fa8c"` | Yellow-threshold color |
| `alert_color` | `"#ff5555"` | Red-threshold color |
| `arrow` | U+E0B0 | Glyph between blocks of different colors |
| `divider` | `│` | Glyph between merged blocks |

- Blocks take palette colors in order unless they have their own `bg`. Neighbors with the same color merge.
- A custom `palette` drops the built-in `cap` and `pet` colors, so give those two a `bg`.
- `alert_style: "text"` looks calmer than the default `"block"`. Pick warn and alert colors that stay readable on your palette.

## Pet

A kaomoji that works while Claude does, beams when a turn ends and blinks when idle. It needs these hooks and a `refreshInterval` in `~/.claude/settings.json`:

```json
{
  "statusLine": { "type": "command", "command": "goccc -statusline", "refreshInterval": 1 },
  "hooks": {
    "UserPromptSubmit": [{ "hooks": [{ "type": "command", "command": "goccc -pet-state working" }] }],
    "Stop": [{ "hooks": [{ "type": "command", "command": "goccc -pet-state done" }] }],
    "StopFailure": [{ "hooks": [{ "type": "command", "command": "goccc -pet-state idle" }] }],
    "Notification": [{ "matcher": "idle_prompt", "hooks": [{ "type": "command", "command": "goccc -pet-state idle" }] }]
  }
}
```

Esc before Claude's first reply leaves no trace, so the pet looks busy until the next prompt or the idle notification a minute later.

Change its faces and timing in `~/.goccc.json` (defaults shown; `0` or `[]` turns a feature off):

```json
{
  "statusline": {
    "pet": {
      "idle": "( •ᴗ•)", "blink": "( -ᴗ-)", "happy": "( ^ᴗ^)", "working": "( •̀ᴗ•́)",
      "spinner": ["◐", "◓", "◑", "◒"],
      "blink_every": 4, "happy_seconds": 3
    }
  }
}
```

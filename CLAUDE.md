# goccc

CLI that parses Claude Code's JSONL logs from `~/.claude/projects/` and calculates API costs by model, day, project and branch. Also a Claude Code statusline. Go, stdlib only, all in `package main` with one concern per file.

## Commands

```bash
make check              # vet, fmt, tests, lint, complexity: run before every commit
go run . -days 7 -all   # try it on your own logs
make demo               # re-render the README GIFs after changing output or themes
```

## Log format

Sessions are `<project-slug>/<uuid>.jsonl`. Subagents are in `<uuid>/subagents/agent-<id>.jsonl`, workflow agents deeper in `<uuid>/subagents/workflows/wf_*/`.

- Only `type: "assistant"` entries carry `message.model` and `message.usage`
- One API call writes several entries with the same `requestId`: keep the last one in file order, don't compare `output_tokens`
- `output_tokens` already includes thinking
- `cache_creation` splits the 5m/1h tiers; `cache_creation_input_tokens` is the flat total, used only for older logs
- Skip `model: "<synthetic>"`, a rate-limit placeholder

## Pricing

All pricing lives in `pricing.json`. A new model or price is an edit there, never in Go.

- Lookup order: exact model ID, longest family prefix, then the default
- Omitted cache prices derive from the input price. Fable / Mythos 5.1 and 5.2 read cache at 0.025x instead of 0.1x, so set their `cache_read` explicitly
- A `schedule` entry is a diff over the base price from midnight UTC on `from`, whatever `-utc` says. Omitted input, output and long-context prices inherit the base; omitted cache prices derive from the entry's own input
- Fast mode is priced from `fast_models` and bucketed under a `:fast` model suffix, stripped for display
- `inference_geo: "us"` multiplies token cost, not searches. `service_tier` is deliberately not priced
- `usage.iterations`: take the max of the top level and the sum, since the top level may only report the last pass
- Display names come from the model ID. `display_names` is only for old releases: keep it, don't extend it
- Nothing waits on the network: pricing refreshes in a detached process, at most once per 15 minutes even when it fails

## Statusline and hooks

- They must never break Claude Code: MCP detection returns empty on error, and hooks exit silently
- `-session-end` writes to `/dev/tty` because Claude Code captures stderr
- Powerline alerts are read from the plain style's red/yellow codes, so new segments should color values the plain way
- Session state goes in the user cache dir, never shared `/tmp`
- Interrupts fire no hook, so the pet checks the transcript tail
- `docs/statusline.md` is embedded and printed by `goccc -guide`. Document new segments and options there, not in the README

## Rules

- Bucket days with `parseLocation` (local time, or UTC with `-utc`), never a hardcoded zone
- JSON output is always in USD
- Report errors with `fmt.Fprintf(os.Stderr, ...)` and `os.Exit(1)`, not `log.Fatal` or `panic`
- No JSON tags on `Bucket`: `printJSON` defines its own output structs

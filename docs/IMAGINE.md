# Imagine

Describe an app, and it gets built as you use it. Inspired by Anthropic's "Imagine with Claude"
preview.

## How it behaves
- You describe an app. Only the first screen is built.
- Buttons for screens that do not exist yet are dashed. Pressing one builds it, and it is kept.
- Each build also suggests the next few screens, so the app grows as you explore.
- Every screen has "Change this screen".
- A made app becomes a tile.

## How it is built
- The agent core is [`nova`](https://github.com/AutumnsGrove/nova), used as a Go library inside the
  server. Its `examples/embed` shows the shape.
- Model: DeepSeek V4.1 Flash through OpenRouter. On 2026-12-28 the newest dated slug was
  `deepseek/deepseek-v4.1-flash-1214` ($0.02 in, $0.10 out per million tokens). Check again when
  building. A screen was guessed, not measured, at about 0.05 cents.
- The agent gets few tools: write, read and check files in that one app's folder. No shell, no other
  files.

## Safety
- Made apps run in a sandboxed frame with no network access, and reach files and settings only through
  the SDK, with what you grant.
- A spending cap per build and per day.
- Building requires your Tailscale identity, so nobody else on the tailnet spends money.

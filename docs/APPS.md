# Apps

## Browser
- Tabs, back, forward, reload and an address.
- Homelab apps allow this desktop's origin to frame them. No header-stripping proxy.
- "Try any website": if a site refuses framing, say so and offer to open it in a new tab.
- HTTP-only apps need HTTPS first. Vaultwarden opens in a real tab.

### Framing today
From reading the code on 2026-12-27, not from running the apps: Meridian, Warbler, Sepia, Glimmer,
Harbor, Ink and Pixelsort refuse framing; Ivy allows only itself. No block found in Polaris or Cinnabar.

## Made for desktop
In this repo, under `apps/`: files, editor, pretend terminal, paint and toys, settings, search, games.
Files live in a sandboxed folder on the server.

## Inky Letters (`ink`)
Both ways:

1. **The whole app** has its own tile and runs framed. Change in `ink`: allow this origin, and only
   this origin, in `frame-ancestors`.
2. **The editor borrows its writing surface** (CodeMirror 6 live preview) for desktop's own files.
   Change in `ink`: split the editor into a shared package pinned by commit, like `shared-shell`. It
   leans on a few helpers for links, footnotes and attachments, which come along or become plug-in
   points.

Desktop never keeps a copy of the notes. Imagine apps must have no way to reach them.

## SDK
One interface, `@desktop/sdk`: bespoke apps call it directly, framed apps call it over `postMessage`.
Messages are checked for their origin, and an app gets only what its config grants. Today it is types
only (title, notify, pick and save files, settings). Live tiles and in-app back on the phone need
apps to report through it.

## Reuse
Make it once: the SDK, `@desktop/ui`, `@desktop/core` (no Svelte). No homelab-specific knowledge in
code; app names, URLs and ports come from config.

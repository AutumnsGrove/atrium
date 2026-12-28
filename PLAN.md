# Plan

## Intake
- Name: desktop (working name)
- One sentence: a toy desktop in the browser where Autumn runs her homelab apps and small apps made for it.
- Homelab doc: homelab/docs/desktop.md (not written yet)
- Port: 8903 (next free on 2026-12-27; not yet reserved in the homelab README)
- Backend: Go
- Frontend: SvelteKit
- Data: files and settings saved from the apps, in ./data. No database yet; decide with the files slice.
- Backup: open. Needed before real files live here (R2 bucket of its own, sheet 8.5).
- Exposure: loopback + tailscale serve
- Identity lock: Host + Origin only. Open: require Tailscale-User-Login once files are stored.
- Outbound calls: one, later: checking whether a site the user typed allows framing. It must refuse
  private, loopback and tailnet addresses, including after redirects.
- Secrets: none
- Models/providers: none
- Irreversible actions in the UI: deleting or overwriting a file confirms first
- Limits: request timeouts 30 s (set). File size, page size and mem_limit: open.
- Mockups: none yet
- Meridian: everyday, build stamp, restart/stop/start/update
- Installable app: yes. Worker is in; manifest and icons are not (they need the final name).
- Post-boot check: check_docker_health + check_http http://localhost:8903/healthz
- Cloudflare Worker: no
- Licence: MIT

## What it is
- Desktop and phone layouts, both first class. Its own look, picked from mockups.
- A browser-in-browser that may try any website, with a fallback card for those that refuse framing.
- Bespoke apps: files, editor, pretend terminal, toys. External apps stay in their own repos.
- An SDK: one interface, called directly by bespoke apps and over messages by framed ones.

## Framing (from reading the code on 2026-12-27, not from running the apps)
Meridian, Warbler, Sepia, Glimmer, Harbor, Ink and Pixelsort refuse framing; Ivy allows only itself.
No block found in Polaris or Cinnabar. Each app will allow this desktop's origin. HTTP-only apps
need HTTPS first. Vaultwarden opens in a real tab.

## Status
| Slice | State |
|---|---|
| 0 Skeleton and rules | done |
| Mockups | next |
| Shell (windows, phone) | |
| Browser, with two or three real apps (first version) | |
| 1 A way in: Dockerfile, compose, install | before first deploy |
| 2 Update handshake and image publishing | before first deploy |
| 3 Data layer, with the files app | |
| 4 Meridian and homelab, 5 Backups | |
| Editor, terminal, toys | |

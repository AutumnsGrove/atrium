# Plan

`desktop` (working name) is a toy desktop that runs in the browser: tiles, a browser that runs the
homelab apps, small apps made for it, games, and later apps made on request.

It is a toy. Choose the fun, simple thing.

| Document | What is in it |
|---|---|
| [docs/DESIGN.md](docs/DESIGN.md) | The look, the screens, desktop and phone behaviour |
| [docs/APPS.md](docs/APPS.md) | The browser, the bespoke apps, the SDK, Inky Letters |
| [docs/IMAGINE.md](docs/IMAGINE.md) | Apps built as you click around |
| [docs/GAMES.md](docs/GAMES.md) | The games and the shared game kit |
| [docs/IDEAS.md](docs/IDEAS.md) | Not planned yet, including the hexagon game |
| [docs/DECISIONS.md](docs/DECISIONS.md) | What was settled, and when |
| [mockups/](mockups/) | The screens. This is the UI spec |

## Order of work

| # | Slice | State |
|---|---|---|
| 0 | Skeleton and rules | done |
| 1 | Mockups | done, open to changes |
| 2 | Shell: Start screen, snapped apps, phone bar | next |
| 3 | Browser, with two or three real apps (the first version) | |
| 4 | A way in: Dockerfile, compose, install | before first deploy |
| 5 | Update handshake and image publishing | before first deploy |
| 6 | Data layer, with Files | |
| 7 | Meridian tile and homelab doc, backups | before real files live here |
| 8 | Editor, Inky Letters, terminal, paint, settings, search | |
| 9 | SDK for framed apps: live tiles, in-app back | |
| 10 | Games | |
| 11 | Imagine | last: needs the shell, files and SDK |

Games depend only on the shell and on saving, so they can move earlier if wanted.

## Intake

- Name: desktop (working name)
- One sentence: a toy desktop that runs in the browser: tiles, a browser that runs the homelab apps,
  small apps made for it and games.
- Homelab doc: `homelab/docs/desktop.md`
- Port: 8903 (reserved 2026-12-28, verified free on the potato; Meridian
  [#71](https://github.com/AutumnsGrove/Meridian/issues/71))
- Backend: Go. Frontend: SvelteKit
- Data: files, settings and game saves in `./data`. Database or not: decide with slice 6
- Backup: open. Needed before real files live here (an R2 bucket of its own, sheet 8.5)
- Exposure: loopback + `tailscale serve`
- Identity lock: Host + Origin. Require `Tailscale-User-Login` for files and for Imagine
- Outbound calls: the framing check (slice 3) and OpenRouter (slice 11). The framing check refuses
  private, loopback and tailnet addresses, including after redirects
- Secrets: none until Imagine, then one OpenRouter key
- Models/providers: none of its own; Imagine (slice 11) uses DeepSeek V4.1 Flash through OpenRouter.
  The framing check (slice 3) is plain Go and calls no model
- Irreversible actions in the UI: deleting or overwriting a file confirms first
- Limits: request timeouts 30 s (set). File size, page size, `mem_limit`, spending caps: open
- Mockups: `mockups/`, chosen 2026-12-28 (set D, Imagine and the games)
- Meridian: everyday, build stamp, restart/stop/start/update
- Installable app: yes. The worker is in; manifest and icons wait for the final name
- Post-boot check: `check_docker_health` + `check_http http://localhost:8903/healthz`
- Cloudflare Worker: no
- Licence: MIT

## Open questions

- A final name.
- Phone targets: Sudoku squares and word keys are under 44px, because nine or ten must fit across.
- How long a screen takes to build with the chosen model (not measured).
- What a light mode looks like (Settings offers it; no screens are drawn).
- Not drawn yet: first run, empty and error states, notifications.

## Waiting on Autumn

- Add the pi-review repo secrets (`PI_REVIEW_API_KEY` and the app credentials), so the reviewer
  check can run.

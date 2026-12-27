# desktop

A toy operating system in the browser. Working name. So far this is the skeleton: a Go binary that
serves an embedded SvelteKit page and `/healthz`.

## Run it
    make build
    ./bin/desktop            # http://127.0.0.1:8903

`DESKTOP_ADDR` changes the address. `DESKTOP_ALLOWED_HOSTS` adds names besides loopback,
comma separated.

## Layout
| Path | What |
|---|---|
| `cmd/`, `internal/` | the Go server |
| `web/` | the SvelteKit shell |
| `packages/sdk`, `core`, `ui` | what apps talk to, window logic, shared components |
| `apps/` | bespoke apps |

## Check it
    make check
Needs Go, Node, pnpm and golangci-lint. MIT licence.

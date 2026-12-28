# Atrium

A toy operating system in the browser. So far this is the skeleton: a Go binary that
serves an embedded SvelteKit page and `/healthz`.

## Run it
    make build
    ./bin/atrium            # http://127.0.0.1:8903

`ATRIUM_ADDR` changes the address. `ATRIUM_ALLOWED_HOSTS` adds names besides loopback,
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

# Notes for agents

`desktop` is a toy web "operating system": windows, a browser that runs homelab apps, and small
bespoke apps. The house standard is `homelab/docs/project-start.md`; this file adds what is specific
here and wins over `AGENTS.md` if they disagree.

## Start here, in this order
`PLAN.md`, `mockups/` and the docs it lists, then `docs/STANDARDS.md`, `docs/TESTING.md`, `docs/CI.md`.

## Hard constraints
- No homelab-specific knowledge in code. App names, URLs and ports come from config.
- Apps import `@desktop/sdk` and `@desktop/ui`, never the shell or the core. `@desktop/core` has no
  Svelte. `internal/invariants` enforces both.
- A framed page is untrusted. A message from it is checked for its origin and may only use what that
  app's config grants.
- No accounts. The tailnet is the boundary; keep the Host and Origin guards.
- Never cache `/api` or `/healthz`. The worker is `@autumnsgrove/shell`, never hand-written.
- Public repo: synthetic data only, and no real hostnames, logins or secrets.
- Autumn is she/her, in docs, commits, comments and summaries.
- UI copy: no em dashes, no emoji, second person, present tense, plain words.
- Commit as `Autumn Brown <autumn@grove.place>`.
- **Commit often, very often**, including while planning. One commit, one idea; never squash or rewrite planning history.

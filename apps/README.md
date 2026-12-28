# Bespoke apps

One folder per app (files, editor, terminal, toys). An app imports `@atrium/sdk` and
`@atrium/ui`, never the shell or the core. `internal/invariants` enforces this.

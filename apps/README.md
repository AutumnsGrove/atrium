# Bespoke apps

One folder per app (files, editor, terminal, toys). An app imports `@desktop/sdk` and
`@desktop/ui`, never the shell or the core. `internal/invariants` enforces this.

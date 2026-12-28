# CI

`ci.yml` runs on pushes to `main` and on pull requests: `go`, `web`, `guard`. `pi-review.yml` reviews
pull requests and needs the `OPENCODE_API_KEY` secret.

Not there yet, against the house sheet: `e2e`, `coverage`, `drift`, image publishing. `codeql` and
`deps` are left out while the repo is private, since GitHub charges for them on private repos.

# Testing

Test first, three routes (happy, bad, sad). No sleeping, no network beyond `httptest`. `-race -shuffle=on`.

| Layer | Where |
|---|---|
| Server | `internal/server`, `cmd/desktop` |
| Architecture rules | `internal/invariants` |
| Frontend logic | Vitest |
| Browser | Playwright with axe: arrives with the shell slice |
| Fuzz | every parser and validator: arrives with the first parser |

Coverage floors: set when the files and framing-check packages exist.

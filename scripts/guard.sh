#!/usr/bin/env bash
# The repo's own rules that no linter knows.
set -euo pipefail
fail() { printf 'guard: FAIL %s\n' "$*" >&2; exit 1; }

# Only the placeholder may be committed under the embed directory.
tracked="$(git ls-files -- internal/webui/dist)"
[ "$tracked" = "internal/webui/dist/.gitkeep" ] || [ -z "$tracked" ] || fail "built files under internal/webui/dist"
[ -f internal/webui/dist/.gitkeep ] || fail "internal/webui/dist/.gitkeep is missing"

# Actions are pinned by full commit SHA. The house reviewer workflow is the one generated exception.
unpinned="$(grep -rhE '^\s*(-\s*)?uses:' .github/workflows | grep -vE '@[0-9a-f]{40}|pi-review-reusable\.yml@main' || true)"
[ -z "$unpinned" ] || fail "unpinned action: $unpinned"

echo "guard: ok"

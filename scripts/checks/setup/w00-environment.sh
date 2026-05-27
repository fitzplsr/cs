#!/usr/bin/env bash
set -euo pipefail

report="workspace/setup/w00-environment/environment.md"
note="vault/04_Knowledge_Base/How I learn CS.md"

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

[[ -f "$report" ]] || fail "missing $report"
[[ -f "$note" ]] || fail "missing $note"

for heading in "## OS" "## Git" "## Tools" "## Notes"; do
  grep -Fq "$heading" "$report" || fail "$report must contain '$heading'"
done

grep -Eiq 'git|commit|branch' "$note" || fail "$note should mention how Git/progress notes will be used"

echo "environment report check passed"

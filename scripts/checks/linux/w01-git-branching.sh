#!/usr/bin/env bash
set -euo pipefail

report="git-exercise.md"

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

[[ -f "$report" ]] || fail "missing $report"

for term in "working tree" "index" "commit" "branch" "merge"; do
  grep -Eiq "$term" "$report" || fail "$report must mention '$term'"
done

grep -Eiq 'git status|git diff' "$report" || fail "$report should mention git status or git diff"

echo "git branching exercise check passed"

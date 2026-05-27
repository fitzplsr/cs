#!/usr/bin/env bash
set -euo pipefail

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

[[ $# -ge 1 ]] || fail "usage: markdown-evidence.sh <file> [required-term ...]"

file="$1"
shift

[[ -f "$file" ]] || fail "missing $file"
[[ -s "$file" ]] || fail "$file is empty"

for term in "$@"; do
  grep -Eiq "$term" "$file" || fail "$file must mention '$term'"
done

echo "markdown evidence check passed: $file"

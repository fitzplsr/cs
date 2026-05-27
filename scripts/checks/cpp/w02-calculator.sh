#!/usr/bin/env bash
set -euo pipefail

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

workdir="${1:-workspace/cpp/w02-calculator}"
source_file="$workdir/main.cpp"

[[ -f "$source_file" ]] || fail "missing $source_file"

compiler="${CXX:-g++}"
command -v "$compiler" >/dev/null 2>&1 || fail "missing C++ compiler: $compiler"

tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT

binary="$tmpdir/calculator"
"$compiler" -std=c++17 -Wall -Wextra -Wpedantic -Werror -fsanitize=address,undefined -g "$source_file" -o "$binary"

run_case() {
  local input="$1"
  local expected="$2"
  local label="$3"
  local output

  output="$(printf '%s\n' "$input" | "$binary" 2>"$tmpdir/$label.err")" || {
    cat "$tmpdir/$label.err" >&2
    fail "calculator returned non-zero for valid input '$input'"
  }

  grep -Eq "(^|[^0-9.-])${expected}([^0-9.]|$)" <<<"$output" || {
    echo "stdout: $output" >&2
    cat "$tmpdir/$label.err" >&2
    fail "expected result $expected for input '$input'"
  }
}

run_case "6 + 3" "9" "add"
run_case "7 - 2" "5" "sub"
run_case "4 * 5" "20" "mul"
run_case "8 / 2" "4" "div"
run_case "7 / 2" "3.5" "fraction"

set +e
printf '8 / 0\n' | "$binary" >"$tmpdir/zero.out" 2>"$tmpdir/zero.err"
zero_status=$?
set -e

zero_combined="$(cat "$tmpdir/zero.out" "$tmpdir/zero.err")"
grep -Eiq "(division by zero|divide by zero|zero|ноль|делени)" <<<"$zero_combined" || {
  echo "stdout/stderr: $zero_combined" >&2
  fail "division by zero must produce a clear diagnostic"
}

if [[ "$zero_status" -eq 0 ]]; then
  grep -Eiq "(error|division|zero|ноль|делени)" <<<"$zero_combined" || fail "division by zero must not look like a normal successful result"
fi

echo "calculator check passed"

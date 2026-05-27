#!/usr/bin/env bash
set -euo pipefail

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

[[ -f analyze.sh ]] || fail "missing analyze.sh"
[[ -x analyze.sh ]] || fail "analyze.sh must be executable: chmod +x analyze.sh"

tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT
sample="$tmpdir/sample"

mkdir -p "$sample/src/nested" "$sample/docs"
printf 'hello\n' > "$sample/src/main.cpp"
printf 'one two three\n' > "$sample/src/nested/data.txt"
printf 'markdown file with more content\n' > "$sample/docs/notes.md"
printf 'no extension here\n' > "$sample/README"

if ./analyze.sh "$sample" > "$tmpdir/out.txt" 2> "$tmpdir/err.txt"; then
  :
else
  cat "$tmpdir/err.txt" >&2
  fail "analyze.sh returned non-zero for a valid directory"
fi

grep -Eq '^files_total:[[:space:]]*4$' "$tmpdir/out.txt" || fail "expected files_total: 4"
grep -Eq '^dirs_total:[[:space:]]*3$' "$tmpdir/out.txt" || fail "expected dirs_total: 3"
grep -Eq '^largest_file:[[:space:]]*docs/notes\.md$' "$tmpdir/out.txt" || fail "expected largest_file: docs/notes.md"
grep -Eq '^extensions:[[:space:]]*(\[no_ext\]=1,cpp=1,md=1,txt=1|cpp=1,md=1,txt=1,\[no_ext\]=1)$' "$tmpdir/out.txt" || fail "unexpected extensions summary"

if ./analyze.sh "$sample/missing" > "$tmpdir/missing-out.txt" 2> "$tmpdir/missing-err.txt"; then
  fail "analyze.sh must fail for a missing directory"
fi

echo "directory analyzer check passed"

#!/usr/bin/env bash
set -euo pipefail

repo="repo"

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

[[ -d "$repo/.git" ]] || fail "missing git repository at $repo"
git -C "$repo" rev-parse --is-inside-work-tree >/dev/null 2>&1 || fail "$repo is not a git work tree"

current_branch="$(git -C "$repo" branch --show-current)"
[[ "$current_branch" == "main" || "$current_branch" == "master" ]] || fail "current branch must be main or master, got '$current_branch'"

git -C "$repo" show-ref --verify --quiet refs/heads/feature/git-notes || fail "missing feature/git-notes branch"
git -C "$repo" merge-base --is-ancestor feature/git-notes HEAD || fail "feature/git-notes is not merged into $current_branch"

merge_commit="$(git -C "$repo" log --merges --format=%H -n 1)"
[[ -n "$merge_commit" ]] || fail "missing merge commit; use git merge --no-ff feature/git-notes"

commit_count="$(git -C "$repo" rev-list --count HEAD)"
[[ "$commit_count" -ge 4 ]] || fail "expected at least 4 commits including merge, got $commit_count"

for path in notes.md release.md; do
  git -C "$repo" ls-files --error-unmatch "$path" >/dev/null 2>&1 || fail "$path must be tracked by git"
  [[ -s "$repo/$path" ]] || fail "$path must not be empty"
done

status="$(git -C "$repo" status --porcelain)"
[[ -z "$status" ]] || fail "working tree must be clean; git status --porcelain returned: $status"

echo "git branching repository check passed"

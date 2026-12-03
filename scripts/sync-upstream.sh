#!/usr/bin/env bash
# Merges upstream/main into the feature branch, and the feature branch into main
# (see FORK.md). frontend/dist is built again after each merge, so conflicts in
# it do not matter; any other stops the script. Pushes nothing.
set -euo pipefail

feature=trusted-proxy-oauth

merge() { # <branch> <ref>
  git switch "$1"
  if git merge-base --is-ancestor "$2" HEAD; then
    echo "$1 already has $2."
    return
  fi
  git merge --no-ff --no-commit "$2" || true
  if ! git rev-parse -q --verify MERGE_HEAD >/dev/null; then
    echo "The merge of $2 into $1 did not start." >&2
    exit 1
  fi
  conflicts=$(git diff --name-only --diff-filter=U -- . ':!frontend/dist')
  if [ -n "$conflicts" ]; then
    printf 'Conflicts on %s:\n%s\n\n' "$1" "$conflicts" >&2
    echo "Resolve them, build frontend/dist again, commit, switch to main and run this again." >&2
    exit 1
  fi
  (cd frontend && npm ci && npm run build)
  git add -A frontend/dist
  CGO_ENABLED=0 go build -o /dev/null ./cmd/alps
  git commit --no-edit
}

# In a function, as switching branches takes this file away while it runs.
main() {
  cd "$(git rev-parse --show-toplevel)"
  if [ -n "$(git status --porcelain)" ]; then
    echo "The working tree has changes." >&2
    exit 1
  fi
  git fetch upstream main
  git fetch origin main "$feature"
  for branch in "$feature" main; do
    git switch "$branch"
    git merge --ff-only "origin/$branch"
  done
  merge "$feature" upstream/main
  merge main "$feature"
  echo "Done. Review, then: git push origin $feature main"
  exit
}
main

#!/usr/bin/env bash
# Usage: release-tag.sh <version> <commit>
# Tags <commit> with <version> and pushes the tag. Refuses a bad version, a commit on which CI has not
# passed (push to main) and a tag on another commit. A tag already on <commit> is reused (a rerun).
# Needs GH_TOKEN and GITHUB_REPOSITORY, as in GitHub Actions.
set -euo pipefail

version=$1
sha=$2

if [[ ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+-sso\.[0-9]+$ ]]; then
  echo "::error::Version must look like v1.2.0-sso.1, not '${version}'."
  exit 1
fi

# Filtered here, not by the API: its head_sha, event and status filters can miss a finished run for a while.
passed=$(gh api "repos/${GITHUB_REPOSITORY}/actions/workflows/build.yml/runs?per_page=100" |
  jq --arg sha "$sha" '[.workflow_runs[] | select(.head_sha == $sha and .event == "push" and .head_branch == "main"
    and .status == "completed" and .conclusion == "success")] | length')
if [ "$passed" -eq 0 ]; then
  echo "::error::CI has not passed on ${sha} (push to main)."
  exit 1
fi

if existing=$(git rev-parse -q --verify "refs/tags/${version}^{commit}"); then
  if [ "$existing" != "$sha" ]; then
    echo "::error::Tag ${version} already exists on ${existing}."
    exit 1
  fi
  echo "Tag ${version} already points at ${sha}."
  exit 0
fi

git -c user.name='github-actions[bot]' \
  -c user.email='41898282+github-actions[bot]@users.noreply.github.com' \
  tag -a "$version" -m "Alps ${version}" "$sha"
git push origin "refs/tags/${version}"

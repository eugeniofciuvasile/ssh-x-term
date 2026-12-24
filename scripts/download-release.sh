#!/usr/bin/env bash
# Run in a clean release workspace with GH_TOKEN set by the job.
set -euo pipefail
repo=${GITHUB_REPOSITORY:?Missing repository}
tag=${1:?Expected release tag}
shift
[[ $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ && $# -gt 0 ]] || exit 2
commit=$(gh api "repos/$repo/commits/$tag" --jq .sha)
patterns=(--pattern SHA256SUMS)
for asset in "$@"; do patterns+=(--pattern "$asset"); done
gh release download "$tag" -R "$repo" "${patterns[@]}"
bash "$(dirname "$0")/verify-release.sh" "$repo" "$commit" "$@"

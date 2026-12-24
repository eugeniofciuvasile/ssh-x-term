#!/usr/bin/env bash
# Authenticate a release manifest against the expected repository and commit.
# Call from a fresh directory containing SHA256SUMS and the desired asset(s).
set -euo pipefail
repo=${1:?Expected owner/repository}
commit=${2:?Expected source commit}
shift 2
[[ $commit =~ ^[0-9a-f]{40}$ && $# -gt 0 ]] || exit 2
gh attestation verify SHA256SUMS -R "$repo" \
    --signer-workflow "$repo/.github/workflows/go.yml" --source-digest "$commit"
for asset in "$@"; do
    case "$asset" in
        ssh-x-term-linux-amd64|ssh-x-term-linux-arm64) ;;
        ssh-x-term-darwin-amd64|ssh-x-term-darwin-arm64) ;;
        ssh-x-term-windows-amd64.exe) ;;
        *) echo "Unsupported release asset" >&2; exit 2 ;;
    esac
    line=$(awk -v file="$asset" '$2 == file {print}' SHA256SUMS)
    [[ -n $line && $line != *$'\n'* ]] || exit 1
    printf '%s\n' "$line" | sha256sum --strict --check -
done

#!/usr/bin/env bash
# Scan source and the actual release executables, including their Go runtimes.
set -euo pipefail
out=${1:?Usage: scan-release.sh ASSET_DIRECTORY}
tools=$(mktemp -d)
trap 'rm -rf -- "$tools"' EXIT
GOBIN="$tools" go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
scanner="$tools/govulncheck"
"$scanner" -version
"$scanner" ./...
for target in linux-amd64 linux-arm64 darwin-amd64 darwin-arm64 windows-amd64.exe; do
    binary="$out/ssh-x-term-$target"
    echo "Scanning $binary"
    "$scanner" -mode=binary "$binary"
done

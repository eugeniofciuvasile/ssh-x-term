#!/usr/bin/env bash
# Run from a checkout using Git Bash or Linux with PowerShell 7.
set -euo pipefail
cd "$(dirname "$0")/.."
version=${1:-3.0.0}
binary=${2:-dist/ssh-x-term-windows-amd64.exe}
target=${3:-dist/chocolatey-$version}
if [[ ! -s $binary ]]; then
    echo "Expected the verified Windows binary at $binary" >&2
    exit 1
fi
pwsh -NoProfile -File scripts/prepare-chocolatey.ps1 \
    -Version "$version" -Binary "$binary" -Destination "$target"
printf 'Staged %s. Run choco pack ssh-x-term.nuspec in that directory on Windows.\n' "$target"

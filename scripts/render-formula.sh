#!/usr/bin/env bash
# Render the tap formula using the four binaries from the verified release.
set -euo pipefail
version=${1:?Expected release version}
assets=${2:-.}
[[ $version =~ ^3\.[0-9]+\.[0-9]+$ ]] || exit 2
args=(-e "s/VERSION_PLACEHOLDER/$version/g" -e "s/TAG_PLACEHOLDER/v$version/g")
for platform in darwin-amd64 darwin-arm64 linux-amd64 linux-arm64; do
    file="$assets/ssh-x-term-$platform"
    test -s "$file"
    key=$(printf '%s' "$platform" | tr '[:lower:]-' '[:upper:]_')
    digest=$(sha256sum "$file" | cut -d' ' -f1)
    args+=(-e "s/${key}_SHA/$digest/g")
done
sed "${args[@]}" .github/homebrew-formula.rb.template

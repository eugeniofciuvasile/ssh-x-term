#!/usr/bin/env bash
# Build the same asset set locally and in CI. Never reuse an output directory.
set -euo pipefail
version=${1:?Usage: build-release.sh v3.X.Y OUTPUT_DIRECTORY}
out=${2:?Choose a new output directory}
if [[ ! $version =~ ^v3\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
    echo "Expected v3.X.Y" >&2
    exit 2
fi
mkdir -p -- "$(dirname -- "$out")"
mkdir -- "$out"
stamp=$(git show -s --format=%ct HEAD)
date_utc=$(date -u -d "@$stamp" +%Y-%m-%dT%H:%M:%SZ)
flags="-s -w -X main.Version=$version -X main.BuildDate=$date_utc"
for target in linux-amd64 windows-amd64 darwin-amd64 linux-arm64 darwin-arm64; do
    suffix=""
    if [[ $target == windows-* ]]; then suffix=.exe; fi
    CGO_ENABLED=0 GOOS=${target%-*} GOARCH=${target#*-} \
        go build -mod=readonly -trimpath -buildvcs=false -ldflags "$flags" \
        -o "$out/ssh-x-term-$target$suffix" ./cmd/sxt
done
(
    cd "$out"
    sha256sum ssh-x-term-* > SHA256SUMS
    sha256sum --strict --check SHA256SUMS
)

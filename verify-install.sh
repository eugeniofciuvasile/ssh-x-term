#!/usr/bin/env bash
# Check the actual command on PATH, regardless of which channel installed it.
set -euo pipefail

if ! binary=$(command -v sxt); then
    cat >&2 <<'GUIDE'
sxt is missing from PATH. Choose an installation method for your platform.

  npm install -g ssh-x-term
  brew install eugeniofciuvasile/tap/ssh-x-term
  choco install ssh-x-term
  go install github.com/eugeniofciuvasile/ssh-x-term/v3/cmd/sxt@latest

See https://github.com/eugeniofciuvasile/ssh-x-term#installation
GUIDE
    exit 1
fi

version=$("$binary" -v)
printf 'Executable  %s\nVersion     %s\n' "$binary" "$version"
if [[ $version != "ssh-x-term version "* ]]; then
    echo "Unexpected version response from sxt" >&2
    exit 1
fi
"$binary" -h >/dev/null

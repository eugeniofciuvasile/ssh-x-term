#!/usr/bin/env bash
# Exercise real Linux providers with a fresh display, bus and disposable home.
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
work=$(mktemp -d /tmp/sxt-desktop.XXXXXXXX)
trap 'rm -rf -- "$work"' EXIT
mkdir "$work"/{config,data,cache,run,tmp}
touch "$work/Xauthority"
go test -c -tags=sxtpilot -o "$work/ui.test" ./internal/ui

env -i HOME="$work" PATH=/usr/bin:/bin LANG=C.UTF-8 \
    XDG_CONFIG_HOME="$work/config" XDG_DATA_HOME="$work/data" \
    XDG_CACHE_HOME="$work/cache" XDG_RUNTIME_DIR="$work/run" TMPDIR="$work/tmp" \
    xvfb-run -a -f "$work/Xauthority" dbus-run-session -- bash -euo pipefail <<'PILOT'
cd "$HOME"
export GNOME_KEYRING_CONTROL="$XDG_RUNTIME_DIR/keyring"
mkdir "$GNOME_KEYRING_CONTROL"
printf '%s' disposable-test-only | gnome-keyring-daemon --foreground --unlock \
    --control-directory="$GNOME_KEYRING_CONTROL" --components=secrets >/dev/null &
daemon=$!
trap 'kill "$daemon" 2>/dev/null || true' EXIT
gdbus wait --session --timeout 8 org.freedesktop.secrets
kill -0 "$daemon"
export SXT_TEST_DESKTOP="$HOME"
./ui.test -test.run '^TestIsolatedLinuxDesktop$' -test.v -test.timeout 30s
PILOT

## Why

A network can require a SOCKS5 or HTTP CONNECT relay before the first SSH server.
Users need one reusable choice across the workspace, CLI, transfers and tunnels.

## What Changes

Add a local proxy catalog and host picker. Route the first SSH TCP connection through
the chosen proxy and retain independent SSH verification at every hop. Keep passwords
in the system keyring and require verified TLS for credentials outside loopback.

## Capabilities

### Modified Capabilities

- `ssh-config` applies local upstream preferences to the resolved SSH route.

## Impact

Unassigned routes remain direct. The catalog does not write SSH config or vault items.
Earlier versions do not enforce upstream preferences. A staged connection diagnostic
and automatic recovery remain separate changes.

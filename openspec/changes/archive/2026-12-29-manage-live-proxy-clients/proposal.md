## Why

Tunnel totals do not identify which SOCKS5 connections are opening, active or transferring
data. Stopping a whole listener to clear one connection interrupts unrelated work.

## What Changes

Show a sortable live client view for a running SOCKS5 proxy in Tunnels and System overview.
Pause or resume new admissions, disconnect a selected client or stop the listener. Mask
destinations by default and keep client records in memory only.

## Capabilities

### Modified Capabilities

- `tunnel-routes` manages individual SOCKS5 connections for one running listener.

## Impact

No new credentials, storage or migration. Existing routes, automatic start policy, local
and reverse forwarding continue to work. All new controls are local to the workspace.

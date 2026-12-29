## Why

Creating a dynamic listener currently requires cycling through unrelated tunnel types.
The planner only offers fixed destinations. Users must transcribe a listening address.

## What Changes

Add a direct SOCKS5 draft in Tunnels and a client-selected destination in the local
route planner. Offer a copy action for an active loopback proxy. Preserve the existing
manual form and require an explicit start after saving.

## Capabilities

### Modified Capabilities

- `tunnel-routes` supports quick proxy drafts and copying a live loopback address.

## Impact

No route format or authentication policy changes. Allow remapping the new shortcuts.

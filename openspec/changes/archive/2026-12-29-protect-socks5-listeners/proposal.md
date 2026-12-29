## Why

Anyone who can reach a SOCKS5 listener can currently request a connection. A large
number of incomplete handshakes can use resources meant for established clients.

## What Changes

Provide optional proxy username and password authentication with a local keyring,
per-listener admission limits and explicit review of exposure and protection removal.

## Capabilities

### Modified Capabilities

- `tunnel-routes` enforces access policy before a SOCKS5 client reaches its destination.

## Impact

Keep existing routes and default loopback binding compatible. New proxy drafts suggest
32 simultaneous clients. A missing credential prevents the protected listener from starting.

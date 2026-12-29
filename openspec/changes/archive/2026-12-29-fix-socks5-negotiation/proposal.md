## Why

The dynamic listener selects unauthenticated access even when a client does not offer it.
Incomplete handshakes can wait indefinitely. Failed requests can log private destinations.

## What Changes

Check the client's method list and TCP CONNECT request before dialing. Bound setup time,
cancel pending work with the listener and clarify the exposure review. Keep saved routes
and shortcuts compatible. Leave additional authentication methods for a separate change.

## Capabilities

### Modified Capabilities

- `tunnel-routes` rejects incompatible SOCKS5 clients and limits connection setup time.

## Impact

Only clients offering the supported method and a valid TCP destination can connect.
The selected SSH gateway still opens each destination. No migration or external client
is required.

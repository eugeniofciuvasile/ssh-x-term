## Context

The listener authenticates applications separately from the SSH gateway. Route metadata
can be shared through a vault, but a listener password belongs to the local keyring.

## Goals / Non-Goals

Bound admissions across all handshake phases. Preserve anonymous legacy routes and
require explicit opt-in to password authentication. No upstream proxy support here.

## Decisions

Choose exactly one authentication method per listener. Reject incompatible methods.
Keep the existing setup deadline and include negotiation in the client limit.
Keep credentials out of route metadata, runtime reports, inspection and logs.
Scope a random password reference to the provider, account, profile and tunnel.
Use distinct serialized route types so earlier clients reject protected routes.
Stage a new keyring item before publishing route changes and roll it back on failure.
A password-only change uses the current reference locally, so it needs no shared
vault write. Removing a local route cleans up its keyring item. Hiding an imported
host preserves its route overrides and proxy credentials.

## Risks / Trade-offs

SOCKS5 username and password negotiation is cleartext between application and listener.
Keep exposure review per start. Require review when removing existing protection.
A downgrade cannot enforce the new policies. Stop affected routes before switching versions.

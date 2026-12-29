## Why

A transient loss of a running SSH transport closes a listener and requires a manual
restart. Operators want a bounded, visible way to recover chosen routes.

## What Changes

Add optional recovery to saved local, reverse and SOCKS5 forwards. Show the next
attempt and provide retry now and stop. Require manual approval for exposed binds.
Preserve existing behavior when recovery is off.

## Capabilities

### Modified Capabilities

- `tunnel-routes` manages bounded recovery after a working listener loses its transport.

## Impact

The optional setting defaults to false. Recovery creates a new SSH connection
with normal host verification and no interactive prompts. Interrupted clients
must establish new streams. Existing SSH config and trust files stay untouched.

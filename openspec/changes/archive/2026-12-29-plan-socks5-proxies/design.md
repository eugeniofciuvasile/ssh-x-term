## Context

The same saved dynamic route can be entered through several screens. Only the SSH
gateway owns it. A fixed service does not participate.

## Goals / Non-Goals

Minimize key presses without connecting from a preview. Scope this change to local
SOCKS5 listeners. Defer per-client management and outbound proxy routing.

## Decisions

Use the existing editor, route picker and exposure checks. A quick draft defaults
to loopback and suggests a port near 1080. Keep edited values when returning to
the same route. Allow copying only the active loopback endpoint for the selection.
Never copy the SSH gateway, a wildcard address or a credential.

## Risks / Trade-offs

A free port can be taken between preview and startup. Startup remains authoritative.
Cancel discards the draft. Existing versions understand saved dynamic routes.

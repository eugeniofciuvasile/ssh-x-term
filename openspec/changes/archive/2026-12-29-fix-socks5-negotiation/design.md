## Context

A dynamic listener accepts local TCP clients on one SSH transport. Each client chooses
its destination. Negotiation must leave subsequent application bytes intact.

## Goals / Non-Goals

Preserve the native Go transport and existing listener approval policy. Fail closed on
unsupported methods, malformed requests and gateway failures. Exclude UDP, BIND,
upstream proxy profiles and new credentials from this patch.

## Decisions

Read exact lengths with bounded buffers. Give the greeting, request and SSH channel open
one 15-second budget. Clear the socket deadline before relaying traffic. Do not retain
client-selected targets, arbitrary gateway errors or payloads in routine diagnostics.
Use synthetic clients and a loopback SSH server with a fixed echo service for tests.

## Risks / Trade-offs

Slow handshakes must retry. Existing streams must remain independent. Cancellation
of a pending channel open can return before the SSH peer replies. Transport shutdown
must release pending requests. No stored data changes, so rollback uses the prior binary.

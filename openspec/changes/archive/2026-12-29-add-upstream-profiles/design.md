## Context

A dynamic listener serves local applications. An upstream profile instead supplies the
first network connection used by the native SSH client.

## Goals / Non-Goals

Allow reusable proxy settings, explicit DNS behavior and ordinary ProxyJump chains.
Do not evaluate shell commands, alter system proxy settings or share SSH credentials.

## Decisions

Scope host assignments to the existing provider and profile identity. Resolve the
destination and gateway assignments together. Reject competing assignments. A direct
choice clears only the selected host's preference. Active sessions keep their transport.
Validate the catalog on read. Stage rotated passwords separately and remove superseded
items after atomic publication. Block deletion of referenced profiles.

Use TLS with system certificate and hostname verification for authenticated remote
proxies. Permit plaintext authentication only to a literal loopback address. Bound
protocol parsing and preserve bytes read ahead of the first SSH banner. Never retry
authentication or fall back to a direct connection after a proxy error.

## Risks / Trade-offs

A misconfigured catalog can prevent connection until repaired. DNS via the proxy
cannot guarantee a requested IP family for a hostname. Explain these failures locally.
The optional integration suite uses a disposable guest and test-only loopback proxies.

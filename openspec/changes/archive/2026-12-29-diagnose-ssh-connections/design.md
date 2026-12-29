## Context

The native dial path already resolves local upstream assignments, proxy handshakes,
jump channels, host verification and SSH authentication. A second probe would be
liable to disagree with the actual connection and cause extra network activity.

## Goals / Non-Goals

Time one native connection and close it after authentication. Exclude shell startup,
automatic tunnels, file operations, trust enrollment and background monitoring.

## Decisions

Instrument only explicit tests. Collect fixed stage labels and numeric hop positions
under a lock. Read snapshots on a timer while the TUI is open. Use the existing masked
challenge owner and cancellation context. Keep the report independent of credentials,
hostnames, raw errors, terminal output and remote messages. Treat the first host key
callback as the boundary between the initial exchange, trust check and login.

## Risks / Trade-offs

Login can trigger MFA, audit events or lockout policy. Show this before TUI confirmation.
The CLI requires an explicit flag and does not prompt. Timings include time spent waiting
for user input and cannot separately measure DNS work performed by a gateway.

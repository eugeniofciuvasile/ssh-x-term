## Context

A TCP client may be negotiating SOCKS5, waiting for the gateway or transferring data.
Every client on a listener shares one verified SSH transport.

## Goals / Non-Goals

Control individual clients without interrupting siblings. Keep the table responsive,
preserve selection by ID and avoid retaining payloads or client history. Upstream proxy
support, authentication and reconnect policy are separate work.

## Decisions

Each listener owns a registry for its lifetime. Serialize admission and pause decisions.
Close newly accepted sockets during a pause, leaving already admitted requests alone.
Cancel only the chosen client's context and close its socket and SSH channel. Check the
listener instance and client ID again when applying any delayed action.

Sample per-client counters once per second while the view is open. Derive rates from
elapsed time, omit destinations from default snapshots and discard closed rows.
Require a visible confirmation for disconnect and stop. Return to the originating view.

## Risks / Trade-offs

Short connections may start and finish between samples. Totals include their traffic.
A paused listener keeps its port bound. A new listener always starts with fresh state.
Rolling back requires no data changes.

## Context

The engine owns each listener and its byte counters. View lifetimes are shorter
than connections and disconnected listeners can restart with the same route ID.

## Decisions

Sample monotonic counter deltas on each active listener once per second. Retain
only timestamps and aggregate rates for up to 30 minutes. Clear the series on
restart or stop. Rescale charts to the visible columns using peak rates.

Measure only the selected active route over its authenticated SSH transport.
Throttle requests and allow one outstanding per listener. Ignore stale replies.
Count a negative keepalive acknowledgment as a response. Avoid new TCP dials
and leave the configured SSH keepalive and disconnect policies alone.

Keep decorative skyline motion separate from request and reply pulses. Hide
fixed service labels and addresses in monitoring views until explicitly revealed.
Never feed packet samples or individual client destinations to the charts.

## Risks / Trade-offs

An SSH request can include server processing and time queued behind other SSH
requests. Label the value as gateway RTT. A hung request cannot be interrupted
independently, so suppress further probes until reply or transport closure.

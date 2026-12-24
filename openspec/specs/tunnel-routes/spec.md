# Tunnels and observability

## Purpose

Plan routes, control listener exposure and inspect activity across the workspace.

## Requirements

### Requirement: Route direction

The planner SHALL distinguish the listening side, SSH gateway and service for each direction.

Guide `docs/TUNNELS.md#reading-a-reverse-forward` · Check `TestRoutePickerDirections`

#### Scenario: The operator chooses a reverse forward
- **WHEN** the operator chooses a reverse forward
- **THEN** the preview identifies the remote listener and the service reached by the client

### Requirement: Explicit exposure

A listener that may be reachable outside loopback SHALL require explicit approval for each start.

Guide `docs/TUNNELS.md#listener-approval-and-conflicts` · Check `TestExposedAutoStartSkipped`

#### Scenario: An exposed listener is configured for automatic startup
- **WHEN** an exposed listener is configured for automatic startup
- **THEN** the workspace skips it and requires a manual start

### Requirement: Transport shutdown

The tunnel engine SHALL release the listening socket when SSH disconnects.

Guide `docs/TUNNELS.md#listener-approval-and-conflicts` · Check `TestLostTransportClosesLocalListener`

#### Scenario: The gateway transport drops
- **WHEN** the gateway transport drops
- **THEN** the local listener closes and its port becomes available

### Requirement: Overview measurements

The dashboard SHALL show measured rates and fit the available terminal cells.

Guide `docs/TUNNELS.md#read-the-dashboard` · Check `TestOverviewRatesAndResponsiveScenes`

#### Scenario: The operator resizes the window during traffic sampling
- **WHEN** the operator resizes the window during traffic sampling
- **THEN** the scene adapts and rates remain based on elapsed time and byte counts

### Requirement: Optional inspection

Payload sampling SHALL require opt-in and clear captured samples on stop.

Guide `README.md#topology-graph-and-traffic-inspection` · Check `TestInspectionRequiresOptInAndClears`

#### Scenario: An operator disables inspection
- **WHEN** an operator disables inspection
- **THEN** previous samples disappear while ordinary counters remain independent

### Requirement: Leave the tunnel manager

With default shortcuts, the tunnel manager SHALL return to Hosts on either Esc or q
when no confirmation dialog is open.

Guide `README.md#tunnel-manager` · Check `TestTunnelManagerBackKeys`

#### Scenario: Return to the host list
- **WHEN** the operator presses q while browsing saved tunnels
- **THEN** the workspace displays Hosts without quitting SXT

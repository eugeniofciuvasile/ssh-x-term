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

### Requirement: SOCKS5 method and request validation

A dynamic listener SHALL accept only its configured authentication method and a valid
TCP CONNECT request. It SHALL open destinations through its SSH gateway only.

Guide `docs/TUNNELS.md#socks5-listeners` · Check `TestSOCKS5Negotiation`

#### Scenario: No supported method is offered
- **WHEN** a client offers only unsupported authentication methods
- **THEN** the listener replies with no acceptable methods and opens no destination

#### Scenario: A client supplies a hostname
- **WHEN** a valid client requests a TCP connection by domain name
- **THEN** the gateway receives the hostname without a local DNS lookup

### Requirement: Bounded SOCKS5 setup

SXT SHALL limit SOCKS5 connection setup to 15 seconds, remove the deadline on success
and close pending and established client connections when the listener stops.

Guide `docs/TUNNELS.md#socks5-listeners` · Check `TestDynamicListenerLifecycle`

#### Scenario: A listener stops while clients are negotiating
- **WHEN** the operator stops the listener or the SSH gateway disconnects
- **THEN** waiting and established clients close and the listening port becomes available

### Requirement: Plan a dynamic proxy

SXT SHALL offer a local SOCKS5 draft from Tunnels and the route planner, keeping
auto-start off for new routes and leaving destination selection to the client.

Guide `docs/TUNNELS.md#socks5-listeners` · Check `TestPlanDynamicRoute`

#### Scenario: An operator chooses a dynamic destination
- **WHEN** a local listener and gateway are selected and the operator chooses SOCKS5
- **THEN** the form has no fixed service and the draft starts no listener

### Requirement: Copy the running proxy address

SXT SHALL copy only a matching, active loopback SOCKS5 listener address.

Guide `docs/TUNNELS.md#socks5-listeners` · Check `TestProxyAddress`

#### Scenario: A selected route has stopped
- **WHEN** the operator invokes copy on a stopped proxy
- **THEN** the clipboard is left untouched

### Requirement: Live proxy clients

SXT SHALL show sortable per-client SOCKS5 state, age, byte counts and rates for the
selected listener with destinations hidden by default and no payload inspection required.

Guide `docs/TUNNELS.md#live-proxy-clients` · Check `TestProxyClientTable`

#### Scenario: Another client becomes the busiest
- **WHEN** a refresh changes the order of the table
- **THEN** the selected client remains selected by its stable ID

### Requirement: Isolated proxy controls

Pausing a proxy SHALL reject new clients while allowing admitted connections to continue.
Disconnect and stop SHALL affect only the reviewed client or listener instance.

Guide `docs/TUNNELS.md#live-proxy-clients` · Check `TestLiveProxyControls`

#### Scenario: A proxy has two active clients
- **WHEN** the operator pauses admissions and disconnects one client
- **THEN** the other client continues to transfer data and new requests are refused until resume

#### Scenario: The operator is reviewing a stale action
- **WHEN** the proxy or client has been replaced
- **THEN** the new connection is unaffected

### Requirement: Protected proxy access

A protected proxy SHALL verify the configured login before opening a destination.
An unavailable keyring credential SHALL prevent startup.

Guide `docs/TUNNELS.md#proxy-access` · Check `TestProtectedProxy`

#### Scenario: An anonymous client connects to a password-protected listener
- **WHEN** the client offers only anonymous authentication
- **THEN** the listener rejects it before opening any SSH channel

### Requirement: Bounded proxy admissions

A configured limit SHALL include both handshakes and established connections.

Guide `docs/TUNNELS.md#proxy-access` · Check `TestProxyAdmissionLimit`

#### Scenario: The listener reaches capacity
- **WHEN** a new client arrives at the limit
- **THEN** the listener refuses that client and keeps current connections open

### Requirement: Bounded listener recovery

SXT SHALL recover only opted-in, previously active loopback listeners after transport
loss. It SHALL preserve the routing and access policy and stop on authentication,
verification or policy failures. Waiting and in-flight retries SHALL be cancelable.

Guide `docs/TUNNELS.md#listener-recovery` · Check `TestListenerRecovery`

#### Scenario: An operator accelerates recovery
- **WHEN** a loopback listener is waiting and the operator requests retry now
- **THEN** the next attempt starts with a fresh transport and no previous client streams

#### Scenario: A listener has been stopped or replaced
- **WHEN** a delayed retry wakes after cancellation or replacement
- **THEN** it cannot reclaim the listener or stop the replacement

#### Scenario: An exposed route loses transport
- **WHEN** a non-loopback listener loses its transport
- **THEN** no automatic start occurs and another start requires fresh approval

### Requirement: Private route measurements

The dashboard SHALL show measured SSH gateway round trips and separate forward
and reply rates. Per-route history SHALL expire according to user preferences,
remain in memory and exclude payloads and destinations.

Guide `docs/TUNNELS.md#route-measurements` · Check `TestRouteMeasurements`

#### Scenario: An operator changes the selected route
- **WHEN** another route is selected
- **THEN** the graph uses only its current listener and hides the fixed service again

#### Scenario: An operator disables route history
- **WHEN** the setting is saved
- **THEN** retained route samples are cleared without interrupting active clients

#### Scenario: A gateway does not respond
- **WHEN** the timing request is outstanding
- **THEN** further probes are suppressed and old latency expires

### Requirement: Network Center

Operators SHALL be able to compare saved routes, isolate SOCKS5 listeners,
review gateways and inspect recent transitions without opening payload capture.
Filtering SHALL preserve the identity of the selected listener.

Guide `docs/TUNNELS.md#network-center` · Check `TestNetworkCenter`

#### Scenario: An operator selects a filtered proxy
- **WHEN** another profile has a tunnel with the same route ID
- **THEN** the proxy action addresses the selected profile and original route

#### Scenario: An operator views a reverse path
- **WHEN** a terminal is resized or motion is disabled
- **THEN** the service and remote listener remain on their correct sides

### Requirement: Network icon rendering

The network views SHALL default to flat role icons and retain a selectable
3D style. Neither style SHALL animate traffic on an idle lane.

Guide `docs/TUNNELS.md#network-center` · Check `TestNetworkIcons`

#### Scenario: An operator chooses a route style
- **WHEN** a style preference is saved and SXT opens again
- **THEN** the selected style is applied without changing any saved route

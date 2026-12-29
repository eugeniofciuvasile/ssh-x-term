## ADDED Requirements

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

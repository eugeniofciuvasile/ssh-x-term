## ADDED Requirements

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

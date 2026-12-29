## ADDED Requirements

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

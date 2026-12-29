## ADDED Requirements

### Requirement: Explicit connection diagnostics

An explicit test SHALL use the normal native route and report timed progress through
proxy setup, SSH jumps, host verification and login as applicable. It SHALL close the
connection without opening a session or changing trust. Reports SHALL exclude secrets
and untrusted error text.

Guide `docs/CONTROLS.md#test-a-connection` · Check `TestConnectionDiagnostics`

#### Scenario: An operator validates the selected host
- **WHEN** the operator confirms the connection test
- **THEN** the real login runs once and its transport closes after authentication

#### Scenario: Host verification fails
- **WHEN** a gateway or destination presents an untrusted key
- **THEN** the test stops at that endpoint before credentials are requested there

#### Scenario: An operator cancels
- **WHEN** a test is canceled during connection or a masked prompt
- **THEN** its context is canceled and late replies cannot update another test

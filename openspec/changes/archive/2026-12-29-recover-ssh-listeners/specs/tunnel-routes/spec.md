## ADDED Requirements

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

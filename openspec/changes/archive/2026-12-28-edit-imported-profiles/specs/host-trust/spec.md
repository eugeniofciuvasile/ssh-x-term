## MODIFIED Requirements

### Requirement: Strict verification

Every SSH transport SHALL verify the host key before requesting login credentials.

Guide `docs/CONTROLS.md#ssh-authentication` · Check `TestChallengeCancellationAndBatch`

#### Scenario: A server presents an unknown key without an approved profile fingerprint
- **WHEN** a server presents an unknown key without an approved profile fingerprint
- **THEN** the handshake fails before any login challenge or credential exchange

## ADDED Requirements

### Requirement: Review an unknown host

The workspace SHALL offer explicit first-use approval for eligible unknown personal records.
It SHALL require a visible fingerprint and verify the saved key on a new handshake.

Guide `docs/CONTROLS.md#unknown-host-keys` · Check `TestUnknownHostDialog`

#### Scenario: An operator verifies and approves an unfamiliar host
- **WHEN** the operator confirms the displayed fingerprint in a foreground shell or Files
- **THEN** SXT saves that public key and retries the original connection

#### Scenario: An operator declines first use
- **WHEN** the operator cancels the trust dialog
- **THEN** the trust file remains untouched and the connection stays closed

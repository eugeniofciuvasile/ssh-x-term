# Host verification

## Purpose

Verify each endpoint and keep any deliberate key changes reviewable.

## Requirements

### Requirement: Strict verification

Every SSH transport SHALL verify the host key before requesting login credentials.

Guide `docs/CONTROLS.md#ssh-authentication` · Check `TestChallengeCancellationAndBatch`

#### Scenario: A server presents an unknown key without an approved profile fingerprint
- **WHEN** a server presents an unknown key without an approved profile fingerprint
- **THEN** the handshake fails before any login challenge or credential exchange

### Requirement: Fingerprint enforcement

An approved profile fingerprint SHALL match even if the ordinary trust database accepts the key.

Guide `docs/CONTROLS.md#profile-fingerprint` · Check `TestProfileFingerprintIsRequiredEvenIfKnownHostsMatches`

#### Scenario: The presented fingerprint differs from the profile pin
- **WHEN** the presented fingerprint differs from the profile pin
- **THEN** the connection stops

### Requirement: Reviewed rotation

SXT SHALL restrict changes to a reviewed personal host key record and protect concurrent edits.

Guide `docs/CONTROLS.md#changed-host-keys` · Check `TestHostKeyChangeRejectsConcurrentEdit`

#### Scenario: Another process edits the file during review
- **WHEN** another process edits the file during review
- **THEN** the replacement is rejected and the newer file survives

### Requirement: Shared host keys

Explicit GlobalKnownHostsFile entries SHALL contribute to endpoint verification and remain
outside the workspace's host key rotation writer.

Guide `docs/OPENSSH_COMPATIBILITY.md#shared-configuration` · Check `TestGlobalHostTrust`

#### Scenario: Shared host key changes
- **WHEN** the server presents a different key from the global record
- **THEN** the connection fails without offering to replace that record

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

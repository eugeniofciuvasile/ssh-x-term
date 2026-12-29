# SSH login

## Purpose

Keep credentials scoped to a verified endpoint and an explicitly chosen login.

## Requirements

### Requirement: Interactive authentication

The native client SHALL support sequential factors on a single verified transport per hop.

Guide `docs/CONTROLS.md#ssh-authentication` · Check `TestNativeSFTPViaJump`

#### Scenario: A gateway asks for a password and the destination requires a certificate and challenges
- **WHEN** a gateway asks for a password and the destination requires a certificate and challenges
- **THEN** SFTP opens with independent credentials for the two endpoints

### Requirement: Prompt ownership

The workspace SHALL route masked challenges to the pane that requested them.

Guide `docs/CONTROLS.md#ssh-authentication` · Check `TestChallengeResumesOriginalTab`

#### Scenario: A background connection requests authentication
- **WHEN** a background connection requests authentication
- **THEN** the active shell retains focus until the operator visits the waiting pane

### Requirement: Saved identities

Alternate login passwords SHALL be isolated by profile, endpoint and user in the keyring.

Guide `docs/CONTROLS.md#alternate-logins` · Check `TestAlternateLoginsAreExplicitAndBoundToDestination`

#### Scenario: A saved destination changes or a user types a name without selecting the login
- **WHEN** a saved destination changes or a user types a name without selecting the login
- **THEN** the previous saved password is unavailable to that request

### Requirement: One-time access

The login picker SHALL offer SSH and SFTP without replacing the default user.

Guide `docs/CONTROLS.md#alternate-logins` · Check `TestAlternateLoginPicker`

#### Scenario: An operator requests Files with a temporary username
- **WHEN** an operator requests Files with a temporary username
- **THEN** the browser opens and the profile keeps its original username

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

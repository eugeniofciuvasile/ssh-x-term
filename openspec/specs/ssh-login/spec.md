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

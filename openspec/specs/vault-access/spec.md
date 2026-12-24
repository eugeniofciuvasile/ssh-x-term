# Bitwarden access

## Purpose

Manage an optional CLI vault independently of local SSH profiles.

## Requirements

### Requirement: Account isolation

SXT SHALL keep configured account state separate and check the returned CLI identity.

Guide `docs/CONTROLS.md#browser-sso` · Check `TestBrowserLoginUsesIsolatedProfileAndVerifiesAccount`

#### Scenario: Browser sign-in returns an unexpected account
- **WHEN** browser sign-in returns an unexpected account
- **THEN** vault access stops before unlock

### Requirement: Sign-in privacy

Bitwarden master passwords and authenticator codes SHALL stay out of process arguments.

Guide `docs/CONTROLS.md#bitwarden-accounts` · Check `TestVaultCredentialsStayOutOfArguments`

#### Scenario: A login requires an authenticator code
- **WHEN** a login requires an authenticator code
- **THEN** the adapter supplies the six digits through standard input

### Requirement: Local vault lock

A local lock SHALL discard pending vault logins and release cached vault items.

Guide `docs/CONTROLS.md#vault-idle-lock` · Check `TestVaultLockPreservesLiveShellAndCancelsPending`

#### Scenario: One vault shell is authenticated and another is still connecting at lock time
- **WHEN** one vault shell is authenticated and another is still connecting at lock time
- **THEN** the authenticated shell remains usable and the pending login closes

### Requirement: Preserve vault fields

Editing a vault connection SHALL preserve unrelated fields on the current item.

Guide `docs/OPENSSH_COMPATIBILITY.md#data-ownership-and-rollback` · Check `TestVaultEditPreservesUnrelatedFields`

#### Scenario: An operator changes the SSH fields of an existing login
- **WHEN** an operator changes the SSH fields of an existing login
- **THEN** unrelated URIs and custom data survive the update

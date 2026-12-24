## ADDED Requirements

### Requirement: Explicit shared SSH configuration

An explicit system configuration SHALL contribute defaults after the user's SSH file,
including for jump hosts, without adding inventory entries or importing SXT metadata.

Guide `docs/OPENSSH_COMPATIBILITY.md#shared-configuration` · Check `TestLayeredSSHConfig`

#### Scenario: An administrator supplies defaults
- **WHEN** a personal alias sets a port and the shared file sets a different port and a user
- **THEN** the personal port and shared user apply

#### Scenario: The requested file cannot be read
- **WHEN** an explicit system configuration is missing
- **THEN** loading fails without silently falling back to the user file

### Requirement: SSH configuration tags

The resolver SHALL apply the first matching Tag to subsequent Match tagged rules independently
of the workspace's host categories.

Guide `docs/OPENSSH_COMPATIBILITY.md#shared-configuration` · Check `TestSSHConfigTagMatching`

#### Scenario: A tag controls an identity
- **WHEN** a matching block sets a tag and a subsequent Match tagged rule selects it
- **THEN** the identity from that rule appears in the resolved configuration

### Requirement: Offline workspace inspection

The workspace SHALL display resolved SSH settings, blocked directives and ignored options
without reading credentials or starting a connection.

Guide `docs/CONTROLS.md#inspect-ssh-settings` · Check `TestInspectSSHSettings`

#### Scenario: Review a blocked host
- **WHEN** an operator opens the inspector on an unsupported route
- **THEN** the reason appears and closing the card preserves the selection
